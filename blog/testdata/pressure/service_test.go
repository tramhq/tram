package pressure

import (
	"bufio"
	"context"
	"database/sql"
	"encoding/json"
	"flag"
	"io"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	_ "example.com/blog/db/migrate"
	"example.com/blog/db/setup"
	"example.com/blog/internal/router"
	"example.com/blog/routes"
	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/apptest"
	"github.com/tramhq/tram/cache"
	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/jobs"
	"github.com/tramhq/tram/storage"
)

var enabled = flag.Bool("pressure", false, "use the disposable fixture from internal/check on stdin")
var readPages = flag.Bool("read-pages", false, "reserve one connection for the story and list pages")

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// Driver errors may include connection details or bound values.
func checkDB(t *testing.T, step string, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("%s failed (%T)", step, err)
	}
}

// Two readers of the same data, one with each cache store.
func dualCacheBlog(t *testing.T) (*apptest.Session, *db.Database) {
	t.Helper()
	var d *db.Database
	session := apptest.New(t, func(database *db.Database) http.Handler {
		d = database
		mux := http.NewServeMux()
		mux.Handle("/", cache.WithStore(router.New(d), cache.Memory()))
		mux.Handle("/sql/", http.StripPrefix("/sql", cache.WithStore(router.New(d), cache.Database())))
		return mux
	}, setup.Systems...)
	return session, d
}

// The writer uses the session defaults. Each reader gets an independent
// router, polling loop and memory cache, all on the same counted pool.
func liveBlog(t *testing.T, readers []audience) *apptest.Session {
	return apptest.NewWithSQLCounts(t, func(d *db.Database) http.Handler {
		if d.IsPostgres() {
			d.SetMaxOpenConns(4)
		}
		mux := http.NewServeMux()
		mux.Handle("/", router.New(d))
		for i, want := range readers {
			prefix := readerPaths[i]
			h := cache.WithStore(app.PollPublic(router.New(d)), cache.Memory())
			var mu sync.Mutex
			paths := make(map[string]int)
			mux.Handle(prefix+"/", http.StripPrefix(prefix, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				paths[r.URL.Path]++
				mu.Unlock()
				h.ServeHTTP(w, r)
			})))
			// Check what reached each router after all socket handlers have returned.
			t.Cleanup(func() {
				var guests int
				for _, count := range paths {
					guests += count
				}
				if guests != want.guests || len(paths) != want.stories {
					t.Errorf("reader %s got %d guests on %d stories, want %d on %d", prefix, guests, len(paths), want.guests, want.stories)
				}
			})
		}
		return mux
	}, setup.Systems...)
}

func fixture(t *testing.T) string {
	data, err := io.ReadAll(os.Stdin)
	check(t, err)
	dsn := string(data)
	if dsn == "" {
		t.Fatal("missing disposable database")
	}
	t.Setenv("DATABASE_URL", dsn)
	checkDB(t, "migrate", db.Migrate(t.Context(), "", setup.Systems...))
	return dsn
}

func seed(t *testing.T) string {
	dsn := fixture(t)
	d, err := db.Open(t.Context(), dsn)
	checkDB(t, "open fixture", err)
	defer d.Close()
	for _, title := range []string{"Busy", "Quiet"} {
		_, err := d.Exec(`INSERT INTO _tram_auth_accounts (id,email,development,salt,verifier)
			VALUES ($1,$2,false,$3,$4)`, title, title+"@example.test", []byte{1}, []byte{2})
		checkDB(t, "seed author", err)
		_, err = d.Exec(`INSERT INTO posts (title,body,author_id) VALUES ($1,$2,$1)`, title, "Story "+title)
		checkDB(t, "seed post", err)
	}
	return dsn
}

// The worker and the routed blog share one pool. Read observations through
// that same pool, recording any waits during inspection separately.
type comment struct {
	ID   int64
	Body string
}

type claim struct {
	ID, Attempt, Due int64
	Body             string
}

type snapshot struct {
	claim            // the interrupted Busy message
	Comments         map[string][]comment
	Before, After    sql.DBStats
	Replies, Pending map[string]int
	Now              int64
	OtherClaims      []claim
	HeapBytes        uint64
	Goroutines       int
}

func TestService(t *testing.T) {
	if !*enabled {
		t.Skip()
	}
	var dsn string
	check(t, json.NewDecoder(os.Stdin).Decode(&dsn))
	if dsn == "" {
		t.Fatal("missing child fixture")
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	// Even if the parent exits mid-check, its pipe closes.
	go func() { io.Copy(io.Discard, os.Stdin); cancel() }()
	d, err := db.Open(ctx, routerDSN(t, dsn))
	checkDB(t, "open fixture", err)
	defer d.Close()
	d.SetMaxOpenConns(1)
	now := "unixepoch()"
	if d.IsPostgres() {
		now = "FLOOR(EXTRACT(EPOCH FROM statement_timestamp()))::bigint"
	}
	mux := http.NewServeMux()
	mux.Handle("/", cache.WithStore(router.New(d), cache.Memory()))
	if *readPages {
		reader, err := db.OpenReader(ctx, dsn)
		checkDB(t, "open page reader", err)
		defer reader.Close()
		reader.SetMaxOpenConns(1)

		pages := cache.WithStore(router.New(reader), cache.Memory())
		mux.Handle("GET "+routes.PostPattern, pages)
		mux.Handle("GET "+routes.PostsPattern, pages)

		// Observe both pools without joining the queue for a connection.
		mux.HandleFunc("/pool", func(w http.ResponseWriter, r *http.Request) {
			if s := reader.Stats(); s.MaxOpenConnections != 1 || s.OpenConnections != 1 {
				http.Error(w, "expected a one-connection page reader", http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(d.Stats())
		})
	}
	mux.HandleFunc("/inspect", func(w http.ResponseWriter, r *http.Request) {
		s := snapshot{Comments: map[string][]comment{}, Before: d.Stats(), Replies: map[string]int{}, Pending: map[string]int{}}
		rows, err := d.QueryContext(r.Context(), `
			SELECT false, p.title, c.body, '', '', '', 0, 0, `+now+`, c.id AS reply_id FROM comments c LEFT JOIN posts p ON p.id=c.post_id
			UNION ALL
			SELECT true, queue, body, sender, recipient, subject, attempts, available_at, `+now+`, id FROM _tram_mail ORDER BY reply_id`)
		if err != nil {
			http.Error(w, "cannot read replies and queue", 500)
			return
		}
		defer rows.Close()
		for rows.Next() {
			var mail bool
			var key, body, from, to, subject string
			var attempts, due, id int64
			if err := rows.Scan(&mail, &key, &body, &from, &to, &subject, &attempts, &due, &s.Now, &id); err != nil {
				http.Error(w, "cannot read replies and queue", 500)
				return
			}
			if !mail {
				s.Replies[key+"\n\n"+body]++
				s.Comments[key] = append(s.Comments[key], comment{id, body})
				continue
			}
			if key != "smtp" || from != sender || to != recipient || subject != notification {
				http.Error(w, "unexpected mail metadata", 500)
				return
			}
			s.Pending[body]++
			if body != held && (attempts != 0 || due > s.Now) {
				s.OtherClaims = append(s.OtherClaims, claim{id, attempts, due, body})
			}
			if body == held {
				s.claim = claim{id, attempts, due, body}
			}
		}
		if err := rows.Err(); err != nil {
			http.Error(w, "cannot read replies and queue", 500)
			return
		}
		// Bracket the first claim even when the fixture has no replies yet.
		if s.Now == 0 {
			if err := d.QueryRowContext(r.Context(), "SELECT "+now).Scan(&s.Now); err != nil {
				http.Error(w, "cannot read database time", 500)
				return
			}
		}
		s.After = d.Stats()
		var mem runtime.MemStats
		runtime.ReadMemStats(&mem)
		s.HeapBytes, s.Goroutines = mem.HeapAlloc, runtime.NumGoroutine()
		json.NewEncoder(w).Encode(s)
	})
	if *jobWait != "" {
		serveJobWait(t, ctx, d, dsn, mux)
		return
	}
	handler := app.WithStorage(mux, storage.Local{Root: "storage"})
	checkDB(t, "serve blog", jobs.Serve(ctx, "127.0.0.1:0", d, handler))
}

func start(t *testing.T, dsn, receiver string) (string, func()) {
	return startService(t, dsn, receiver, nil)
}

func startService(t *testing.T, dsn, receiver string, totalCPU *time.Duration, flags ...string) (string, func()) {
	bin, err := os.Executable()
	check(t, err)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	t.Cleanup(cancel)
	cmd := exec.CommandContext(ctx, bin, "-test.run=^TestService$", "-pressure")
	cmd.Args = append(cmd.Args, flags...)
	cmd.Env = []string{"TRAM_SMTP_ADDR=" + receiver}
	cmd.Stderr = os.Stderr
	in, err := cmd.StdinPipe()
	check(t, err)
	out, err := cmd.StdoutPipe()
	check(t, err)
	check(t, cmd.Start())
	t.Cleanup(func() {
		if cmd.ProcessState == nil {
			in.Close()
			check(t, cmd.Wait())
			cpu := cmd.ProcessState.UserTime() + cmd.ProcessState.SystemTime()
			if totalCPU != nil {
				*totalCPU += cpu
			} else {
				t.Logf("service CPU including startup and shutdown=%s", cpu)
			}
		}
	})
	check(t, json.NewEncoder(in).Encode(dsn))
	line, err := bufio.NewReader(out).ReadString('\n')
	check(t, err)
	if !strings.HasPrefix(line, "Listening on http://127.0.0.1:") {
		t.Fatalf("TestService did not announce its HTTP listener: %q", line)
	}
	crash := func() { check(t, cmd.Process.Kill()); cmd.Wait() }
	return strings.TrimSpace(strings.TrimPrefix(line, "Listening on ")), crash
}

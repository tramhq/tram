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
	"strings"
	"testing"
	"time"

	_ "example.com/blog/db/migrate"
	"example.com/blog/db/setup"
	"example.com/blog/internal/router"
	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/cache"
	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/jobs"
	"github.com/tramhq/tram/storage"
)

var enabled = flag.Bool("pressure", false, "use the disposable fixture from internal/check on stdin")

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

func seed(t *testing.T) string {
	data, err := io.ReadAll(os.Stdin)
	check(t, err)
	dsn := string(data)
	if dsn == "" {
		t.Fatal("missing disposable database")
	}
	t.Setenv("DATABASE_URL", dsn)
	checkDB(t, "migrate", db.Migrate(t.Context(), "", setup.Systems...))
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
type snapshot struct {
	Before, After     sql.DBStats
	Replies, Pending  map[string]int
	Attempt, Due, Now int64
	OtherClaims       int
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
	d, err := db.Open(ctx, dsn)
	checkDB(t, "open fixture", err)
	defer d.Close()
	d.SetMaxOpenConns(1)
	now := "unixepoch()"
	if d.IsPostgres() {
		now = "FLOOR(EXTRACT(EPOCH FROM statement_timestamp()))::bigint"
	}
	mux := http.NewServeMux()
	mux.Handle("/", cache.WithStore(app.WithStorage(router.New(d), storage.Local{Root: "storage"}), cache.Memory()))
	mux.HandleFunc("/inspect", func(w http.ResponseWriter, r *http.Request) {
		s := snapshot{Before: d.Stats(), Replies: map[string]int{}, Pending: map[string]int{}}
		rows, err := d.QueryContext(r.Context(), `
			SELECT false, p.title, c.body, '', '', '', 0, 0, `+now+` FROM comments c LEFT JOIN posts p ON p.id=c.post_id
			UNION ALL
			SELECT true, queue, body, sender, recipient, subject, attempts, available_at, `+now+` FROM _tram_mail`)
		if err != nil {
			http.Error(w, "cannot read replies and queue", 500)
			return
		}
		defer rows.Close()
		for rows.Next() {
			var mail bool
			var key, body, from, to, subject string
			var attempts, due int64
			if err := rows.Scan(&mail, &key, &body, &from, &to, &subject, &attempts, &due, &s.Now); err != nil {
				http.Error(w, "cannot read replies and queue", 500)
				return
			}
			if !mail {
				s.Replies[key+"\n\n"+body]++
				continue
			}
			if key != "smtp" || from != sender || to != recipient || subject != notification {
				http.Error(w, "unexpected mail metadata", 500)
				return
			}
			s.Pending[body]++
			if body != held && (attempts != 0 || due > s.Now) {
				s.OtherClaims++
			}
			if body == held {
				s.Attempt, s.Due = attempts, due
			}
		}
		if err := rows.Err(); err != nil {
			http.Error(w, "cannot read replies and queue", 500)
			return
		}
		s.After = d.Stats()
		json.NewEncoder(w).Encode(s)
	})
	checkDB(t, "serve blog", jobs.Serve(ctx, "127.0.0.1:0", d, mux))
}

func start(t *testing.T, dsn, receiver string) (string, func()) {
	bin, err := os.Executable()
	check(t, err)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	t.Cleanup(cancel)
	cmd := exec.CommandContext(ctx, bin, "-test.run=^TestService$", "-pressure")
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

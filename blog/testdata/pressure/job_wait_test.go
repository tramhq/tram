package pressure

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"flag"
	"net/http"
	"net/url"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/jobs"
)

var jobWait = flag.String("job-wait", "", "run a title correction beside the blog")

const revisedBody = "private correction for the job wait trial"

type jobSample struct {
	started                time.Time
	Paused, Posting        bool
	Handler, LongestUpdate time.Duration
	Updates, PID           int
	Pool                   sql.DBStats
	XID                    string
}

func routerDSN(t *testing.T, dsn string) string {
	if *jobWait == "" {
		return dsn
	}
	u, err := url.Parse(dsn)
	checkDB(t, "parse database", err)
	if u.Scheme != "postgres" && u.Scheme != "postgresql" {
		return dsn
	}
	q := u.Query()
	q.Set("application_name", *jobWait)
	u.RawQuery = q.Encode()
	return u.String()
}

// The job starts inside a transaction. These times cover just the handler
// and its two updates, excluding the worker's claim and commit.
func serveJobWait(t *testing.T, ctx context.Context, d *db.Database, dsn string, mux *http.ServeMux) {
	worker := d
	if d.IsPostgres() {
		// Give HTTP its own direct session so we can check exactly who
		// blocks the POST. SQLite keeps the normal shared pool.
		var err error
		worker, err = db.Open(ctx, dsn)
		checkDB(t, "open worker", err)
		defer worker.Close()
		worker.SetMaxOpenConns(1)
	}
	var latest atomic.Value
	latest.Store(jobSample{})
	release := make(chan struct{})
	job := jobs.Define("CorrectTitle", func(tx *app.Tx) error {
		sample := jobSample{started: time.Now()}
		defer func() {
			sample.Paused = false
			sample.Handler = time.Since(sample.started)
			latest.Store(sample)
		}()
		update := func(query string, args ...any) error {
			at := time.Now()
			_, err := tx.DB().ExecContext(tx, query, args...)
			elapsed := time.Since(at)
			sample.Updates++
			sample.LongestUpdate = max(sample.LongestUpdate, elapsed)
			return err
		}
		if err := update("UPDATE posts SET title='Corrected' WHERE id=1"); err != nil {
			return err
		}
		if d.IsPostgres() {
			if err := tx.DB().QueryRowContext(tx, "SELECT pg_backend_pid(), pg_current_xact_id_if_assigned()::text").Scan(&sample.PID, &sample.XID); err != nil {
				return err
			}
		}
		sample.Paused = true
		latest.Store(sample)
		select {
		case <-tx.Done():
			return tx.Err()
		case <-release:
		}
		return update("UPDATE posts SET body=$1 WHERE id=1", revisedBody)
	})
	var posting atomic.Bool
	mux.HandleFunc("/job", func(w http.ResponseWriter, r *http.Request) {
		s := latest.Load().(jobSample)
		if s.Paused {
			s.Handler = time.Since(s.started)
		}
		s.Posting, s.Pool = posting.Load(), d.Stats()
		json.NewEncoder(w).Encode(s)
	})
	resume := sync.OnceFunc(func() { close(release) })
	mux.HandleFunc("/release", func(w http.ResponseWriter, r *http.Request) { resume() })
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			posting.Store(true)
			defer posting.Store(false)
		}
		mux.ServeHTTP(w, r)
	})
	checkDB(t, "serve blog", jobs.Serve(ctx, "127.0.0.1:0", worker, handler, jobs.OnDemand(job)))
}

// Only the POST uses the tagged pool during this observation. Check the
// actual wait graph while both candidate transactions are still open.
func blockedByJob(t *testing.T, ctx context.Context, d *db.Database, name string, innocent int, s jobSample) bool {
	var age int64
	var blocked bool
	err := d.QueryRowContext(ctx, `SELECT
		(EXTRACT(EPOCH FROM clock_timestamp()-job.xact_start)*1000000)::bigint,
		older.xact_start<job.xact_start AND job.pid=ANY(pg_blocking_pids(reply.pid))
		AND NOT older.pid=ANY(pg_blocking_pids(reply.pid))
		FROM pg_stat_activity job, pg_stat_activity older, pg_stat_activity reply
		WHERE job.pid=$1 AND older.pid=$2 AND reply.application_name=$3`, s.PID, innocent, name).Scan(&age, &blocked)
	checkDB(t, "check reply blocker", err)
	if blocked {
		t.Logf("reply blocked by job, older transaction is not blocking, job transaction age=%s handler age=%s", time.Duration(age)*time.Microsecond, s.Handler)
	}
	return blocked
}

func TestJobWait(t *testing.T) {
	if !*enabled {
		t.Skip("run go run ./internal/check jobwait from the repository root")
	}
	dsn := seed(t)
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	d, err := db.Open(ctx, dsn)
	checkDB(t, "open observer", err)
	defer d.Close()
	name := "tram-" + rand.Text()
	base, _ := startService(t, dsn, "", nil, "-job-wait="+name)
	form := emptyForm(t, base, "Busy\n\nreply")
	snapshot := func() jobSample {
		var s jobSample
		check(t, json.Unmarshal([]byte(get(t, base+"/job")), &s))
		return s
	}

	// A separate, older transaction stays open until after the reply.
	// Do not acquire a SQLite read lock on the app's tables.
	other, err := db.Open(ctx, dsn)
	checkDB(t, "open control", err)
	defer other.Close()
	control, err := other.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	checkDB(t, "begin control", err)
	defer control.Rollback()
	var innocent int
	if d.IsPostgres() {
		checkDB(t, "identify control", control.QueryRowContext(ctx, "SELECT pg_backend_pid()").Scan(&innocent))
	}
	_, err = d.ExecContext(ctx, "INSERT INTO _tram_jobs (queue,name,available_at) VALUES ('smtp','CorrectTitle',0)")
	checkDB(t, "enqueue job", err)
	deadline := time.Now().Add(4 * time.Second)
	before := snapshot()
	for !before.Paused {
		if time.Now().After(deadline) {
			t.Fatal("worker did not pause")
		}
		time.Sleep(10 * time.Millisecond)
		before = snapshot()
	}
	done := make(chan error, 1)
	go func() { done <- postReply(guest, base, paths["Busy"], form) }()
	deadline = time.Now().Add(3 * time.Second)
	for {
		s := snapshot()
		if !s.Paused || time.Now().After(deadline) {
			t.Fatal("could not observe a waiting reply during the job")
		}
		if s.Posting && s.Handler >= time.Second && s.Updates == 1 && s.Pool.InUse == 1 && s.Pool.MaxOpenConnections == 1 {
			if d.IsPostgres() {
				if blockedByJob(t, ctx, d, name, innocent, s) {
					break
				}
			} else if s.Pool.WaitCount > before.Pool.WaitCount && s.Pool.WaitDuration == before.Pool.WaitDuration {
				t.Logf("handler active for %s, only connection occupied, POST in flight, individual wait unknown", s.Handler)
				break
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	select {
	case <-done:
		t.Fatal("reply finished before release")
	default:
	}
	t.Log("observed reply and paused handler before release")
	get(t, base+"/release")
	checkDB(t, "reply redirect", <-done)
	after := snapshot()
	if d.IsPostgres() {
		var status sql.NullString
		err = d.QueryRowContext(ctx, "SELECT pg_xact_status($1::xid8)", before.XID).Scan(&status)
		checkDB(t, "read recent job transaction status", err)
		if !status.Valid {
			t.Log("job transaction status unknown")
		} else if status.String != "committed" {
			t.Fatal("job transaction did not commit")
		} else {
			t.Log("job transaction committed")
		}
	} else {
		n, elapsed := after.Pool.WaitCount-before.Pool.WaitCount, after.Pool.WaitDuration-before.Pool.WaitDuration
		if n <= 0 || elapsed <= 0 {
			t.Fatal("missing shared pool wait")
		}
		t.Logf("shared worker and HTTP pool delta WaitCount=%d WaitDuration=%s", n, elapsed)
	}

	verifyQueued(t, d, base, []url.Values{form}, nil)
	var saved int
	err = d.QueryRowContext(ctx, `SELECT count(*) FROM posts WHERE id=1 AND title='Corrected' AND body=$1
		AND NOT EXISTS (SELECT 1 FROM _tram_jobs)`, revisedBody).Scan(&saved)
	checkDB(t, "verify completed job", err)
	if saved != 1 {
		t.Fatal("missing job changes or unfinished job")
	}
	checkDB(t, "finish older transaction", control.Commit())
	t.Log("verified both changes, completed job, reply, receipt and pending notification")
	if after.Updates != 2 || after.Paused || after.Handler < time.Second {
		t.Fatal("expected observations of both updates in the paused handler")
	}
	t.Logf("handler duration=%s longest update=%s", after.Handler, after.LongestUpdate)
	t.Log("observed both handwritten updates")
}

package db

import (
	"context"
	"errors"
	"os"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/tramhq/tram/internal/testdb"
)

func TestPostgresMigrationBehindReport(t *testing.T) {
	d := migrationTarget(t)
	if !d.IsPostgres() {
		t.Skip("requires PostgreSQL")
	}
	original := migrations
	defer func() { migrations = original }()
	runSQL(t, d,
		"CREATE TABLE tram_migrations (version TEXT PRIMARY KEY)",
		"INSERT INTO tram_migrations VALUES ('01')",
		"CREATE TABLE posts (id INTEGER PRIMARY KEY, title TEXT NOT NULL)",
		"INSERT INTO posts VALUES (1,'Report'),(2,'Evening')",
		"CREATE TABLE desks (id INTEGER PRIMARY KEY)",
		"INSERT INTO desks VALUES (1)")
	Migration("01", alreadyApplied)
	Migration("02", func(m *Migrator) error { return m.AddString("desks", "name") })
	Migration("03", func(m *Migrator) error {
		// A statement timeout and our cancellation both report SQLSTATE 57014.
		if _, err := m.tx.ExecContext(m.ctx, "SET LOCAL statement_timeout = 0"); err != nil {
			return err
		}
		return m.AddString("posts", "deck")
	})
	Migration("04", func(m *Migrator) error { return m.AddString("posts", "credit") })

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	check := func(step string, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(testdb.Diagnostic(step, err))
		}
	}
	r, err := OpenReader(ctx, os.Getenv("DATABASE_URL"))
	check("open reader", err)
	defer r.Close()
	r.SetMaxIdleConns(0) // Each read outside the report gets a new connection.
	report, err := r.BeginTx(ctx, nil)
	check("start report", err)
	defer report.Rollback()
	var pid int
	check("read story 1", report.QueryRowContext(ctx,
		"SELECT pg_backend_pid() FROM posts WHERE id=1 AND title='Report'").Scan(&pid))

	// A read started before ALTER can pass it. Observe each edge in turn.
	finished := make(chan string, 2)
	waiting := func(mode string, blocker int) int {
		t.Helper()
		for {
			var waiter int
			err := d.QueryRowContext(ctx, `SELECT coalesce(max(pid),0) FROM pg_locks
				WHERE locktype='relation' AND database=(SELECT oid FROM pg_database WHERE datname=current_database())
				AND relation='posts'::regclass AND NOT granted AND mode=$1
				AND $2=ANY(pg_blocking_pids(pid))`, mode, blocker).Scan(&waiter)
			check("observe posts waiting for "+mode, err)
			if waiter != 0 {
				return waiter
			}
			select {
			case step := <-finished:
				t.Fatalf("%s finished before observing %s", step, mode)
			case <-time.After(5 * time.Millisecond):
			}
		}
	}
	attempt, stop := context.WithCancel(ctx)
	defer stop()
	var wg sync.WaitGroup
	defer func() { cancel(); wg.Wait() }()
	var migrationErr, readErr error
	var title string
	var reading int
	wg.Go(func() {
		migrationErr = Migrate(attempt, "")
		finished <- testdb.Diagnostic("migration", migrationErr)
	})
	alter := waiting("AccessExclusiveLock", pid)
	const story = "SELECT pg_backend_pid(), title FROM posts WHERE id=2"
	wg.Go(func() {
		readErr = r.QueryRowContext(ctx, story).Scan(&reading, &title)
		finished <- testdb.Diagnostic("story 2", readErr)
	})
	queued := waiting("AccessShareLock", alter)
	stop() // Interrupt only the deployment. Both readers must survive.
	wg.Wait()
	check("release both waiters before the test deadline", ctx.Err())
	var state interface{ SQLState() string }
	if !errors.Is(migrationErr, context.Canceled) && (!errors.As(migrationErr, &state) || state.SQLState() != "57014") {
		t.Fatal(testdb.Diagnostic("expected interrupted migration", migrationErr))
	}
	check("resume queued read", readErr)
	if reading != queued || title != "Evening" {
		t.Fatal("queued reader missed story 2")
	}
	check("read story 2 again", r.QueryRowContext(ctx, story).Scan(&reading, &title))
	if reading == queued || title != "Evening" {
		t.Fatal("expected story 2 on a new connection")
	}
	check("report still open", report.QueryRowContext(ctx,
		"SELECT id FROM posts WHERE id=1 AND title='Report'").Scan(new(int)))
	check("preserve desk after step 02", d.QueryRowContext(ctx,
		"SELECT id FROM desks WHERE id=1 AND name=''").Scan(new(int)))
	history := func(complete bool) {
		t.Helper()
		got, err := MigrationStatus(ctx)
		check("read migration history", err)
		want := []MigrationVersion{{"01", true}, {"02", true}, {"03", complete}, {"04", complete}}
		if !slices.Equal(got, want) {
			t.Fatalf("history %v, want %v", got, want)
		}
	}
	history(false)
	check("finish report", report.Rollback())
	check("retry migration", Migrate(ctx, ""))
	history(true)
	var count int
	check("read upgraded stories", d.QueryRowContext(ctx, `SELECT count(*) FROM posts WHERE deck='' AND credit=''
		AND ((id=1 AND title='Report') OR (id=2 AND title='Evening'))`).Scan(&count))
	if count != 2 {
		t.Fatal("retry lost stories")
	}
}

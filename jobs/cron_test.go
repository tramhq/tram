package jobs

import (
	"context"
	"database/sql"
	"errors"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/internal/serve"
)

func TestInvalidSchedulesFailBeforeServing(t *testing.T) {
	t.Setenv(serve.DevMarkerEnv, "dev")
	database := open(t, databaseURL(t))
	work := func(*app.Tx) error { return nil }
	job := Define("editor_digest", work)
	for _, expr := range []string{"", "drain", "on_demand", "publication", "private-info", "TZ=UTC", "CRON_TZ=UTC 0 8 * * *", "@every -1s", "@every 0s", "@every 1.5s", "0 0 31 2 *",
		"*-10 * * * *", "*-bogus 8 * * *", "5,,30 * * * *", "0 0 , 2 MON", "0 8 *-* * *"} {
		err := Serve(t.Context(), "invalid", database, http.NotFoundHandler(), Cron(expr, job))
		if err == nil || !strings.Contains(err.Error(), "cron") || strings.Contains(err.Error(), "private-info") {
			t.Fatalf("%q: expected redacted cron diagnostic before schema or listen, got %v", expr, err)
		}
	}
	q := queue{database, previewQueue}
	for _, schedules := range [][]Schedule{
		{{}},
		{Cron("@every 2s", Define("digest", nil))},
		{Cron("@every 2s", Define("bad name", work))},
		{Cron("@every 2s", job), Cron("@daily", job)},
		{OnDemand(Job{})},
		{OnDemand(job), Drain(job)},
		{Cron("@daily", job), OnDemand(job)},
		{Drain(Job{})},
		{Drain(job), Drain(job)},
		{Cron("@daily", job), Drain(job)},
	} {
		if _, err := q.register(schedules); err == nil {
			t.Fatal("accepted missing, invalid or duplicate job")
		}
	}
}

func exec(t *testing.T, database *db.Database, query string) {
	t.Helper()
	_, err := database.ExecContext(t.Context(), query)
	must(t, err)
}

func integer(t *testing.T, database *db.Database, query string) int64 {
	t.Helper()
	var n int64
	must(t, database.QueryRowContext(t.Context(), query).Scan(&n))
	return n
}

func TestUpgradeFromMailQueue(t *testing.T) {
	ctx := t.Context()
	url := databaseURL(t)
	database := open(t, url)
	// Start with the original queue and its ownership record.
	must(t, db.Apply(ctx, database))
	exec(t, database, "INSERT INTO tram_migrations VALUES ('tram:jobs:mail:v1')")
	exec(t, database, `CREATE TABLE _tram_mail (
		id INTEGER PRIMARY KEY, queue TEXT, available_at BIGINT, attempts BIGINT,
		sender TEXT, recipient TEXT, subject TEXT, body TEXT)`)
	exec(t, database, `INSERT INTO _tram_mail VALUES (1, 'smtp', 0, 2, 'from@example.test', 'to@example.test', 'legacy', 'Hello, 世界!')`)
	if err := checkSchema(ctx, database); err == nil {
		t.Fatal("started without upgrading")
	}
	exec(t, database, "CREATE TABLE _tram_schedules (id INTEGER PRIMARY KEY)")
	if err := db.Migrate(ctx, "", Schema); err == nil || integer(t, database, "SELECT count(*) FROM tram_migrations") != 1 {
		t.Fatal("adopted a preexisting schedule table or kept the failed marker")
	}
	exec(t, database, "DROP TABLE _tram_schedules")
	for range 2 {
		must(t, db.Migrate(ctx, "", Schema))
	}
	d, err := (queue{database, mailQueue}).claim(ctx)
	must(t, err)
	if d.attempt != 3 || d.message != message("legacy") {
		t.Fatal("migration lost pending mail")
	}
	exec(t, database, "DROP TABLE _tram_jobs")
	if err := db.Migrate(ctx, "", Schema); err == nil {
		t.Fatal("trusted a marker without its jobs table")
	}
}

func start(t *testing.T, q queue, schedules ...Schedule) *pool {
	t.Helper()
	p, err := q.register(schedules)
	must(t, err)
	must(t, p.install(t.Context()))
	return p
}

func TestCatchUpAfterRestartAndEdit(t *testing.T) {
	ctx := t.Context()
	url := databaseURL(t)
	must(t, db.Migrate(ctx, "", Schema))
	job := Define("digest", func(*app.Tx) error { return nil })
	s := Cron("0 8 * * *", job)
	old := start(t, queue{open(t, url), mailQueue}, s)
	deadline := "SELECT next_at FROM _tram_schedules"
	if next := time.Unix(integer(t, old.database, deadline), 0).UTC(); next.Hour() != 8 || next.Minute() != 0 || next.Second() != 0 {
		t.Fatalf("want 08:00 UTC, got %v", next)
	}
	exec(t, old.database, "UPDATE _tram_schedules SET next_at = 0")
	must(t, old.database.Close())
	database := open(t, url)
	p := start(t, queue{database, mailQueue}, s)
	exec(t, database, "ALTER TABLE _tram_jobs RENAME TO offline_jobs")
	if err := p.tick(ctx); err == nil || integer(t, database, deadline) != 0 {
		t.Fatal("lost occurrence on failed insert")
	}
	exec(t, database, "ALTER TABLE offline_jobs RENAME TO _tram_jobs")
	for range 3 {
		must(t, p.tick(ctx))
		if integer(t, database, deadline) == 0 || integer(t, database, "SELECT count(*) FROM _tram_jobs") != 1 {
			t.Fatal("expected one pending run after downtime")
		}
		exec(t, database, "UPDATE _tram_schedules SET next_at = 0")
	}
	edited := start(t, queue{database, mailQueue}, Cron("@every 2s", job))
	if integer(t, database, deadline) == 0 {
		t.Fatal("schedule change kept an old deadline")
	}
	must(t, edited.perform(ctx))
	exec(t, database, "UPDATE _tram_schedules SET next_at = 0")
	must(t, p.tick(ctx))
	if integer(t, database, deadline) != 0 {
		t.Fatal("old scheduler advanced a changed schedule")
	}
	must(t, edited.tick(ctx))
	tx, err := database.BeginTx(ctx, nil)
	must(t, err)
	defer tx.Rollback()
	if err := p.EnqueueJob(ctx, tx, job.Name()); err == nil {
		t.Fatal("older worker queued manual work for a changed schedule")
	}
	must(t, edited.EnqueueJob(ctx, tx, job.Name()))
	must(t, tx.Commit())
	for range 2 {
		if err := p.perform(ctx); !errors.Is(err, sql.ErrNoRows) {
			t.Fatal("older worker consumed changed schedule")
		}
		must(t, edited.perform(ctx))
	}
}

func TestCompetingSchedulersAndWorkers(t *testing.T) {
	ctx := t.Context()
	url := databaseURL(t)
	must(t, db.Migrate(ctx, "", Schema))
	database := open(t, url)
	exec(t, database, "CREATE TABLE effects (id INTEGER)")
	s := Cron("@daily", Define("digest", func(tx *app.Tx) error {
		if _, err := tx.DB().ExecContext(tx, "INSERT INTO effects VALUES (1)"); err != nil {
			return err
		}
		return message("digest").DeliverLater(tx)
	}))
	first := start(t, queue{database, mailQueue}, s)
	second := start(t, queue{open(t, url), mailQueue}, s)
	dev := start(t, queue{database, previewQueue}, s)
	race := func(step func(*pool, context.Context) error) {
		t.Helper()
		start := make(chan struct{})
		result := make(chan error, 2)
		for _, p := range []*pool{first, second} {
			go func() { <-start; result <- step(p, ctx) }()
		}
		close(start)
		for range 2 {
			if err := <-result; err != nil && !errors.Is(err, sql.ErrNoRows) {
				t.Fatal(err)
			}
		}
	}
	for i := int64(1); i <= 10; i++ {
		exec(t, database, "UPDATE _tram_schedules SET next_at = 0 WHERE queue = 'smtp'")
		race((*pool).tick)
		if err := dev.perform(ctx); !errors.Is(err, sql.ErrNoRows) {
			t.Fatal("preview consumed production work")
		}
		race((*pool).perform)
		if integer(t, database, "SELECT count(*) FROM effects") != i || integer(t, database, "SELECT count(*) FROM _tram_mail WHERE queue='smtp'") != i || integer(t, database, "SELECT count(*) FROM _tram_jobs") != 0 {
			t.Fatal("expected one effect and one mail per occurrence")
		}
	}
}

func TestUpgradeScheduledClaims(t *testing.T) {
	ctx := t.Context()
	t.Setenv(serve.DevMarkerEnv, "dev")
	url := databaseURL(t)
	must(t, db.Migrate(ctx, "", Schema))
	database := open(t, url)
	// Restore the previous schema with a pending retry.
	exec(t, database, "DROP INDEX _tram_jobs_by_name")
	exec(t, database, "DELETE FROM tram_migrations WHERE version = 'tram:jobs:cron:v2'")
	exec(t, database, "INSERT INTO _tram_jobs (queue, name, attempts, available_at) VALUES ('smtp', 'digest', 3, 0)")
	job := Define("digest", func(tx *app.Tx) error { return message("retried").DeliverLater(tx) })
	// Stop at Listen without starting the server.
	boot := func(schedules ...Schedule) error {
		return Serve(ctx, "invalid", database, http.NotFoundHandler(), schedules...)
	}
	if _, ok := errors.AsType[*net.OpError](boot()); !ok {
		t.Fatal("mail-only deployment failed before listening")
	}
	for _, s := range []Schedule{Cron("@daily", job), Drain(job)} {
		if err := boot(s); err == nil || !strings.Contains(err.Error(), "jobs.Schema") {
			t.Fatalf("expected migration diagnostic before listening, got %v", err)
		}
	}
	// A conflicting object must fail the migration and roll back its marker.
	exec(t, database, "CREATE INDEX _tram_jobs_by_name ON _tram_jobs (attempts)")
	if err := db.Migrate(ctx, "", Schema); err == nil ||
		integer(t, database, "SELECT count(*) FROM tram_migrations WHERE version = 'tram:jobs:cron:v2'") != 0 {
		t.Fatal("adopted an unrelated index or kept a failed upgrade marker")
	}
	exec(t, database, "DROP INDEX _tram_jobs_by_name")
	for range 2 {
		must(t, db.Migrate(ctx, "", Schema))
	}
	if _, ok := errors.AsType[*net.OpError](boot(Drain(job))); !ok {
		t.Fatal("upgraded worker failed before listening")
	}
	if integer(t, database, "SELECT attempts FROM _tram_jobs") != 3 {
		t.Fatal("upgrade changed retry state")
	}
	must(t, start(t, queue{database, mailQueue}, Drain(job)).perform(ctx))
	if integer(t, database, "SELECT count(*) FROM _tram_jobs") != 0 ||
		integer(t, database, "SELECT count(*) FROM _tram_mail WHERE subject = 'retried'") != 1 {
		t.Fatal("upgrade lost a pending retry")
	}

	// A partial restore can leave the marker and even the index name.
	replacements := []string{
		"",
		"_tram_mail (queue)",
		"_tram_jobs (queue, name, id, available_at)",
		"_tram_jobs (queue, name, available_at, id DESC)",
	}
	if database.IsPostgres() {
		replacements = append(replacements,
			`_tram_jobs (queue COLLATE "C", name, available_at, id)`,
			"_tram_jobs (queue, name text_pattern_ops, available_at, id)")
	} else {
		replacements = append(replacements, "_tram_jobs (queue, name COLLATE NOCASE, available_at, id)")
	}
	for _, replacement := range replacements {
		exec(t, database, "DROP INDEX IF EXISTS _tram_jobs_by_name")
		if replacement != "" {
			exec(t, database, "CREATE INDEX _tram_jobs_by_name ON "+replacement)
		}
		for _, err := range []error{boot(Drain(job)), db.Migrate(ctx, "", Schema)} {
			if err == nil || !strings.Contains(err.Error(), "restore the index") {
				t.Fatalf("index %q: expected restore diagnostic, got %v", replacement, err)
			}
		}
	}
}

func TestIdleClockPoll(t *testing.T) {
	ctx := t.Context()
	database := open(t, databaseURL(t))
	must(t, db.Migrate(ctx, "", Schema))
	q := queue{database, mailQueue}
	work := func(*app.Tx) error { return nil }
	retired := Drain(Define("retired", work))
	p := start(t, q, retired, Cron("@daily", Define("first", work)), Cron("@weekly", Define("second", work)))
	draining := start(t, q, retired)
	manual := start(t, q, OnDemand(Define("manual", work)))
	exec(t, database, "UPDATE _tram_schedules SET next_at = 4102444800 WHERE expression <> 'drain'")
	// databaseURL uses a file for SQLite, so closing connections preserves
	// the database. With no idle connections, each standalone query closes
	// one connection on this private pool.
	database.SetMaxIdleConns(0)
	check := func(p *pool, want int64) {
		t.Helper()
		before := database.Stats().MaxIdleClosed
		must(t, p.tick(ctx))
		if got := database.Stats().MaxIdleClosed - before; got != want {
			t.Fatalf("idle poll closed %d connections, want %d", got, want)
		}
	}
	check(p, 1)
	check(draining, 0)
	check(manual, 0)
}

func TestRejectedOccurrenceDoesNotBlockOtherSchedules(t *testing.T) {
	ctx := t.Context()
	database := open(t, databaseURL(t))
	must(t, db.Migrate(ctx, "", Schema))
	work := func(*app.Tx) error { return nil }
	p := start(t, queue{database, mailQueue}, Cron("@daily", Define("broken", work)), Cron("@daily", Define("healthy", work)))
	exec(t, database, "UPDATE _tram_schedules SET next_at = CASE WHEN name = 'broken' THEN 1 ELSE 2 END")
	if database.IsPostgres() {
		exec(t, database, "ALTER TABLE _tram_jobs ADD CONSTRAINT reject_broken CHECK (name <> 'broken')")
	} else {
		exec(t, database, `CREATE TRIGGER reject_broken BEFORE INSERT ON _tram_jobs
			WHEN NEW.name = 'broken' BEGIN SELECT RAISE(ABORT, 'rejected'); END`)
	}
	if p.tick(ctx) == nil {
		t.Fatal("did not report rejected occurrence")
	}
	if integer(t, database, "SELECT next_at FROM _tram_schedules WHERE name = 'broken'") != 1 {
		t.Fatal("advanced a rejected occurrence")
	}
	if integer(t, database, "SELECT count(*) FROM _tram_jobs WHERE name = 'healthy' AND scheduled") != 1 {
		t.Fatal("withheld the healthy job")
	}
}

type clockFunc func(time.Time) time.Time

func (f clockFunc) Next(now time.Time) time.Time { return f(now) }

func TestTickRefreshesTimeBetweenAdvances(t *testing.T) {
	ctx := t.Context()
	url := databaseURL(t)
	database := open(t, url)
	observer := open(t, url)
	must(t, db.Migrate(ctx, "", Schema))
	work := func(*app.Tx) error { return nil }
	p := start(t, queue{database, mailQueue}, Cron("@every 2s", Define("first", work)), Cron("@every 2s", Define("second", work)))
	exec(t, database, "UPDATE _tram_schedules SET next_at = CASE WHEN name = 'first' THEN 1 ELSE 2 END")

	// Hold the first advance across a database second. The second job
	// should get its own enqueue time and its next deadline two seconds later.
	first := p.entries["first"]
	clock := first.clock
	var later int64
	first.clock = clockFunc(func(now time.Time) time.Time {
		wait, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		for later <= now.Unix() {
			time.Sleep(10 * time.Millisecond)
			must(t, observer.QueryRowContext(wait, "SELECT "+p.now()).Scan(&later))
		}
		return clock.Next(now)
	})
	p.entries["first"] = first
	must(t, p.tick(ctx))
	at := integer(t, database, "SELECT available_at FROM _tram_jobs WHERE name = 'second'")
	next := integer(t, database, "SELECT next_at FROM _tram_schedules WHERE name = 'second'")
	if later == 0 || at < later || next != at+2 {
		t.Fatalf("after observing %d, second run queued at %d with deadline %d", later, at, next)
	}
}

func TestTickStopsAtBusySQLiteWriter(t *testing.T) {
	ctx := t.Context()
	url := databaseURL(t)
	database := open(t, url)
	if database.IsPostgres() {
		t.Skip("SQLite has a single writer")
	}
	must(t, db.Migrate(ctx, "", Schema))
	work := func(*app.Tx) error { return nil }
	p := start(t, queue{database, mailQueue}, Cron("@daily", Define("first", work)), Cron("@daily", Define("second", work)))
	exec(t, database, "UPDATE _tram_schedules SET next_at = 1")
	writer, err := open(t, url).BeginTx(ctx, nil)
	must(t, err)
	defer writer.Rollback()
	_, err = writer.ExecContext(ctx, "UPDATE _tram_schedules SET next_at = 2")
	must(t, err)

	// BEGIN now waits before the schedule clock runs. Count connections
	// as in TestIdleClockPoll, with a short timeout on every new one.
	pool, err := sql.Open("sqlite", url+"?_txlock=immediate&_pragma=busy_timeout(1)")
	must(t, err)
	defer pool.Close()
	pool.SetMaxIdleConns(0)
	p.database = &db.Database{DB: pool}
	var busy interface{ Code() int }
	if err := p.tick(ctx); !errors.As(err, &busy) || busy.Code() != 5 {
		t.Fatalf("want SQLITE_BUSY, got %v", err)
	}
	if got := pool.Stats().MaxIdleClosed; got != 2 {
		t.Fatalf("want one deadline query and one attempt to begin, got %d connections", got)
	}
	must(t, writer.Rollback())
	must(t, p.tick(ctx))
	if integer(t, database, "SELECT count(*) FROM _tram_jobs") != 2 {
		t.Fatal("lost work after releasing the writer")
	}
}

func TestOnDemandKeepsAcceptedRunsWithoutAClock(t *testing.T) {
	ctx := t.Context()
	database := open(t, databaseURL(t))
	must(t, db.Migrate(ctx, "", Schema))
	q := queue{database, mailQueue}
	digest := Define("digest", func(tx *app.Tx) error { return message("digest").DeliverLater(tx) })
	other := Define("other", func(tx *app.Tx) error { return message("other").DeliverLater(tx) })
	daily := start(t, q, Cron("@daily", digest))
	exec(t, database, "UPDATE _tram_schedules SET next_at = 0")
	must(t, daily.tick(ctx))
	exec(t, database, "UPDATE _tram_jobs SET available_at = 9000000000, attempts = 1")
	enqueue := func(p *pool) error {
		tx, err := database.BeginTx(ctx, nil)
		must(t, err)
		defer tx.Rollback()
		if err := digest.PerformLater(app.NewTx(ctx, tx, p)); err != nil {
			return err
		}
		return tx.Commit()
	}
	must(t, enqueue(daily))
	current := start(t, q, OnDemand(digest), Cron("@every 24h", other))
	if err := enqueue(daily); err == nil {
		t.Fatal("obsolete producer still accepted a digest")
	}
	if err := daily.perform(ctx); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("obsolete worker claim: %v", err)
	}
	must(t, enqueue(current))
	exec(t, database, "UPDATE _tram_schedules SET next_at = 0")
	must(t, daily.tick(ctx))
	must(t, current.tick(ctx))
	for range 3 {
		must(t, current.perform(ctx))
	}
	if integer(t, database, "SELECT count(*) FROM _tram_mail WHERE subject = 'digest'") != 2 ||
		integer(t, database, "SELECT count(*) FROM _tram_mail WHERE subject = 'other'") != 1 ||
		integer(t, database, "SELECT count(*) FROM _tram_jobs WHERE scheduled AND attempts = 1 AND available_at = 9000000000") != 1 {
		t.Fatal("lost explicit or scheduled work, or ran retry early")
	}
	restarted := start(t, q, OnDemand(digest))
	exec(t, database, "UPDATE _tram_jobs SET available_at = 0")
	must(t, restarted.perform(ctx))
	must(t, restarted.tick(ctx))
	must(t, daily.tick(ctx))
	must(t, current.tick(ctx))
	if integer(t, database, "SELECT count(*) FROM _tram_jobs") != 0 ||
		integer(t, database, "SELECT count(*) FROM _tram_mail WHERE subject = 'digest'") != 3 {
		t.Fatal("lost delayed digest or scheduled an extra one")
	}
	start(t, q, Drain(digest))
	if err := enqueue(restarted); err == nil {
		t.Fatal("on-demand producer still accepted a digest during drain")
	}
}

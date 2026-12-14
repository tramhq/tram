package jobs

import (
	"context"
	"testing"
	"time"

	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/db"
)

func TestInstallDuringJob(t *testing.T) {
	ctx := t.Context()
	url := databaseURL(t)
	must(t, db.Migrate(ctx, "", Schema))
	primary, second := open(t, url), open(t, url)
	exec(t, primary, "CREATE TABLE stories (revision INTEGER)")
	exec(t, primary, "INSERT INTO stories VALUES (1)")

	var replacement, addition *pool
	digest := Define("digest", func(tx *app.Tx) error {
		if _, err := tx.DB().ExecContext(tx, "UPDATE stories SET revision = revision + 1"); err != nil {
			return err
		}
		// The handler owns the SQLite writer or a PostgreSQL share lock on
		// digest until it returns. Install on another pool before commit.
		boot, cancel := context.WithTimeout(tx, 2*time.Second)
		defer cancel()
		if err := replacement.install(boot); err != nil {
			t.Fatalf("install unchanged schedules during digest: %v", err)
		}
		// On PostgreSQL another copy can add a clock without writing
		// this digest's registration. SQLite still needs its writer.
		if addition != nil {
			if err := addition.install(boot); err != nil {
				t.Fatalf("add weekly report during digest: %v", err)
			}
		}
		var revision int
		must(t, second.QueryRowContext(boot, "SELECT revision FROM stories").Scan(&revision))
		if revision != 1 || integer(t, second, "SELECT count(*) FROM _tram_jobs WHERE scheduled AND attempts = 0") != 1 {
			t.Fatal("expected the committed story and the pending digest")
		}
		return nil
	})
	refresh := DefineWithID("refresh", func(*app.Tx, int64) error { return nil })
	daily := Cron("@daily", digest)
	worker := start(t, queue{primary, mailQueue}, daily, refresh.OnDemand())
	// Ignore matching preview jobs and names still used by another version.
	start(t, queue{primary, previewQueue}, daily, refresh.OnDemand())
	start(t, queue{primary, mailQueue}, OnDemand(Define("refresh", digest.Perform)))
	exec(t, primary, "UPDATE _tram_schedules SET next_at = 0 WHERE name = 'digest'")
	must(t, worker.tick(ctx))
	exec(t, primary, "UPDATE _tram_schedules SET next_at = 1 WHERE name = 'digest' AND queue = 'smtp'")
	var err error
	replacement, err = (queue{second, mailQueue}).register([]Schedule{refresh.OnDemand(), daily})
	must(t, err)
	if second.IsPostgres() {
		weekly := Cron("@weekly", Define("report", func(*app.Tx) error { return nil }))
		addition, err = (queue{second, mailQueue}).register([]Schedule{daily, refresh.OnDemand(), weekly})
		must(t, err)
		// A competing install must not be able to change refresh after
		// we checked it but before we finish installing the report.
		report := addition.entries["report"]
		clock := report.clock
		report.clock = clockFunc(func(now time.Time) time.Time {
			if integer(t, primary, `SELECT count(*) FROM (
				SELECT 1 FROM _tram_schedules WHERE queue = 'smtp' AND name = 'refresh:i64'
				FOR NO KEY UPDATE SKIP LOCKED
			) available`) != 0 {
				t.Fatal("another installer could change refresh mid-install")
			}
			return clock.Next(now)
		})
		addition.entries["report"] = report
	}
	must(t, worker.perform(ctx))
	if addition != nil && integer(t, second, `SELECT count(*) FROM _tram_schedules
		WHERE queue = 'smtp' AND name = 'report' AND expression = '@weekly' AND next_at > 0`) != 1 {
		t.Fatal("weekly report not installed")
	}
	if integer(t, second, "SELECT revision FROM stories") != 2 || integer(t, second, "SELECT count(*) FROM _tram_jobs") != 0 ||
		integer(t, second, "SELECT next_at FROM _tram_schedules WHERE name = 'digest' AND queue = 'smtp'") != 1 {
		t.Fatal("expected one committed revision, no pending job and the overdue deadline")
	}
}

func TestInstallOnReader(t *testing.T) {
	ctx := t.Context()
	url := databaseURL(t)
	must(t, db.Migrate(ctx, "", Schema))
	schedule := Cron("@daily", Define("digest", func(*app.Tx) error { return nil }))
	start(t, queue{open(t, url), mailQueue}, schedule)
	reader, err := db.OpenReader(ctx, url)
	must(t, err)
	defer reader.Close()
	p, err := (queue{reader, mailQueue}).register([]Schedule{schedule})
	must(t, err)
	if err := p.install(ctx); err == nil {
		t.Fatal("accepted an unchanged schedule on a read-only connection")
	}
}

func TestInstallWithoutScheduleKey(t *testing.T) {
	ctx := t.Context()
	url := databaseURL(t)
	must(t, db.Migrate(ctx, "", Schema))
	database := open(t, url)
	work := func(*app.Tx) error { return nil }
	p := start(t, queue{database, mailQueue}, OnDemand(Define("first", work)), OnDemand(Define("second", work)))
	exec(t, database, "ALTER TABLE _tram_schedules RENAME TO original")
	exec(t, database, "CREATE TABLE _tram_schedules AS SELECT * FROM original")
	if err := p.install(ctx); err == nil {
		t.Error("accepted schedules without their unique key")
	}
	exec(t, database, "UPDATE _tram_schedules SET name = 'first'")
	if err := p.install(ctx); err == nil {
		t.Error("accepted duplicate rows in place of another name")
	}
}

func TestInstallChangedRegistrationsTogether(t *testing.T) {
	ctx := t.Context()
	url := databaseURL(t)
	must(t, db.Migrate(ctx, "", Schema))
	database := open(t, url)
	q := queue{database, mailQueue}
	work := func(*app.Tx) error { return nil }
	digest := Define("digest", work)
	hourly := Cron("@hourly", Define("hourly", work))
	refresh := DefineWithID("refresh", func(*app.Tx, uint64) error { return nil })
	start(t, q, Cron("@daily", digest), hourly, OnDemand(Define("refresh", work)))
	start(t, q, DefineWithID("refresh", func(*app.Tx, int64) error { return nil }).OnDemand())
	schedules := []Schedule{Drain(digest), hourly, refresh.OnDemand()}
	start(t, queue{database, previewQueue}, schedules...)
	exec(t, database, "UPDATE _tram_schedules SET next_at = 1 WHERE queue = 'smtp'")
	p, err := q.register(schedules)
	must(t, err)
	// Reject the last insert in name order. The earlier switch to drain must
	// roll back too. The preview and earlier signatures are no substitute.
	exec(t, database, `ALTER TABLE _tram_schedules ADD COLUMN reject INTEGER
		CHECK (reject IS NOT NULL OR queue <> 'smtp' OR name <> 'refresh:u64')`)
	if err := p.install(ctx); err == nil || integer(t, database, `SELECT count(*) FROM _tram_schedules
		WHERE queue = 'smtp' AND name = 'digest' AND expression = '@daily' AND next_at = 1`) != 1 {
		t.Fatal("a rejected registration left the new schedule partly installed")
	}
	exec(t, database, "ALTER TABLE _tram_schedules DROP COLUMN reject")
	must(t, p.install(ctx))
	if integer(t, database, `SELECT count(*) FROM _tram_schedules WHERE queue = 'smtp' AND (
		(name = 'digest' AND expression = 'drain' AND next_at = 0) OR
		(name = 'hourly' AND expression = '@hourly' AND next_at = 1) OR
		(name IN ('refresh','refresh:i64','refresh:u64') AND expression = 'on_demand'))`) != 5 {
		t.Fatal("expected the drain, original deadline and all three versions of refresh")
	}
}

func TestInstallWithDeferrableScheduleKey(t *testing.T) {
	ctx := t.Context()
	url := databaseURL(t)
	database := open(t, url)
	if !database.IsPostgres() {
		t.Skip("PostgreSQL deferrable primary key")
	}
	must(t, db.Migrate(ctx, "", Schema))
	job := Define("digest", func(*app.Tx) error { return nil })
	p := start(t, queue{database, mailQueue}, OnDemand(job))
	exec(t, database, `ALTER TABLE _tram_schedules DROP CONSTRAINT _tram_schedules_pkey,
		ADD PRIMARY KEY (queue, name) DEFERRABLE INITIALLY DEFERRED`)
	err := p.install(ctx)
	if state, ok := err.(interface{ SQLState() string }); !ok || state.SQLState() != "55000" {
		t.Fatalf("expected PostgreSQL to reject the deferrable conflict key, got %v", err)
	}
}

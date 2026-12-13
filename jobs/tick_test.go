package jobs

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/db"
)

func TestTickDuringScheduledJob(t *testing.T) {
	ctx := t.Context()
	url := databaseURL(t)
	database := open(t, url)
	if !database.IsPostgres() {
		t.Skip("SQLite has a single writer")
	}
	must(t, db.Migrate(ctx, "", Schema))

	var scheduler *pool
	var slowRuns, otherRuns int
	slow := Define("slow", func(tx *app.Tx) error {
		slowRuns++
		if slowRuns == 1 {
			// Poll from another connection while the worker still holds
			// the claim and a shared lock on this schedule.
			poll, cancel := context.WithTimeout(tx, 5*time.Second)
			defer cancel()
			for range 2 {
				if err := scheduler.tick(poll); err != nil {
					t.Fatalf("tick while slow was running: %v", err)
				}
				if integer(t, database, "SELECT count(*) FROM _tram_jobs WHERE name='other' AND scheduled") != 1 {
					t.Fatal("expected one other run before slow finished")
				}
			}
		}
		return nil
	})
	other := Define("other", func(*app.Tx) error {
		otherRuns++
		return nil
	})
	schedules := []Schedule{Cron("@every 24h", slow), Cron("@every 24h", other)}
	scheduler = start(t, queue{database, mailQueue}, schedules...)
	worker := start(t, queue{open(t, url), mailQueue}, schedules...)
	exec(t, database, "UPDATE _tram_schedules SET next_at=0 WHERE name='slow'")
	must(t, scheduler.tick(ctx))
	exec(t, database, "UPDATE _tram_schedules SET next_at=0")
	must(t, worker.perform(ctx))

	// The next poll must pick up slow's missed deadline exactly once.
	must(t, scheduler.tick(ctx))
	must(t, worker.perform(ctx))
	must(t, worker.perform(ctx))
	must(t, scheduler.tick(ctx))
	if slowRuns != 2 || otherRuns != 1 || integer(t, database, "SELECT count(*) FROM _tram_jobs") != 0 {
		t.Fatalf("want two slow runs, one other and no pending jobs, got slow=%d other=%d", slowRuns, otherRuns)
	}
}

func TestTickAmongIdleSchedules(t *testing.T) {
	ctx := t.Context()
	url := databaseURL(t)
	must(t, db.Migrate(ctx, "", Schema))
	database := open(t, url)
	q := queue{database, mailQueue}
	work := func(*app.Tx) error { return nil }
	changed := Define("changed", work)
	schedules := []Schedule{Cron("@every 24h", changed), Drain(Define("retired", work))}
	for i := range 126 {
		schedules = append(schedules, Cron("@every 24h", Define(fmt.Sprintf("job%d", i), work)))
	}
	p := start(t, q, schedules...)
	start(t, q, Cron("@every 48h", changed))
	// Neither the obsolete expression nor the drain can produce work.
	exec(t, database, "UPDATE _tram_schedules SET next_at=0 WHERE name='changed'")
	before := time.Now()
	for range 10 {
		must(t, p.tick(ctx))
	}
	t.Logf("128 registrations, ten idle polls: %v", time.Since(before))
	if integer(t, database, "SELECT count(*) FROM _tram_jobs") != 0 {
		t.Fatal("idle poll queued work")
	}

	exec(t, database, "UPDATE _tram_schedules SET next_at=0 WHERE name='job125'")
	before = time.Now()
	must(t, p.tick(ctx))
	t.Logf("one due: %v", time.Since(before))
	if integer(t, database, "SELECT count(*) FROM _tram_jobs") != 1 ||
		integer(t, database, `SELECT count(*) FROM _tram_jobs JOIN _tram_schedules USING (queue,name)
			WHERE scheduled AND name='job125' AND next_at>0`) != 1 ||
		integer(t, database, "SELECT count(*) FROM _tram_schedules WHERE next_at=0 AND name IN ('changed','retired')") != 2 {
		t.Fatal("expected only job125 to advance and enqueue")
	}
}

package jobs

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/db"
)

func TestDrainCommittedJobs(t *testing.T) {
	ctx := t.Context()
	url := databaseURL(t)
	must(t, db.Migrate(ctx, "", Schema))
	database := open(t, url)
	q := queue{database, mailQueue}
	fail := true
	job := Define("digest", func(tx *app.Tx) error {
		if err := message("digest").DeliverLater(tx); err != nil {
			return err
		}
		if fail {
			return errors.New("retry")
		}
		return nil
	})
	reader, err := db.OpenReader(ctx, url)
	must(t, err)
	defer reader.Close()
	remaining := func(want int64) {
		t.Helper()
		got, err := job.Remaining(ctx, reader)
		must(t, err)
		if got != want {
			t.Fatalf("remaining = %d, want %d", got, want)
		}
	}
	if _, err := job.Remaining(ctx, reader); err == nil {
		t.Fatal("reported a count without a schedule")
	}
	daily := Cron("@daily", job)
	old := start(t, q, daily)
	if _, err := job.Remaining(ctx, reader); err == nil {
		t.Fatal("reported a count for an active schedule")
	}
	exec(t, database, "UPDATE _tram_schedules SET next_at = 0")
	must(t, old.tick(ctx))
	tx, err := database.BeginTx(ctx, nil)
	must(t, err)
	defer tx.Rollback()
	must(t, job.PerformLater(app.NewTx(ctx, tx, old)))
	if database.IsPostgres() {
		// Even an unchanged restart locks schedules in name order. Waiting
		// for an enqueue here could deadlock a request queueing in reverse.
		restart, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		must(t, old.install(restart))
	}
	must(t, tx.Commit())
	exec(t, database, "UPDATE _tram_jobs SET available_at = 9000000000 WHERE NOT scheduled")

	draining := start(t, q, Drain(job))
	for _, producer := range []*pool{old, draining} {
		must(t, producer.tick(ctx))
		tx, err := database.BeginTx(ctx, nil)
		must(t, err)
		defer tx.Rollback()
		if err := job.PerformLater(app.NewTx(ctx, tx, producer)); err == nil {
			t.Fatal("accepted new work during drain")
		}
		must(t, tx.Rollback())
	}
	if err := old.perform(ctx); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("stale worker claim: %v", err)
	}
	remaining(2)
	must(t, draining.perform(ctx))
	if integer(t, database, "SELECT count(*) FROM _tram_mail") != 0 || integer(t, database, "SELECT attempts FROM _tram_jobs WHERE scheduled") != 1 {
		t.Fatal("failed attempt committed effects or lost retry")
	}
	remaining(2)
	fail = false
	restarted := start(t, queue{open(t, url), mailQueue}, Drain(job))
	exec(t, database, "UPDATE _tram_jobs SET available_at = 0")
	for _, want := range []int64{1, 0} {
		must(t, restarted.perform(ctx))
		remaining(want)
	}
	must(t, restarted.tick(ctx))
	remaining(0)
	if integer(t, database, "SELECT count(*) FROM _tram_mail WHERE subject = 'digest'") != 2 {
		t.Fatal("lost queued mail after drain")
	}
	start(t, q, daily)
	if _, err := job.Remaining(ctx, reader); err == nil {
		t.Fatal("reported zero after Cron was restored")
	}
}

func TestDrainOnlyOneDeploymentJob(t *testing.T) {
	ctx := t.Context()
	url := databaseURL(t)
	must(t, db.Migrate(ctx, "", Schema))
	database := open(t, url)
	job := Define("digest", func(tx *app.Tx) error { return message("preview").DeliverLater(tx) })
	other := Define("other", func(tx *app.Tx) error { return message("other").DeliverLater(tx) })
	preview := start(t, queue{database, previewQueue}, Cron("@daily", job))
	deployment := start(t, queue{database, mailQueue}, Drain(job), Cron("@daily", other))
	exec(t, database, "UPDATE _tram_schedules SET next_at = 0")
	must(t, preview.tick(ctx))
	must(t, deployment.tick(ctx))
	if got, err := job.Remaining(ctx, database); err != nil || got != 0 {
		t.Fatalf("expected only preview and unrelated work, got %d, %v", got, err)
	}
	must(t, deployment.perform(ctx))
	must(t, preview.perform(ctx))
	if integer(t, database, "SELECT count(*) FROM _tram_mail WHERE queue = 'smtp' AND subject = 'other'") != 1 ||
		integer(t, database, "SELECT count(*) FROM _tram_mail WHERE queue = 'preview' AND subject = 'preview'") != 1 {
		t.Fatal("drain changed another job or preview work")
	}
}

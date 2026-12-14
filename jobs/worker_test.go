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

func TestJobFailureRollsBackAndRetries(t *testing.T) {
	ctx := t.Context()
	url := databaseURL(t)
	must(t, db.Migrate(ctx, "", Schema))
	database := open(t, url)
	exec(t, database, "CREATE TABLE effects (id INTEGER PRIMARY KEY)")
	attempt := 0
	job := Define("summary", func(tx *app.Tx) error {
		if pg, err := tx.IsPostgres(); err != nil || pg != database.IsPostgres() {
			t.Fatalf("job database: postgres=%v, err=%v", pg, err)
		}
		attempt++
		if attempt == 1 {
			// The worker must retain its own handle to commit the retry.
			*tx = app.Tx{}
			panic("private detail")
		}
		if _, err := tx.DB().ExecContext(tx, "INSERT INTO effects VALUES (1)"); err != nil {
			return err
		}
		if err := message("digest").DeliverLater(tx); err != nil {
			return err
		}
		switch attempt {
		case 2:
			panic("private detail")
		case 3:
			// On PostgreSQL this also poisons the transaction.
			_, err := tx.DB().ExecContext(tx, "INSERT INTO effects VALUES (1)")
			return err
		}
		return nil
	})
	p := start(t, queue{database, previewQueue}, Cron("@daily", job))
	exec(t, database, "UPDATE _tram_schedules SET next_at = 0")
	must(t, p.tick(ctx))
	for i := int64(1); i <= 3; i++ {
		before := integer(t, database, "SELECT "+p.now())
		must(t, p.perform(ctx))
		var attempts, due, after int64
		must(t, database.QueryRowContext(ctx, "SELECT attempts, available_at, "+p.now()+" FROM _tram_jobs").Scan(&attempts, &due, &after))
		if attempts != i || due < before+1<<i || due > after+1<<i {
			t.Fatalf("attempt %d did not schedule a %d second retry", i, 1<<i)
		}
		if integer(t, database, "SELECT count(*) FROM effects") != 0 || integer(t, database, "SELECT count(*) FROM _tram_mail") != 0 {
			t.Fatal("failed attempt committed writes")
		}
		exec(t, database, "UPDATE _tram_jobs SET available_at = 0")
	}
	must(t, p.perform(ctx))
	if integer(t, database, "SELECT count(*) FROM effects") != 1 || integer(t, database, "SELECT count(*) FROM _tram_mail WHERE queue='preview'") != 1 || integer(t, database, "SELECT count(*) FROM _tram_jobs") != 0 {
		t.Fatal("successful retry did not commit all effects together")
	}
}

func TestExplicitEnqueueAndCancellation(t *testing.T) {
	ctx := t.Context()
	url := databaseURL(t)
	must(t, db.Migrate(ctx, "", Schema))
	database := open(t, url)
	worker, cancel := context.WithCancel(ctx)
	defer cancel()
	job := Define("summary", func(tx *app.Tx) error {
		if err := message("digest").DeliverLater(tx); err != nil {
			return err
		}
		cancel()
		return nil
	})
	p := start(t, queue{database, mailQueue}, Cron("@daily", job))
	tx, err := database.BeginTx(ctx, nil)
	must(t, err)
	defer tx.Rollback()
	c := app.NewTx(ctx, tx, p)
	if err := Define("unknown", job.Perform).PerformLater(c); err == nil {
		t.Fatal("accepted an unregistered job")
	}
	must(t, job.PerformLater(c))
	must(t, tx.Rollback())
	if err := p.perform(ctx); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("rollback left work pending")
	}
	tx, err = database.BeginTx(ctx, nil)
	must(t, err)
	defer tx.Rollback()
	must(t, job.PerformLater(app.NewTx(ctx, tx, p)))
	must(t, tx.Commit())
	if err := p.perform(worker); err == nil || worker.Err() == nil {
		t.Fatal("canceled job reported success")
	}
	if integer(t, database, "SELECT count(*) FROM _tram_mail") != 0 || integer(t, database, "SELECT count(*) FROM _tram_jobs") != 1 {
		t.Fatal("canceled job changed durable state")
	}
	// A different set of handlers cannot acknowledge the pending job.
	other := start(t, p.queue, Cron("@daily", Define("other", job.Perform)))
	if err := other.perform(ctx); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("consumed unknown work")
	}
	must(t, p.perform(ctx))
	if integer(t, database, "SELECT count(*) FROM _tram_mail") != 1 || integer(t, database, "SELECT count(*) FROM _tram_jobs") != 0 {
		t.Fatal("failed to recover canceled work")
	}
}

func TestCommitFailureDoesNotStarveOtherJobs(t *testing.T) {
	ctx := t.Context()
	url := databaseURL(t)
	must(t, db.Migrate(ctx, "", Schema))
	database := open(t, url)
	exec(t, database, "CREATE TABLE parents (id INTEGER PRIMARY KEY)")
	exec(t, database, "CREATE TABLE children (parent_id INTEGER REFERENCES parents(id) DEFERRABLE INITIALLY DEFERRED)")
	p := start(t, queue{database, mailQueue},
		Cron("@daily", Define("bad", func(tx *app.Tx) error {
			_, err := tx.DB().ExecContext(tx, "INSERT INTO children VALUES (5)")
			return err
		})),
		Cron("@daily", Define("good", func(tx *app.Tx) error { return message("good").DeliverLater(tx) })))
	exec(t, database, "INSERT INTO _tram_jobs (queue,name,available_at) VALUES ('smtp','bad',0),('smtp','good',1)")
	if err := p.perform(ctx); err == nil {
		t.Fatal("expected commit failure")
	}
	must(t, p.perform(ctx))
	// Neither an old failure nor a lost success response may change state.
	must(t, p.retry(ctx, 1, 1))
	must(t, p.retry(ctx, 2, 1))
	if integer(t, database, "SELECT count(*) FROM _tram_jobs") != 1 ||
		integer(t, database, "SELECT attempts FROM _tram_jobs WHERE name='bad'") != 1 ||
		integer(t, database, "SELECT count(*) FROM children") != 0 ||
		integer(t, database, "SELECT count(*) FROM _tram_mail") != 1 {
		t.Fatal("failed transaction blocked unrelated work or left partial writes")
	}
}

func TestIdleQueuesOnlyRead(t *testing.T) {
	ctx := t.Context()
	url := databaseURL(t)
	must(t, db.Migrate(ctx, "", Schema))
	database := open(t, url)
	p := start(t, queue{database, previewQueue}, Cron("@daily", Define("digest", func(tx *app.Tx) error { return nil })))
	// Simulate another process holding the SQLite writer lock. Use a
	// distant deadline so the test also works across a UTC day boundary.
	exec(t, database, "UPDATE _tram_schedules SET next_at = 9000000000")
	writer, err := open(t, url).BeginTx(ctx, nil)
	must(t, err)
	defer writer.Rollback()
	must(t, p.EnqueueMail(ctx, writer, message("uncommitted")))
	must(t, p.tick(ctx))
	if err := p.perform(ctx); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("job poll: %v", err)
	}
	empty(t, p.queue)
}

func TestScheduleEditBetweenSelectionAndClaim(t *testing.T) {
	ctx := t.Context()
	url := databaseURL(t)
	must(t, db.Migrate(ctx, "", Schema))
	database := open(t, url)
	old := start(t, queue{database, mailQueue}, Cron("@daily", Define("digest", func(tx *app.Tx) error {
		t.Fatal("stale handler ran after a schedule edit")
		return nil
	})))
	exec(t, database, "UPDATE _tram_schedules SET next_at = 0")
	must(t, old.tick(ctx))
	var id int64
	if database.IsPostgres() {
		tx, err := database.BeginTx(ctx, nil)
		must(t, err)
		defer tx.Rollback()
		id, err = old.lockNext(ctx, tx)
		must(t, err)
		must(t, tx.Rollback())
	} else {
		must(t, database.QueryRowContext(ctx, old.candidate, old.args...).Scan(&id))
	}

	// Another process commits a schedule change before the old worker
	// acquires the write lock. Replay its earlier selection deterministically.
	edited := start(t, queue{open(t, url), mailQueue}, Cron("@every 2s", Define("digest", func(tx *app.Tx) error {
		return message("new").DeliverLater(tx)
	})))
	old.candidate = "SELECT j.id FROM _tram_jobs j WHERE j.id = $1"
	if database.IsPostgres() {
		old.candidate = `SELECT available_at, id, true FROM _tram_jobs
			WHERE id = $1 AND (available_at, id) > ($2, $3) LIMIT $4 FOR UPDATE SKIP LOCKED`
	}
	old.args = []any{id}
	if err := old.perform(ctx); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected stale claim to be skipped, got %v", err)
	}
	if integer(t, database, "SELECT attempts FROM _tram_jobs") != 0 {
		t.Fatal("stale worker advanced attempts")
	}
	must(t, edited.perform(ctx))
	if integer(t, database, "SELECT count(*) FROM _tram_mail WHERE subject='new'") != 1 {
		t.Fatal("edited handler did not receive the pending job")
	}
}

func TestSkipLockedBatches(t *testing.T) {
	ctx := t.Context()
	url := databaseURL(t)
	database := open(t, url)
	if !database.IsPostgres() {
		t.Skip("PostgreSQL row locks")
	}
	must(t, db.Migrate(ctx, "", Schema))
	work := func(*app.Tx) error { return nil }
	p := start(t, queue{database, mailQueue},
		Cron("@daily", Define("a", work)), Cron("@daily", Define("b", work)))
	// All times tie. Hold the first candidate, two full batches and part
	// of a third. The next B has a smaller ID than the next A.
	exec(t, database, `INSERT INTO _tram_jobs (queue, name, available_at)
		SELECT 'smtp', CASE WHEN n % 2 = 1 THEN 'a' ELSE 'b' END, 1
		FROM generate_series(1, 40) n ORDER BY n`)
	holder, err := database.BeginTx(ctx, nil)
	must(t, err)
	defer holder.Rollback()
	_, err = holder.ExecContext(ctx, "SELECT id FROM _tram_jobs WHERE id <= 35 FOR UPDATE")
	must(t, err)
	must(t, p.perform(ctx))
	if integer(t, database, "SELECT count(*) FROM _tram_jobs WHERE id = 36") != 0 {
		t.Fatal("skipped the first unlocked job after two full batches")
	}

	_, err = holder.ExecContext(ctx, "SELECT id FROM _tram_jobs WHERE id > 36 FOR UPDATE")
	must(t, err)
	if err := p.perform(ctx); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("all remaining jobs locked, got %v", err)
	}
	must(t, holder.Rollback())
	for range 39 {
		must(t, p.perform(ctx))
	}
	if integer(t, database, "SELECT count(*) FROM _tram_jobs") != 0 {
		t.Fatal("released jobs still pending")
	}
}

func TestSkipLockedSchedule(t *testing.T) {
	database := open(t, databaseURL(t))
	if !database.IsPostgres() {
		t.Skip("PostgreSQL row locks")
	}
	must(t, db.Migrate(t.Context(), "", Schema))
	archive := Define("archive", func(tx *app.Tx) error { return message("archive").DeliverLater(tx) })
	report := Define("report", func(tx *app.Tx) error { return message("report").DeliverLater(tx) })
	reply := Define("reply", func(tx *app.Tx) error {
		// A different connection can lock the rejected run and edit another
		// schedule before this handler finishes.
		integer(t, database, "SELECT id FROM _tram_jobs WHERE name='archive' FOR UPDATE NOWAIT")
		integer(t, database, "SELECT 1 FROM _tram_schedules WHERE name='report' FOR UPDATE NOWAIT")
		return message("reply").DeliverLater(tx)
	})
	p := start(t, queue{database, mailQueue}, OnDemand(archive), OnDemand(report), OnDemand(reply))
	// Reply is due before the first report and wins the tie with the second.
	exec(t, database, `INSERT INTO _tram_jobs (queue,name,available_at) VALUES
		('smtp','archive',0), ('smtp','report',2), ('smtp','reply',1), ('smtp','report',1)`)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	editor, err := database.BeginTx(ctx, nil)
	must(t, err)
	defer editor.Rollback()
	_, err = editor.ExecContext(ctx, "UPDATE _tram_schedules SET expression='drain' WHERE name='archive'")
	must(t, err)
	must(t, p.perform(ctx))
	if integer(t, database, "SELECT count(*) FROM _tram_mail WHERE subject='reply'") != 1 {
		t.Fatal("first poll missed the earliest available job")
	}

	_, err = editor.ExecContext(ctx, "SELECT 1 FROM _tram_schedules FOR UPDATE NOWAIT")
	must(t, err)
	if err := p.perform(ctx); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("all schedules locked, got %v", err)
	}
	if integer(t, database, "SELECT count(*) FROM _tram_jobs WHERE attempts=0") != 3 ||
		integer(t, database, "SELECT count(*) FROM _tram_mail") != 1 {
		t.Fatal("skipped jobs changed attempts or queued mail")
	}
	must(t, editor.Rollback())
	must(t, p.perform(ctx))
	if integer(t, database, "SELECT count(*) FROM _tram_mail WHERE subject='archive'") != 1 {
		t.Fatal("released schedule did not regain its place")
	}
}

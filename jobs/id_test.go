package jobs

import (
	"database/sql"
	"errors"
	"math"
	"net"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/internal/serve"
)

func TestJobIDRegistration(t *testing.T) {
	job := DefineWithID("refresh", func(*app.Tx, int64) error { return nil })
	bound := job.For(0)
	for _, set := range [][]Schedule{
		{OnDemand(bound)}, {Drain(bound)}, {Cron("@daily", bound)},
		{DefineWithID[int64]("refresh", nil).OnDemand()},
		{DefineWithID("refresh:i64", job.work).Drain()},
		{job.OnDemand(), Drain(Define("refresh", bound.Perform))},
		{job.Drain(), DefineWithID("refresh", func(*app.Tx, uint64) error { return nil }).OnDemand()},
	} {
		if _, err := (queue{}).register(set); err == nil {
			t.Fatal("accepted bound, invalid or duplicate registration")
		}
	}
	if _, err := bound.Remaining(t.Context(), nil); err == nil {
		t.Fatal("accepted a bound job for Remaining")
	}
}

func jobTransaction(t *testing.T, p *pool) *app.Transaction {
	t.Helper()
	tx, err := app.BeginTx(t.Context(), p.database, p)
	must(t, err)
	t.Cleanup(func() { tx.Rollback() })
	return tx
}

func TestJobIDUpgrade(t *testing.T) {
	ctx := t.Context()
	t.Setenv(serve.DevMarkerEnv, "dev")
	url := databaseURL(t)
	must(t, db.Migrate(ctx, "", Schema))
	database := open(t, url)
	q := queue{database, mailQueue}
	var plain int
	var signed []int64
	type invoiceID uint64
	var unsigned []invoiceID
	old := Define("refresh", func(*app.Tx) error { plain++; return nil })
	a := DefineWithID("refresh", func(_ *app.Tx, n int64) error { signed = append(signed, n); return nil })
	b := DefineWithID("refresh", func(_ *app.Tx, n invoiceID) error { unsigned = append(unsigned, n); return nil })
	boot := func(s Schedule) error { return Serve(ctx, "invalid", database, http.NotFoundHandler(), s) }

	// An unrelated column, even with the right type, must not be adopted.
	exec(t, database, "DELETE FROM tram_migrations WHERE version = 'tram:jobs:id:v1'")
	if err := boot(a.OnDemand()); err == nil || !strings.Contains(err.Error(), "migration record") {
		t.Fatalf("expected missing ownership diagnostic, got %v", err)
	}
	if db.Migrate(ctx, "", Schema) == nil {
		t.Fatal("adopted an unrelated column")
	}
	exec(t, database, "ALTER TABLE _tram_jobs DROP COLUMN record_id")
	if err := boot(a.Drain()); err == nil || !strings.Contains(err.Error(), "jobs.Schema") {
		t.Fatalf("expected upgrade diagnostic, got %v", err)
	}
	if _, ok := errors.AsType[*net.OpError](boot(OnDemand(old))); !ok {
		t.Fatal("ordinary job needed the record ID migration")
	}
	legacy := start(t, q, OnDemand(old))
	tx := jobTransaction(t, legacy)
	must(t, old.PerformLater(tx.Tx()))
	must(t, tx.Commit())
	for range 2 {
		must(t, db.Migrate(ctx, "", Schema))
	}

	// Each worker claims only its own signature, even after an old restart.
	first := start(t, q, a.OnDemand())
	second := start(t, q, b.OnDemand())
	tx = jobTransaction(t, first)
	if old.PerformLater(tx.Tx()) == nil || b.PerformLater(tx.Tx(), 1) == nil ||
		tx.Tx().EnqueueJob(a.For(1).Name()) == nil {
		t.Fatal("accepted work with a different signature")
	}
	must(t, a.PerformLater(tx.Tx(), math.MinInt64))
	must(t, a.PerformLater(tx.Tx(), 0))
	must(t, tx.Commit())
	tx = jobTransaction(t, second)
	must(t, b.PerformLater(tx.Tx(), math.MaxUint64))
	must(t, tx.Commit())
	must(t, legacy.install(ctx))
	for _, worker := range []*pool{legacy, second, first} {
		must(t, worker.perform(ctx))
		if worker == first {
			must(t, worker.perform(ctx))
		}
		if err := worker.perform(ctx); !errors.Is(err, sql.ErrNoRows) {
			t.Fatal("worker reached another signature")
		}
	}
	if plain != 1 || !slices.Equal(signed, []int64{math.MinInt64, 0}) ||
		!slices.Equal(unsigned, []invoiceID{math.MaxUint64}) || integer(t, database, "SELECT count(*) FROM _tram_jobs") != 0 {
		t.Fatal("upgrade lost or changed a queued run")
	}

	// A partial restore with numeric affinity can silently round large IDs.
	exec(t, database, "ALTER TABLE _tram_jobs DROP COLUMN record_id")
	exec(t, database, "ALTER TABLE _tram_jobs ADD COLUMN record_id BIGINT")
	for _, err := range []error{boot(a.OnDemand()), db.Migrate(ctx, "", Schema)} {
		if err == nil || !strings.Contains(err.Error(), "restore") {
			t.Fatalf("expected restore diagnostic, got %v", err)
		}
	}
}

func TestJobIDRetryAndDrain(t *testing.T) {
	ctx := t.Context()
	url := databaseURL(t)
	must(t, db.Migrate(ctx, "", Schema))
	database := open(t, url)
	q := queue{database, mailQueue}
	var got int64
	next := DefineWithID("next", func(_ *app.Tx, n int64) error { got = n; return nil })
	fail := true
	refresh := DefineWithID("refresh", func(tx *app.Tx, n int64) error {
		if err := next.PerformLater(tx, n); err != nil {
			return err
		}
		if err := message("updated").DeliverLater(tx); err != nil {
			return err
		}
		if fail {
			return errors.New("retry")
		}
		return nil
	})
	p := start(t, q, refresh.OnDemand(), next.OnDemand())
	tx := jobTransaction(t, p)
	must(t, refresh.PerformLater(tx.Tx(), 3))
	must(t, tx.Rollback())
	if err := p.perform(ctx); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected an empty queue after rollback, got %v", err)
	}
	tx = jobTransaction(t, p)
	must(t, refresh.PerformLater(tx.Tx(), 4))
	must(t, tx.Commit())
	before := integer(t, database, "SELECT "+p.now())
	must(t, p.perform(ctx))
	if integer(t, database, "SELECT count(*) FROM _tram_mail") != 0 ||
		integer(t, database, "SELECT count(*) FROM _tram_jobs") != 1 ||
		integer(t, database, "SELECT available_at FROM _tram_jobs WHERE attempts=1 AND record_id='4'") < before+2 {
		t.Fatal("failure lost the retry or committed its effects")
	}
	// Keep that retry in the future while another record finishes.
	exec(t, database, "UPDATE _tram_jobs SET available_at=9000000000")
	fail = false
	tx = jobTransaction(t, p)
	must(t, refresh.PerformLater(tx.Tx(), 6))
	must(t, tx.Commit())
	must(t, p.perform(ctx))
	must(t, p.perform(ctx))
	if got != 6 || integer(t, database, "SELECT count(*) FROM _tram_mail") != 1 ||
		integer(t, database, "SELECT count(*) FROM _tram_jobs WHERE attempts=1 AND record_id='4'") != 1 {
		t.Fatal("a pending retry blocked another record or ran too early")
	}
	draining := start(t, q, refresh.Drain(), next.OnDemand())
	for _, producer := range []*pool{p, draining} {
		tx = jobTransaction(t, producer)
		if refresh.PerformLater(tx.Tx(), 5) == nil {
			t.Fatal("drain accepted another record")
		}
		must(t, tx.Rollback())
	}
	left, err := refresh.Remaining(ctx, database)
	must(t, err)
	if left != 1 {
		t.Fatal("drain missed the pending retry")
	}
	exec(t, database, "UPDATE _tram_jobs SET available_at=0")
	must(t, draining.perform(ctx))
	left, err = refresh.Remaining(ctx, database)
	must(t, err)
	must(t, draining.perform(ctx))
	if left != 0 || got != 4 || integer(t, database, "SELECT count(*) FROM _tram_mail") != 2 ||
		integer(t, database, "SELECT count(*) FROM _tram_jobs") != 0 {
		t.Fatal("retry failed to commit the follow-up job, mail and acknowledgement")
	}
}

func TestJobIDMalformed(t *testing.T) {
	ctx := t.Context()
	url := databaseURL(t)
	must(t, db.Migrate(ctx, "", Schema))
	database := open(t, url)
	calls := 0
	a := DefineWithID("a", func(*app.Tx, int64) error { calls++; return nil })
	b := DefineWithID("b", func(*app.Tx, uint64) error { calls++; return nil })
	p := start(t, queue{database, mailQueue}, a.OnDemand(), b.OnDemand())
	exec(t, database, `INSERT INTO _tram_jobs (queue, name, available_at, record_id) VALUES
		('smtp','a:i64',0,NULL), ('smtp','a:i64',0,''), ('smtp','a:i64',0,'+1'),
		('smtp','a:i64',0,'-0'), ('smtp','a:i64',0,'9223372036854775808'),
		('smtp','b:u64',0,'01'), ('smtp','b:u64',0,'-1'), ('smtp','b:u64',0,'bad'),
		('smtp','b:u64',0,'18446744073709551616')`)
	if !database.IsPostgres() {
		exec(t, database, "INSERT INTO _tram_jobs (queue, name, available_at, record_id) VALUES ('smtp','a:i64',0,x'31')")
	}
	rows := integer(t, database, "SELECT count(*) FROM _tram_jobs")
	for range rows {
		must(t, p.perform(ctx))
	}
	if calls != 0 || integer(t, database, "SELECT count(*) FROM _tram_jobs WHERE attempts=1") != rows {
		t.Fatal("malformed ID reached a handler or failed to back off")
	}
}

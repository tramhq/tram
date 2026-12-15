package jobs

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/internal/testdb"
	"github.com/tramhq/tram/mail"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func databaseURL(t *testing.T) string {
	t.Helper()
	url := testdb.URL(t)
	if url == ":memory:" {
		url = filepath.Join(t.TempDir(), "blog.sqlite3")
	}
	t.Setenv("DATABASE_URL", url)
	return url
}

func open(t *testing.T, url string) *db.Database {
	t.Helper()
	database, err := db.Open(t.Context(), url)
	must(t, err)
	t.Cleanup(func() { must(t, database.Close()) })
	return database
}

func TestSchemaOwnership(t *testing.T) {
	ctx := t.Context()
	database := open(t, databaseURL(t))
	exec := func(query string) {
		t.Helper()
		_, err := database.ExecContext(ctx, query)
		must(t, err)
	}
	must(t, db.Apply(ctx, database))
	exec("INSERT INTO tram_migrations VALUES ('tram:test:v1')")
	exec("CREATE TABLE _tram_mail (id INTEGER PRIMARY KEY)")
	if err := db.Migrate(ctx, "", Schema); err == nil || !strings.Contains(err.Error(), "jobs: install "+installed) {
		t.Fatalf("expected mail installation to fail on the existing table, got %v", err)
	}
	var n int
	must(t, database.QueryRowContext(ctx, "SELECT count(*) FROM tram_migrations WHERE version=$1", installed).Scan(&n))
	if n != 0 || checkSchema(ctx, database) == nil {
		t.Fatal("failed migration claimed ownership")
	}
	exec("ALTER TABLE _tram_mail RENAME TO tram_mail_archive")
	exec("CREATE TABLE tram_mail (id INTEGER PRIMARY KEY)")
	path := filepath.Join(t.TempDir(), "schema.json")
	for range 2 {
		must(t, db.Migrate(ctx, path, Schema))
	}
	data, err := os.ReadFile(path)
	must(t, err)
	if strings.Contains(string(data), `"_tram_mail"`) || !strings.Contains(string(data), `"tram_mail"`) ||
		!strings.Contains(string(data), `"tram_mail_archive"`) {
		t.Fatalf("wrong schema: %s", data)
	}
	exec("DROP TABLE _tram_mail")
	exec("CREATE TABLE _tram_mail (id INTEGER PRIMARY KEY)")
	if err := db.Migrate(ctx, path, Schema); err == nil {
		t.Fatal("hid a replacement table")
	}
}

func message(subject string) mail.Message {
	return mail.Message{From: "from@example.test", To: "to@example.test", Subject: subject, Text: "Hello, 世界!"}
}

func enqueue(t *testing.T, q queue, subject string) {
	t.Helper()
	ctx := t.Context()
	tx, err := q.database.BeginTx(ctx, nil)
	must(t, err)
	defer tx.Rollback()
	must(t, q.EnqueueMail(ctx, tx, message(subject)))
	must(t, tx.Commit())
}

func empty(t *testing.T, q queue) {
	t.Helper()
	if _, err := q.claim(t.Context()); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected no available jobs, got %v", err)
	}
}

func TestTransactionAndDeliveryModes(t *testing.T) {
	ctx := t.Context()
	url := databaseURL(t)
	must(t, db.Migrate(ctx, "", Schema))
	database := open(t, url)
	prod, dev := queue{database, mailQueue}, queue{database, previewQueue}
	tx, err := database.BeginTx(ctx, nil)
	must(t, err)
	defer tx.Rollback()
	if prod.EnqueueMail(ctx, tx, message("bad\nheader")) == nil {
		t.Fatal("queued an invalid message")
	}
	must(t, prod.EnqueueMail(ctx, tx, message("rollback")))
	must(t, tx.Rollback())
	empty(t, prod)
	enqueue(t, prod, "deployed")
	empty(t, dev)
	enqueue(t, dev, "preview")
	for q, subject := range map[queue]string{prod: "deployed", dev: "preview"} {
		d, err := q.claim(ctx)
		must(t, err)
		if d.message != message(subject) {
			t.Fatal("wrong delivery queue or message")
		}
		must(t, q.finish(ctx, d, true))
		empty(t, q)
	}
}

func TestExclusiveClaimAndRecovery(t *testing.T) {
	ctx := t.Context()
	url := databaseURL(t)
	must(t, db.Migrate(ctx, "", Schema))
	first := queue{open(t, url), mailQueue}
	second := queue{open(t, url), mailQueue}
	enqueue(t, first, "reply")
	// Use independent pools so even SQLite must arbitrate two writers.
	type result struct {
		d   delivery
		err error
	}
	results := make(chan result, 2)
	start := make(chan struct{})
	for _, q := range []queue{first, second} {
		go func() {
			<-start
			d, err := q.claim(ctx)
			results <- result{d, err}
		}()
	}
	close(start)
	winner, loser := <-results, <-results
	if winner.err != nil {
		winner, loser = loser, winner
	}
	must(t, winner.err)
	if !errors.Is(loser.err, sql.ErrNoRows) {
		t.Fatalf("second claim: %v", loser.err)
	}
	// Simulate time passing while the original process was offline.
	_, err := second.database.ExecContext(ctx, "UPDATE _tram_mail SET available_at = 0")
	must(t, err)
	d, err := second.claim(ctx)
	must(t, err)
	if d.attempt != 2 || d.id != winner.d.id || d.message != message("reply") {
		t.Fatal("lost expired work")
	}
	must(t, first.finish(ctx, winner.d, true))
	var before, due, after int64
	must(t, first.database.QueryRowContext(ctx, "SELECT "+first.now()).Scan(&before))
	must(t, second.finish(ctx, d, false))
	must(t, first.database.QueryRowContext(ctx, "SELECT available_at, "+first.now()+" FROM _tram_mail").Scan(&due, &after))
	if due < before+4 || due > after+4 {
		t.Fatal("second attempt did not schedule a four-second retry")
	}
}

type sendFunc func(context.Context, mail.Message) error

func (f sendFunc) Send(ctx context.Context, m mail.Message) error { return f(ctx, m) }

func TestWorkerRetriesAndReleasesDatabase(t *testing.T) {
	url := databaseURL(t)
	must(t, db.Migrate(t.Context(), "", Schema))
	q := queue{open(t, url), mailQueue}
	q.database.SetMaxOpenConns(1)
	enqueue(t, q, "reply")
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	calls := 0
	q.run(ctx, sendFunc(func(ctx context.Context, m mail.Message) error {
		must(t, q.database.PingContext(ctx))
		if m != message("reply") {
			t.Fatal("wrong message")
		}
		calls++
		if calls == 1 {
			return errors.New("temporary failure")
		}
		cancel()
		return nil
	}))
	var n int
	must(t, q.database.QueryRowContext(t.Context(), "SELECT count(*) FROM _tram_mail").Scan(&n))
	if calls != 2 || n != 0 {
		t.Fatalf("got %d attempts and %d jobs remaining", calls, n)
	}
}

// Exercise the original worker on databases without optional delivery keys.
func (q queue) EnqueueMail(ctx context.Context, tx *sql.Tx, m mail.Message) error {
	return (mailWorker{queue: q}).EnqueueMail(ctx, tx, m)
}
func (q queue) claim(ctx context.Context) (delivery, error) { return (mailWorker{queue: q}).claim(ctx) }
func (q queue) claimOn(ctx context.Context, tx *sql.Tx) (delivery, error) {
	return (mailWorker{queue: q}).claimOn(ctx, tx)
}
func (q queue) deliver(ctx context.Context, sender mail.Sender) error {
	return (mailWorker{queue: q}).deliver(ctx, sender)
}
func (q queue) run(ctx context.Context, sender mail.Sender) { (mailWorker{queue: q}).run(ctx, sender) }

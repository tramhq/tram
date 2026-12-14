package jobs

import (
	"context"
	"database/sql"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/mail"
)

func previewCopies(inbox *mail.Preview, subject string) int {
	w := httptest.NewRecorder()
	inbox.ServeHTTP(w, httptest.NewRequest("GET", "http://localhost/_tram/mail", nil))
	return strings.Count(w.Body.String(), "<h2>"+subject+"</h2>")
}

func TestPreviewCancellationBeforeAcknowledgement(t *testing.T) {
	ctx := t.Context()
	url := databaseURL(t)
	must(t, db.Migrate(ctx, "", Schema))
	q := queue{open(t, url), previewQueue}
	enqueue(t, q, "handoff")
	// Let the worker claim the row, then block the DELETE on PostgreSQL
	// or the final commit on SQLite until we retire the worker.
	reader, err := open(t, url).BeginTx(ctx, &sql.TxOptions{ReadOnly: !q.database.IsPostgres()})
	must(t, err)
	defer reader.Rollback()
	query := "SELECT id FROM _tram_mail"
	if q.database.IsPostgres() {
		query += " FOR KEY SHARE"
	}
	var id int64
	must(t, reader.QueryRowContext(ctx, query).Scan(&id))

	inbox := mail.NewPreview()
	worker, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- q.deliver(worker, inbox) }()
	for previewCopies(inbox, "handoff") == 0 {
		select {
		case err := <-done:
			t.Fatalf("worker exited before cancellation: %v", err)
		case <-time.After(time.Millisecond):
		}
	}
	cancel()
	if err := <-done; err == nil {
		t.Fatal("cancelled delivery reported success")
	}
	must(t, reader.Rollback())
	if integer(t, q.database, "SELECT attempts FROM _tram_mail") != 0 {
		t.Fatal("cancelled delivery left a lease")
	}
	must(t, q.deliver(ctx, mail.NewPreview()))
}

func TestPreviewCommitFailureReplays(t *testing.T) {
	ctx := t.Context()
	url := databaseURL(t)
	must(t, db.Migrate(ctx, "", Schema))
	database := open(t, url)
	q := queue{database, previewQueue}
	enqueue(t, q, "replay")
	// Let the DELETE succeed and reject the transaction at COMMIT.
	exec(t, database, "CREATE TABLE hold (id BIGINT REFERENCES _tram_mail(id) DEFERRABLE INITIALLY DEFERRED)")
	exec(t, database, "INSERT INTO hold SELECT id FROM _tram_mail")
	enqueue(t, q, "next")
	inbox := mail.NewPreview()
	before := integer(t, database, "SELECT "+q.now())
	if err := q.deliver(ctx, inbox); err == nil {
		t.Fatal("acknowledgement unexpectedly committed")
	}
	var failed delivery
	var due, after int64
	must(t, database.QueryRowContext(ctx, "SELECT id, attempts, available_at, "+q.now()+" FROM _tram_mail WHERE subject='replay'").Scan(&failed.id, &failed.attempt, &due, &after))
	if failed.attempt != 1 || due < before+2 || due > after+2 {
		t.Fatal("failed commit did not schedule a retry")
	}
	must(t, q.deliver(ctx, inbox))
	if previewCopies(inbox, "next") != 1 || previewCopies(inbox, "replay") != 1 {
		t.Fatal("failed acknowledgement blocked a later preview")
	}
	exec(t, database, "DELETE FROM hold")
	exec(t, database, "UPDATE _tram_mail SET available_at = 0")
	// A late failure for the same claim must not postpone the retry again.
	must(t, q.reschedule(ctx, database, failed, 0))
	if integer(t, database, "SELECT available_at FROM _tram_mail") != 0 {
		t.Fatal("stale failure delayed the next attempt")
	}
	must(t, q.deliver(ctx, inbox))
	if previewCopies(inbox, "replay") != 2 || integer(t, database, "SELECT count(*) FROM _tram_mail") != 0 {
		t.Fatal("expected one preview before the failed commit and one on replay")
	}
}

func TestPreviewMalformedMessageRetries(t *testing.T) {
	ctx := t.Context()
	url := databaseURL(t)
	must(t, db.Migrate(ctx, "", Schema))
	database := open(t, url)
	q := queue{database, previewQueue}
	enqueue(t, q, "bad")
	exec(t, database, "UPDATE _tram_mail SET subject = '', available_at = 0")
	enqueue(t, q, "good")
	inbox := mail.NewPreview()
	before := integer(t, database, "SELECT "+q.now())
	must(t, q.deliver(ctx, inbox))
	var attempts, due, after int64
	must(t, database.QueryRowContext(ctx, "SELECT attempts, available_at, "+q.now()+" FROM _tram_mail WHERE subject = ''").Scan(&attempts, &due, &after))
	if attempts != 1 || due < before+2 || due > after+2 {
		t.Fatal("invalid preview did not schedule its first retry")
	}
	must(t, q.deliver(ctx, inbox))
	if integer(t, database, "SELECT count(*) FROM _tram_mail WHERE subject='good'") != 0 {
		t.Fatal("bad preview blocked the next delivery")
	}
}

func TestConcurrentPreviewWorkers(t *testing.T) {
	ctx := t.Context()
	url := databaseURL(t)
	must(t, db.Migrate(ctx, "", Schema))
	q := queue{open(t, url), previewQueue}
	other := queue{open(t, url), previewQueue}
	inbox := mail.NewPreview()
	tx, err := q.database.BeginTx(ctx, nil)
	must(t, err)
	defer tx.Rollback()
	must(t, q.EnqueueMail(ctx, tx, message("uncommitted")))
	// An idle preview must still poll while another SQLite writer is active.
	if err := other.deliver(ctx, inbox); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("uncommitted preview poll: %v", err)
	}
	must(t, tx.Rollback())
	enqueue(t, q, "committed")
	enqueue(t, queue{q.database, mailQueue}, "deployed")
	start := make(chan struct{})
	results := make(chan error, 2)
	for _, worker := range []queue{q, other} {
		go func() {
			<-start
			results <- worker.deliver(ctx, inbox)
		}()
	}
	close(start)
	winner, loser := <-results, <-results
	if winner != nil {
		winner, loser = loser, winner
	}
	must(t, winner)
	if !errors.Is(loser, sql.ErrNoRows) || previewCopies(inbox, "committed") != 1 ||
		integer(t, q.database, "SELECT count(*) FROM _tram_mail") != 1 ||
		integer(t, q.database, "SELECT attempts FROM _tram_mail WHERE subject='deployed'") != 0 {
		t.Fatal("expected one worker to consume only the committed preview")
	}
}

func TestCustomPreviewSenderReleasesConnection(t *testing.T) {
	ctx := t.Context()
	url := databaseURL(t)
	must(t, db.Migrate(ctx, "", Schema))
	q := queue{open(t, url), previewQueue}
	q.database.SetMaxOpenConns(1)
	enqueue(t, q, "preview")
	must(t, q.deliver(ctx, sendFunc(func(ctx context.Context, m mail.Message) error {
		if q.database.Stats().InUse != 0 {
			t.Fatal("custom sender held a database connection")
		}
		return nil
	})))
}

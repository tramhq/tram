package jobs

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/mail"
)

type claimConnector struct {
	sqlite driver.Driver
	path   string
}

func (c claimConnector) Driver() driver.Driver { return c.sqlite }

func (c claimConnector) Connect(context.Context) (driver.Conn, error) {
	conn, err := c.sqlite.Open(c.path)
	if err != nil {
		return nil, err
	}
	return claimConn{conn}, nil
}

type claimConn struct{ driver.Conn }

func (c claimConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	rows, err := c.Conn.(driver.QueryerContext).QueryContext(ctx, query, args)
	if err != nil || !strings.HasPrefix(query, "UPDATE") {
		return rows, err
	}
	// SQLite has run the update. Withhold its RETURNING row until the
	// claim deadline, then let database/sql roll back the transaction.
	// Sleeping past the deadline can stall the test clock on the rollback lock.
	<-ctx.Done()
	if err := rows.Close(); err != nil {
		return nil, err
	}
	return nil, ctx.Err()
}

func TestSQLiteInterruptedMailClaim(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx := t.Context()
		path := filepath.Join(t.TempDir(), "mail.sqlite3")
		t.Setenv("DATABASE_URL", path)
		must(t, db.Migrate(ctx, "", Schema))
		retry := queue{open(t, path), mailQueue}
		enqueue(t, retry, "reply")

		pool := sql.OpenDB(claimConnector{retry.database.Driver(), path})
		defer pool.Close()
		q := queue{&db.Database{DB: pool}, mailQueue}

		calls := 0
		sender := sendFunc(func(_ context.Context, m mail.Message) error {
			if m != message("reply") {
				t.Fatal("wrong message")
			}
			calls++
			return nil
		})
		if err := q.deliver(ctx, sender); !errors.Is(err, context.DeadlineExceeded) || calls != 0 {
			t.Fatalf("interrupted claim returned %v, sent %d messages", err, calls)
		}
		synctest.Wait()
		if got := integer(t, retry.database, "SELECT attempts FROM _tram_mail"); got != 0 {
			t.Errorf("attempts before sending = %d, want 0", got)
		}
		if err := retry.deliver(ctx, sender); err != nil {
			t.Fatalf("immediate retry after interrupted claim: %v", err)
		}
		if calls != 1 {
			t.Fatalf("sent %d messages on immediate retry, want 1", calls)
		}
	})
}

func TestClaimCommitFailure(t *testing.T) {
	ctx := t.Context()
	url := databaseURL(t)
	must(t, db.Migrate(ctx, "", Schema))
	q := queue{open(t, url), mailQueue}
	enqueue(t, q, "reply")
	// Allow the claim to return its row but reject the attempt increment at commit.
	exec(t, q.database, "CREATE UNIQUE INDEX held_attempt ON _tram_mail (attempts)")
	exec(t, q.database, "CREATE TABLE hold (attempt BIGINT REFERENCES _tram_mail(attempts) DEFERRABLE INITIALLY DEFERRED)")
	exec(t, q.database, "INSERT INTO hold VALUES (0)")
	err := q.deliver(ctx, sendFunc(func(context.Context, mail.Message) error {
		t.Fatal("sent mail without a committed claim")
		return nil
	}))
	if err == nil {
		t.Fatal("claim unexpectedly committed")
	}
	exec(t, q.database, "DELETE FROM hold")
	d, err := (queue{open(t, url), mailQueue}).claim(ctx)
	must(t, err)
	if d.attempt != 1 || d.message != message("reply") {
		t.Fatal("failed commit changed the pending delivery")
	}
}

func TestMailClaimsAfterSimultaneousPolls(t *testing.T) {
	ctx := t.Context()
	url := databaseURL(t)
	must(t, db.Migrate(ctx, "", Schema))
	a, b := queue{open(t, url), mailQueue}, queue{open(t, url), mailQueue}
	enqueue(t, a, "first")
	enqueue(t, a, "second")

	// Both workers poll before either acquires a write lock.
	must(t, a.ready(ctx, a.database))
	must(t, b.ready(ctx, b.database))
	claim := func(q queue) delivery {
		t.Helper()
		tx, err := q.database.BeginTx(ctx, nil)
		must(t, err)
		defer tx.Rollback()
		d, err := q.claimOn(ctx, tx)
		must(t, err)
		must(t, tx.Commit())
		return d
	}
	first := claim(a)
	second := claim(b)
	if first.message != message("first") || second.message != message("second") {
		t.Fatal("expected both due messages in queue order")
	}
}

func TestMailClaimSkipsLockedMessage(t *testing.T) {
	ctx := t.Context()
	url := databaseURL(t)
	a := queue{open(t, url), mailQueue}
	if !a.database.IsPostgres() {
		t.Skip("PostgreSQL row locks")
	}
	must(t, db.Migrate(ctx, "", Schema))
	b := queue{open(t, url), mailQueue}
	for _, subject := range []string{"first", "second", "third"} {
		enqueue(t, a, subject)
	}
	exec(t, a.database, "UPDATE _tram_mail SET available_at = 0")

	// Keep the first claim provisional until the other worker runs out of work.
	tx, err := a.database.BeginTx(ctx, nil)
	must(t, err)
	defer tx.Rollback()
	first, err := a.claimOn(ctx, tx)
	must(t, err)
	if first.message != message("first") || first.attempt != 1 {
		t.Fatal("expected the first message in ID order")
	}
	for _, subject := range []string{"second", "third"} {
		d, err := b.claim(ctx)
		must(t, err)
		if d.message != message(subject) || d.attempt != 1 {
			t.Fatalf("expected the first unlocked message %q, got %q on attempt %d", subject, d.message.Subject, d.attempt)
		}
		must(t, b.finish(ctx, d, true))
	}
	empty(t, b)

	must(t, tx.Rollback())
	recovered, err := b.claim(ctx)
	must(t, err)
	if recovered != first {
		t.Fatal("rolling back the first claim changed the pending delivery")
	}
}

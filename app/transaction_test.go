package app_test

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/apptest"
	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/mail"
)

type failingQueue struct{ err error }

func (q failingQueue) EnqueueMail(ctx context.Context, tx *sql.Tx, m mail.Message) error {
	if _, err := tx.ExecContext(ctx, "INSERT INTO changes VALUES (2)"); err != nil {
		return err
	}
	return q.err
}

func TestQueueErrorRollsBackAllWrites(t *testing.T) {
	t.Parallel()
	database := apptest.NewDatabase(t)
	if _, err := database.ExecContext(t.Context(), "CREATE TABLE changes (n INTEGER)"); err != nil {
		t.Fatal(err)
	}
	m := mail.Message{From: "sender@example.test", To: "reader@example.test", Subject: "Hello"}
	failure := errors.New("queue unavailable")
	r := app.NewRouter(database)
	var got error
	r.Handle("POST /", func(c *app.Context) error {
		got = c.Transaction(func(tx *app.Tx) error {
			if _, err := tx.DB().ExecContext(tx, "INSERT INTO changes VALUES (1)"); err != nil {
				return err
			}
			return m.DeliverLater(tx)
		})
		return got
	})
	request := func(handler http.Handler) {
		t.Helper()
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", nil))
		if w.Code != http.StatusInternalServerError || strings.TrimSpace(w.Body.String()) != "Internal Server Error" {
			t.Fatalf("unexpected response %d %q", w.Code, w.Body.String())
		}
	}
	request(r)
	if got == nil || !strings.Contains(got.Error(), "app.WithMailQueue") {
		t.Fatalf("want a missing queue diagnostic, got %v", got)
	}
	request(app.WithMailQueue(r, failingQueue{failure}))
	if !errors.Is(got, failure) {
		t.Fatalf("want queue error, got %v", got)
	}
	var count int
	if err := database.QueryRowContext(t.Context(), "SELECT COUNT(*) FROM changes").Scan(&count); err != nil || count != 0 {
		t.Fatalf("want no writes, got %d, %v", count, err)
	}
}

func TestCanceledTransaction(t *testing.T) {
	t.Parallel()
	r := app.NewRouter(apptest.NewDatabase(t))
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	r.Handle("POST /", func(c *app.Context) error {
		err := c.Transaction(func(tx *app.Tx) error {
			cancel()
			return nil
		})
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("want context.Canceled, got %v", err)
		}
		return nil
	})
	r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(ctx, http.MethodPost, "/", nil))
}

func TestRequestCannotEscapeTransaction(t *testing.T) {
	t.Parallel()
	database := apptest.NewDatabase(t)
	database.SetMaxOpenConns(1)
	if _, err := database.ExecContext(t.Context(), "CREATE TABLE changes (n INTEGER)"); err != nil {
		t.Fatal(err)
	}
	message := mail.Message{From: "blog@example.test", To: "editor@example.test", Subject: "Hello"}
	r := app.NewRouter(database)
	r.Handle("POST /", func(c *app.Context) error {
		rejectBeginTx(t, c.Context, database, "Context.Transaction")
		err := c.Transaction(func(tx *app.Tx) error {
			rejectBeginTx(t, c, database, "Context.Transaction")
			child, cancel := context.WithCancel(tx.Context)
			defer cancel()
			rejectBeginTx(t, child, database, "transaction already active, use tx")
			if err := c.Transaction(func(*app.Tx) error {
				t.Fatal("nested transaction ran")
				return nil
			}); err == nil || !strings.Contains(err.Error(), "use tx") {
				t.Fatalf("expected nested transaction guidance, got %v", err)
			}
			// Even an accidental outer-context query must roll back with tx.
			if _, err := c.DB().ExecContext(c, "INSERT INTO changes VALUES (1)"); err != nil {
				t.Fatal(err)
			}
			return message.DeliverLater(c)
		})
		if err == nil || !strings.Contains(err.Error(), "use tx") {
			t.Fatalf("expected enqueue guidance, got %v", err)
		}
		if c.DB() != database.DB {
			t.Fatal("request retained a finished transaction")
		}
		return c.Transaction(func(tx *app.Tx) error {
			var count int
			if err := tx.DB().QueryRowContext(tx, "SELECT COUNT(*) FROM changes").Scan(&count); err != nil || count != 0 {
				t.Fatalf("want no writes, got %d, %v", count, err)
			}
			return nil
		})
	})
	// Bound a regression that waits for SQLite's only connection.
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	w := httptest.NewRecorder()
	app.WithMailQueue(r, failingQueue{}).ServeHTTP(w, httptest.NewRequestWithContext(ctx, http.MethodPost, "/", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("request failed with %d", w.Code)
	}
}

func TestMailOnlyQueueRejectsJobs(t *testing.T) {
	t.Parallel()
	r := app.NewRouter(apptest.NewDatabase(t))
	r.Handle("POST /", func(c *app.Context) error {
		if err := c.EnqueueJob("digest"); err == nil || !strings.Contains(err.Error(), "jobs.Serve") {
			t.Fatalf("expected a missing job queue diagnostic, got %v", err)
		}
		return nil
	})
	w := httptest.NewRecorder()
	app.WithMailQueue(r, failingQueue{}).ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("request failed with %d", w.Code)
	}
}

func rejectBeginTx(t *testing.T, parent context.Context, database *db.Database, hint string) {
	t.Helper()
	// Bound any regression that tries to acquire the only connection.
	ctx, cancel := context.WithTimeout(parent, time.Second)
	defer cancel()
	waits := database.Stats().WaitCount
	owner, err := app.BeginTx(ctx, database, nil)
	if owner != nil {
		owner.Rollback()
		t.Fatal("opened an independent transaction")
	}
	if err == nil || !strings.Contains(err.Error(), hint) || database.Stats().WaitCount != waits {
		t.Fatalf("want %q before waiting for a connection, got %v", hint, err)
	}
}

func TestTransactionOwner(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	database := apptest.NewDatabase(t)
	database.SetMaxOpenConns(1)
	owner, err := app.BeginTx(ctx, database, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Rollback()
	tx := owner.Tx()
	rejectBeginTx(t, tx, database, "transaction already active, use tx")
	if pg, err := tx.IsPostgres(); err != nil || pg != database.IsPostgres() {
		t.Fatalf("postgres=%v, err=%v", pg, err)
	}
	if err := owner.Commit(); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.DB().ExecContext(ctx, "SELECT 1"); !errors.Is(err, sql.ErrTxDone) {
		t.Fatalf("query after commit: %v", err)
	}
	if err := owner.Rollback(); !errors.Is(err, sql.ErrTxDone) {
		t.Fatalf("rollback after commit: %v", err)
	}
	raw, err := database.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Rollback()
	adapted := app.NewTx(ctx, raw, nil)
	rejectBeginTx(t, adapted.Context, database, "transaction already active, use tx")
	if _, err := adapted.IsPostgres(); err == nil || !strings.Contains(err.Error(), "app.BeginTx") {
		t.Fatalf("raw transaction: %v", err)
	}
	if _, err := adapted.DB().ExecContext(ctx, "SELECT 1"); err != nil {
		t.Fatal(err)
	}
}

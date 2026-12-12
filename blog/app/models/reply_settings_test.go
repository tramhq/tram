package models_test

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"example.com/blog/app/models"
	_ "example.com/blog/db/migrate"
	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/apptest"
	"github.com/tramhq/tram/db"
)

// Pause a reply after reading the setting. Before any insert, even a
// separate process must already have to wait to close the discussion.
func TestReplyHoldsPostUntilCommit(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	database := twoConnectionDatabase(t)
	begin := func() (*app.Tx, *sql.Tx) {
		t.Helper()
		tx, err := database.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { tx.Rollback() })
		return app.NewTx(ctx, tx, nil), tx
	}
	seed, setup := begin()
	post, err := models.Posts().Create(seed, models.PostParams{Title: "Walk", Body: "Park", AuthorID: "owner"})
	if err != nil {
		t.Fatal(err)
	}
	if err := setup.Commit(); err != nil {
		t.Fatal(err)
	}
	guest, reply := begin()
	if _, err := models.Posts().FindForReply(guest, post.ID); err != nil {
		t.Fatal(err)
	}

	owner, closeAttempt := begin()
	timeout := "PRAGMA busy_timeout = 0"
	if database.IsPostgres() {
		timeout = "SET LOCAL lock_timeout = '10ms'"
	}
	if _, err := closeAttempt.ExecContext(ctx, timeout); err != nil {
		t.Fatal(err)
	}
	err = post.SetRepliesClosed(owner, true)
	if database.IsPostgres() {
		var e interface{ SQLState() string }
		if !errors.As(err, &e) || e.SQLState() != "55P03" {
			t.Fatalf("want lock_not_available, got %v", err)
		}
	} else {
		var e interface{ Code() int }
		if !errors.As(err, &e) || e.Code() != 5 {
			t.Fatalf("want SQLITE_BUSY, got %v", err)
		}
	}
	if err := closeAttempt.Rollback(); err != nil {
		t.Fatal(err)
	}
	if err := reply.Commit(); err != nil {
		t.Fatal(err)
	}
	retry, _ := begin()
	if err := post.SetRepliesClosed(retry, true); err != nil {
		t.Fatalf("close after commit: %v", err)
	}
}

func twoConnectionDatabase(t *testing.T) *db.Database {
	t.Helper()
	if os.Getenv("TRAM_TEST_POSTGRES_URL") != "" {
		return apptest.NewDatabase(t)
	}
	// The usual in-memory SQLite database has just one connection.
	d, err := db.Open(t.Context(), filepath.Join(t.TempDir(), "posts.sqlite3"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	if err := db.Apply(t.Context(), d); err != nil {
		t.Fatal(err)
	}
	d.SetMaxOpenConns(2)
	return d
}

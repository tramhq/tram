package models_test

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"example.com/blog/app/models"
	_ "example.com/blog/db/migrate"
	"example.com/blog/internal/testdb"
	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/apptest"
	"github.com/tramhq/tram/db"
)

func TestReplySettingsOnlyForCurrentOwner(t *testing.T) {
	t.Parallel()
	s := testdb.New(t)
	post, err := models.Posts().Create(s, models.PostParams{Title: "Walk", Body: "Park", AuthorID: "first"})
	if err != nil {
		t.Fatal(err)
	}
	denied := func(accountID string) {
		t.Helper()
		got, err := models.Posts().ReplySettings(s, post.ID, accountID)
		if !errors.Is(err, app.Forbidden) || got != (models.ReplySettings{}) {
			t.Fatalf("expected no settings for %q, got %+v, %v", accountID, got, err)
		}
	}
	if _, err := s.DB().ExecContext(s, "UPDATE posts SET author_id = 'next', title = 'Run' WHERE id = $1", post.ID); err != nil {
		t.Fatal(err)
	}
	denied(post.AuthorID)
	if got, err := models.Posts().ReplySettings(s, post.ID, "next"); err != nil || got.Title != "Run" {
		t.Fatalf("new owner's settings = %+v, %v", got, err)
	}
	if _, err := s.DB().ExecContext(s, "UPDATE posts SET author_id = '' WHERE id = $1", post.ID); err != nil {
		t.Fatal(err)
	}
	denied("")
}

// Pause a reply after reading the setting. Before any insert, even a
// separate process must already have to wait to close the discussion.
func TestReplyHoldsPostUntilCommit(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "posts.sqlite3")
	database := testPostDatabase(t, path)
	contender := database
	if !database.IsPostgres() {
		// Start the competing transaction in deferred mode, like an older
		// process, so we test the model operation itself before commit.
		pool, err := sql.Open("sqlite", path)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { pool.Close() })
		contender = &db.Database{DB: pool}
	}
	setup := beginReplyTransaction(t, database)
	post, err := models.Posts().Create(setup.Tx(), models.PostParams{Title: "Walk", Body: "Park", AuthorID: "owner"})
	if err != nil {
		t.Fatal(err)
	}
	other, err := models.Posts().Create(setup.Tx(), models.PostParams{Title: "Run", Body: "Track"})
	if err != nil {
		t.Fatal(err)
	}
	if err := setup.Commit(); err != nil {
		t.Fatal(err)
	}
	reply := beginReplyTransaction(t, database)
	if _, err := models.Posts().FindForReply(reply.Tx(), post.ID); err != nil {
		t.Fatal(err)
	}

	contend := func(f func(*app.Tx) error, wantBlocked bool) {
		t.Helper()
		attempt := beginReplyTransaction(t, contender)
		timeout := "PRAGMA busy_timeout = 0"
		if database.IsPostgres() {
			timeout = "SET LOCAL lock_timeout = '10ms'"
		}
		if _, err := attempt.Tx().DB().ExecContext(ctx, timeout); err != nil {
			t.Fatal(err)
		}
		// Check the operation itself. On SQLite even a plain read could block
		// a later COMMIT after allowing the owner's UPDATE to succeed.
		err := f(attempt.Tx())
		if !wantBlocked {
			if err != nil {
				t.Fatalf("unrelated post: %v", err)
			}
		} else if database.IsPostgres() {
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
		if err := attempt.Rollback(); err != nil {
			t.Fatal(err)
		}
	}
	contend(func(tx *app.Tx) error { return post.SetRepliesClosed(tx, true) }, true)
	for _, id := range []int64{post.ID, other.ID} {
		contend(func(tx *app.Tx) error {
			_, err := models.Posts().FindForReply(tx, id)
			return err
		}, id == post.ID || !database.IsPostgres())
	}
	if err := reply.Commit(); err != nil {
		t.Fatal(err)
	}
	retry := beginReplyTransaction(t, database)
	if err := post.SetRepliesClosed(retry.Tx(), true); err != nil {
		t.Fatalf("close after commit: %v", err)
	}
	// When the author goes first, a guest must wait and then see closure.
	contend(func(tx *app.Tx) error {
		_, err := models.Posts().FindForReply(tx, post.ID)
		return err
	}, true)
	if err := retry.Commit(); err != nil {
		t.Fatal(err)
	}
	late := beginReplyTransaction(t, database)
	if current, err := models.Posts().FindForReply(late.Tx(), post.ID); err != nil || !current.RepliesClosed {
		t.Fatalf("expected closed post after commit: %v, %v", current, err)
	}
}

func beginReplyTransaction(t *testing.T, database *db.Database) *app.Transaction {
	t.Helper()
	transaction, err := app.BeginTx(t.Context(), database, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { transaction.Rollback() })
	return transaction
}

func TestSetRepliesClosedRechecksPost(t *testing.T) {
	t.Parallel()
	database := apptest.NewDatabase(t)
	setup := beginReplyTransaction(t, database)
	post, err := models.Posts().Create(setup.Tx(), models.PostParams{Title: "Walk", Body: "Park", AuthorID: "owner"})
	if err != nil {
		t.Fatal(err)
	}
	unowned, err := models.Posts().Create(setup.Tx(), models.PostParams{Title: "Archive", Body: "Guest post"})
	if err != nil {
		t.Fatal(err)
	}
	if err := setup.Commit(); err != nil {
		t.Fatal(err)
	}
	set := func(p models.Post, closed bool) error {
		transaction := beginReplyTransaction(t, database)
		defer transaction.Rollback()
		if err := p.SetRepliesClosed(transaction.Tx(), closed); err != nil {
			return err
		}
		return transaction.Commit()
	}
	// Both tabs loaded the open post. The second explicit choice must still win.
	for _, closed := range []bool{true, false} {
		if err := set(post, closed); err != nil {
			t.Fatal(err)
		}
		var got bool
		if err := database.QueryRowContext(t.Context(), "SELECT replies_closed FROM posts WHERE id = $1", post.ID).Scan(&got); err != nil || got != closed {
			t.Fatalf("want closed=%v, got %v, %v", closed, got, err)
		}
	}
	if err := set(unowned, false); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("missing owner: %v", err)
	}
	other := post
	other.AuthorID = "other"
	if err := set(other, false); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("different owner: %v", err)
	}
	// A trigger that suppresses a required change must not look like a retry.
	block := `CREATE TRIGGER deny BEFORE UPDATE ON posts BEGIN SELECT RAISE(IGNORE); END`
	if database.IsPostgres() {
		if _, err := database.ExecContext(t.Context(), `CREATE FUNCTION deny_update() RETURNS trigger AS $$
			BEGIN RETURN NULL; END; $$ LANGUAGE plpgsql`); err != nil {
			t.Fatal(err)
		}
		block = "CREATE TRIGGER deny BEFORE UPDATE ON posts FOR EACH ROW EXECUTE FUNCTION deny_update()"
	}
	if _, err := database.ExecContext(t.Context(), block); err != nil {
		t.Fatal(err)
	}
	if err := set(post, true); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("suppressed change: %v", err)
	}
	if _, err := database.ExecContext(t.Context(), "DELETE FROM posts WHERE id = $1", post.ID); err != nil {
		t.Fatal(err)
	}
	if err := set(post, false); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("deleted post: %v", err)
	}
}

func twoConnectionDatabase(t *testing.T) *db.Database {
	t.Helper()
	return testPostDatabase(t, filepath.Join(t.TempDir(), "posts.sqlite3"))
}

func testPostDatabase(t *testing.T, path string) *db.Database {
	t.Helper()
	if os.Getenv("TRAM_TEST_POSTGRES_URL") != "" {
		return apptest.NewDatabase(t)
	}
	// The usual in-memory SQLite database has just one connection.
	d, err := db.Open(t.Context(), path)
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

func TestReplyRejectsMisidentifiedPostgres(t *testing.T) {
	if os.Getenv("TRAM_TEST_POSTGRES_URL") == "" {
		t.Skip("requires PostgreSQL")
	}
	t.Parallel()
	database := apptest.NewDatabase(t)
	// Wrapping the SQL pool directly loses the engine recorded by db.Open.
	transaction, err := app.BeginTx(t.Context(), &db.Database{DB: database.DB}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer transaction.Rollback()
	_, err = models.Posts().FindForReply(transaction.Tx(), 1)
	var e interface{ SQLState() string }
	if !errors.As(err, &e) || e.SQLState() != "42804" {
		t.Fatalf("want datatype mismatch before reading post, got %v", err)
	}
}

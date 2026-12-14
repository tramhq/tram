package pressure

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"example.com/blog/app/models"
	"example.com/blog/internal/testdb"
	"github.com/tramhq/tram/apptest"
)

// Run with go -C blog test -count=1 -v ./testdata/pressure -run '^TestSavedNotice$'
// On PostgreSQL this passes when both proposed reload signals miss a change.
func TestSavedNotice(t *testing.T) {
	d := apptest.NewDatabase(t)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	reader := importReader{ctx, d}
	story, err := models.Posts().Create(reader, models.PostParams{
		Title: "Morning", Body: "Journal", AuthorID: "author",
	})
	checkDB(t, "create author's story", err)
	other := importPost(t, reader, "Evening")
	_, err = d.ExecContext(ctx, "CREATE TABLE saved_revision (reader_id TEXT PRIMARY KEY, revision BIGINT NOT NULL)")
	checkDB(t, "create test counters", err)

	begin := func() *sql.Tx {
		t.Helper()
		tx, err := d.BeginTx(ctx, nil)
		checkDB(t, "begin write", err)
		t.Cleanup(func() { tx.Rollback() })
		return tx
	}
	// Each reader saves just once. Start their counter in the same transaction.
	save := func(post models.Post, id string) (*sql.Tx, int64) {
		t.Helper()
		tx := begin()
		writer := &testdb.Read{Context: ctx, Executor: tx}
		checkDB(t, "save story", post.SetSaved(writer, id, true))
		_, err := tx.ExecContext(ctx, "INSERT INTO saved_revision VALUES ($1, 1)", id)
		checkDB(t, "start reader counter", err)
		bookmark, err := post.Bookmarks().Last(writer)
		checkDB(t, "read new bookmark", err)
		return tx, bookmark.ID
	}
	poll := func(after, want int64) {
		t.Helper()
		var next int64
		err := d.QueryRowContext(ctx, "SELECT COALESCE(MIN(id), 0) FROM bookmarks WHERE id > $1", after).Scan(&next)
		checkDB(t, "poll saves", err)
		if next != want {
			t.Fatalf("after %d got bookmark %d, want %d", after, next, want)
		}
		t.Logf("after bookmark %d next=%d (0 means none)", after, next)
	}
	read := func(id, filter string, revision int, want models.Post) {
		t.Helper()
		var got int
		err := d.QueryRowContext(ctx, "SELECT COALESCE(MAX(revision), 0) FROM saved_revision WHERE reader_id = $1", id).Scan(&got)
		checkDB(t, "read counter", err)
		page, err := models.Posts().SavedPage(reader, id, models.PostFilter{TitleContains: filter})
		checkDB(t, "read saved page", err)
		t.Logf("reader=%s revision=%d filter=%q matches=%d", id, got, filter, len(page.Posts))
		if got != revision {
			t.Fatalf("want revision %d", revision)
		}
		if want.ID == 0 {
			if len(page.Posts) != 0 {
				t.Fatal("want an empty page")
			}
		} else if len(page.Posts) != 1 || page.Posts[0].ID != want.ID || page.Posts[0].Title != want.Title {
			t.Fatalf("want just story %d %q", want.ID, want.Title)
		}
	}

	// Save-only feed. Advance one global cursor after each visible bookmark.
	a, low := save(story, "first")
	if !d.IsPostgres() {
		t.Log("Sequential control on SQLite. This trial overlaps writes on PostgreSQL.")
		checkDB(t, "commit first", a.Commit())
		poll(0, low)
	}
	b, high := save(other, "second")
	t.Logf("issued bookmarks first=%d second=%d", low, high)
	if low <= 0 || low >= high {
		t.Fatalf("expected increasing bookmark IDs, got %d then %d", low, high)
	}
	checkDB(t, "commit second", b.Commit())
	if d.IsPostgres() {
		poll(0, high)
		read("first", "", 0, models.Post{})
		checkDB(t, "commit first", a.Commit())
	} else {
		poll(low, high)
	}
	poll(high, 0)
	read("first", "", 1, story)
	read("second", "", 1, other)

	// Count corrections for every reader the author can see. On PostgreSQL
	// a new reader can still save the old story after that count.
	const filter = "edition"
	read("first", filter, 1, models.Post{})
	join := func() {
		tx, _ := save(story, "third")
		checkDB(t, "commit third", tx.Commit())
		read("third", "", 1, story)
		read("third", filter, 1, models.Post{})
	}
	if !d.IsPostgres() {
		join()
	}
	edit := begin()
	author := &testdb.Read{Context: ctx, Executor: edit}
	const title = "Morning edition"
	ok, err := story.CorrectTitle(author, title, story.TitleRevision)
	checkDB(t, "correct title", err)
	if !ok {
		t.Fatal("title correction rejected")
	}
	_, err = edit.ExecContext(ctx, `UPDATE saved_revision SET revision = revision + 1
		WHERE reader_id IN (SELECT reader_id FROM bookmarks WHERE post_id = $1)`, story.ID)
	checkDB(t, "count corrections", err)
	if d.IsPostgres() {
		join()
	}
	checkDB(t, "commit correction", edit.Commit())
	story.Title = title
	read("first", filter, 2, story)
	read("second", "", 1, other)
	if d.IsPostgres() {
		read("third", filter, 1, story)
	} else {
		read("third", filter, 2, story)
	}
}

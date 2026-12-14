package pressure

import (
	"errors"
	"testing"

	"example.com/blog/app/models"
	"example.com/blog/internal/testdb"
	"github.com/tramhq/tram/db"
)

func TestRestoredAccount(t *testing.T) {
	if !*enabled {
		t.Skip("run go run ./internal/check restoreaccount from the repository root")
	}
	// Save in reverse publication order so sorting by post ID would fail.
	quiet := models.Post{ID: 2, Title: "Quiet"}
	busy := models.Post{ID: 1, Title: "Busy"}
	draft := models.DraftParams{AuthorID: "reader", Title: "Notes", Body: "Before the backup"}
	other := models.DraftParams{AuthorID: "other", Title: "Itinerary", Body: "Leave Tuesday"}
	dsn := restoredBlog(t, func(d *db.Database, _ string) {
		ctx := &testdb.Read{Context: t.Context(), Executor: d}
		// This additional constraint permits each reader's first save.
		_, err := d.ExecContext(ctx, "CREATE UNIQUE INDEX one_story_per_reader ON bookmarks(reader_id)")
		checkDB(t, "add conflicting index", err)
		checkDB(t, "save Quiet", quiet.SetSaved(ctx, "reader", true))
		checkDB(t, "save Busy for another reader", busy.SetSaved(ctx, "other", true))
		// Both authors reach revision 2 so an edit must match the author too.
		for _, p := range []*models.DraftParams{&draft, &other} {
			for _, body := range []string{"First idea", p.Body} {
				p.Body = body
				saved, err := models.Drafts().Save(ctx, *p)
				checkDB(t, "save draft", err)
				if !saved {
					t.Fatal("draft refused before backup")
				}
				p.Revision++
			}
		}
	})
	versions := recordedMigrations(t, "2026121202_create_drafts", "2026121204_create_bookmarks")
	d, err := db.Open(t.Context(), dsn)
	checkDB(t, "open copy", err)
	defer d.Close()
	ctx := &testdb.Read{Context: t.Context(), Executor: d}
	list := func(reader string, want ...models.Post) {
		t.Helper()
		page, err := models.Posts().SavedPage(ctx, reader, models.PostFilter{})
		checkDB(t, "open saved stories", err)
		if len(page.Posts) != len(want) || page.NextBefore != 0 {
			t.Fatalf("saved list for %s has length %d, want %d and no next page", reader, len(page.Posts), len(want))
		}
		for i, post := range want {
			if page.Posts[i].ID != post.ID || page.Posts[i].Title != post.Title {
				t.Fatalf("%s expected %s at position %d", reader, post.Title, i+1)
			}
		}
	}
	workspace := func(id int64, want models.DraftParams) {
		t.Helper()
		got, err := models.Drafts().ForAuthor(ctx, want.AuthorID)
		checkDB(t, "resume draft", err)
		if got.ID != id || got.AuthorID != want.AuthorID || got.Title != want.Title || got.Body != want.Body || got.Revision != want.Revision {
			t.Fatalf("expected %s's draft at revision %d with its exact title and body", want.AuthorID, want.Revision)
		}
	}
	var position int64
	verify := func(savedBusy bool) {
		t.Helper()
		list("other", busy)
		original, err := quiet.Bookmarks().All(ctx)
		checkDB(t, "read Quiet bookmarks", err)
		if len(original) != 1 || original[0].ID != 1 || original[0].ReaderID != "reader" {
			t.Fatal("original Quiet bookmark changed")
		}
		bookmarks, err := busy.Bookmarks().All(ctx)
		checkDB(t, "read Busy bookmarks", err)
		if len(bookmarks) == 0 || bookmarks[0].ID != 2 || bookmarks[0].ReaderID != "other" {
			t.Fatal("other reader's Busy bookmark changed")
		}
		if savedBusy {
			list("reader", busy, quiet)
			if len(bookmarks) != 2 || bookmarks[1].ReaderID != "reader" {
				t.Fatal("expected one Busy bookmark for each reader")
			}
			if position != 0 && bookmarks[1].ID != position {
				t.Fatal("saving Busy twice changed its position")
			}
			position = bookmarks[1].ID
		} else {
			list("reader", quiet)
			if len(bookmarks) != 1 {
				t.Fatal("only the other reader should have saved Busy")
			}
		}
		workspace(1, draft)
		workspace(2, other)
	}
	verify(false)
	if err := busy.SetSaved(ctx, "reader", true); !uniqueViolation(err) {
		t.Fatalf("expected a unique constraint violation saving a second story, got %T", err)
	}
	verify(false)
	t.Logf("all %d app migrations recorded, extra index blocked a second story and left both lists and drafts intact", versions)

	_, err = d.ExecContext(ctx, "DROP INDEX one_story_per_reader")
	checkDB(t, "remove conflicting index", err)
	var saves int
	for range 2 {
		checkDB(t, "save Busy", busy.SetSaved(ctx, "reader", true))
		verify(true)
		saves++
	}
	t.Logf("after repair saved Busy %d times, reader sees Busy then Quiet, other reader sees only Busy", saves)

	stale := draft
	draft.Body += " and after restoration"
	saved, err := models.Drafts().Save(ctx, draft)
	checkDB(t, "amend draft", err)
	if !saved {
		t.Fatal("author could not amend restored draft")
	}
	draft.Revision++
	verify(true)
	saved, err = models.Drafts().Save(ctx, stale)
	checkDB(t, "submit stale draft", err)
	if saved {
		t.Fatal("stale draft overwrote the edit")
	}
	verify(true)
	t.Logf("draft revision %d advanced to %d and rejected the earlier edit", stale.Revision, draft.Revision)
}

func uniqueViolation(err error) bool {
	var postgres interface{ SQLState() string }
	if errors.As(err, &postgres) {
		return postgres.SQLState() == "23505"
	}
	var sqlite interface{ Code() int }
	return errors.As(err, &sqlite) && sqlite.Code() == 2067
}

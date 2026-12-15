package controllers_test

import (
	"database/sql"
	"errors"
	"slices"
	"strconv"
	"testing"

	"example.com/journal/app/models"
	"example.com/journal/apptest"
	"example.com/journal/routes"
	tramtest "github.com/tramhq/tram/apptest"
	"github.com/tramhq/tram/db"
)

func TestSharedSource(t *testing.T) {
	s := apptest.NewWithSQLCounts(t)
	first := s.Fixtures().Post("first")
	second, err := models.Posts().Create(s, models.PostParams{Title: "Meeting"})
	if err != nil {
		t.Fatal(err)
	}
	source := func(title string, approved bool) models.Source {
		t.Helper()
		item, err := models.Sources().Create(s, models.SourceParams{Title: title, Url: "https://example.org/archive", Approved: approved})
		if err != nil {
			t.Fatal(err)
		}
		return item
	}
	draft := source("Draft", false)
	other := source("Other", true)
	archive := source("Archive", true)
	for _, caption := range []string{" ", "bad\x00text", "bad\xff"} {
		var invalid db.Invalid
		if _, err := first.Cite(s, archive.ID, caption); !errors.As(err, &invalid) {
			t.Fatalf("expected invalid caption, got %v", err)
		}
	}
	if _, err := first.Cite(s, 999, "Missing"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("expected a missing source", err)
	}
	if _, err := (models.Post{ID: 999}).Cite(s, archive.ID, "Missing"); err == nil {
		t.Fatal("accepted a missing post")
	}
	// The approval check can mask a missing foreign key. Test both directly.
	for _, pair := range [][2]int64{{first.ID, 999}, {999, archive.ID}} {
		if _, err := s.DB().ExecContext(s, "INSERT INTO citations (post_id, source_id, caption) VALUES ($1, $2, 'Orphan')", pair[0], pair[1]); err == nil {
			t.Fatal("missing foreign key", pair)
		}
	}
	path := routes.PostCitationsPath(first.ID)
	id := func(i int64) string { return strconv.FormatInt(i, 10) }
	const caption = "<Street & station>"
	form := apptest.Form{
		"choice": id(draft.ID), "caption": caption,
		"post_id": id(second.ID), "source_id": id(other.ID), "url": "Override",
	}
	s.Post(path, form).AssertStatus(422)
	form["choice"] = id(archive.ID)
	response := s.Post(path, form).AssertStatus(201)
	response.AssertHeader("Content-Type", "text/plain; charset=utf-8")
	response.AssertBody(caption)
	if original, err := models.Sources().Find(s, archive.ID); err != nil || original.Url != archive.Url || original.Title != archive.Title {
		t.Fatal("changed the catalogue", original, err)
	}
	if _, err := first.Cite(s, archive.ID, "Again"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("expected duplicate", err)
	}
	cite := func() models.Citation {
		return tramtest.Fixture(s.Session, "meeting", func() (models.Citation, error) {
			return second.Cite(s, archive.ID, "Attendance")
		})
	}
	saved := cite()
	if saved.ID == 0 || saved.ID != cite().ID ||
		saved.PostID != second.ID || saved.SourceID != archive.ID || saved.Caption != "Attendance" || saved.CreatedAt.IsZero() {
		t.Fatal("wrong citation", saved)
	}
	var n int
	if err := s.DB().QueryRowContext(s, "SELECT count(*) FROM citations").Scan(&n); err != nil || n != 2 {
		t.Fatal("citation count", n, err)
	}
	result, err := s.DB().ExecContext(s, "UPDATE sources SET title = 'Revised', url = 'https://example.org/revised' WHERE id = $1", archive.ID)
	if err != nil {
		t.Fatal(err)
	}
	if n, err := result.RowsAffected(); err != nil || n != 1 {
		t.Fatal("source count", n, err)
	}
	check := func(post models.Post, want ...models.CitationLine) {
		t.Helper()
		calls := s.CountSQLCalls(func() {
			lines, err := post.Citations(s)
			if err != nil || !slices.Equal(lines, want) {
				t.Fatal("wrong citation lines", lines, err)
			}
		})
		if calls != 1 {
			t.Fatalf("expected one joined read, got %d", calls)
		}
	}
	revised := func(caption string) models.CitationLine {
		return models.CitationLine{Caption: caption, Title: "Revised", URL: "https://example.org/revised"}
	}
	check(first, revised(caption))
	check(second, revised("Attendance"))

	if _, err := second.Cite(s, other.ID, "Minutes"); err != nil {
		t.Fatal(err)
	}
	check(second, revised("Attendance"), models.CitationLine{Caption: "Minutes", Title: other.Title, URL: other.Url})
	check(first, revised(caption))

	if _, err := s.DB().ExecContext(s, "UPDATE sources SET approved = FALSE"); err != nil {
		t.Fatal(err)
	}
	if _, err := first.Cite(s, other.ID, "Withdrawn"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("expected a withdrawn source", err)
	}
	if lines, err := first.Citations(s); err != nil || len(lines) != 0 {
		t.Fatal("withdrawn source still visible", lines, err)
	}
}

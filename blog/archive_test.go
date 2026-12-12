package main

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"example.com/blog/app/models"
	"example.com/blog/app/views/archives"
	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/view"
)

func TestArchiveCommand(t *testing.T) {
	ctx := t.Context()
	name := filepath.Join(t.TempDir(), "old blog.sqlite3")
	t.Setenv("DATABASE_URL", name)
	database, err := db.Open(ctx, name)
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	// The old snapshot only has public post summaries.
	if _, err := database.ExecContext(ctx, "CREATE TABLE posts (id INTEGER PRIMARY KEY, title TEXT, created_at TIMESTAMP)"); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, "INSERT INTO posts VALUES (83, 'Notes <one>', '2024-02-29 12:00:00')"); err != nil {
		t.Fatal(err)
	}

	check := func(title string) {
		t.Helper()
		want, err := archives.Show("February 2024", []models.PostSummary{{
			ID: 83, Title: title, CreatedAt: time.Date(2024, 2, 29, 12, 0, 0, 0, time.UTC),
		}}).Content()
		if err != nil {
			t.Fatal(err)
		}
		var output strings.Builder
		if err := archive(ctx, []string{"2024-02"}, &output); err != nil {
			t.Fatal(err)
		}
		if output.String() != want {
			t.Fatalf("expected the complete February archive for %q, got %s", title, output.String())
		}
	}
	check("Notes <one>")
	if _, err := database.ExecContext(ctx, "UPDATE posts SET title = 'Revised'"); err != nil {
		t.Fatal(err)
	}
	check("Revised")
}

func TestArchiveErrors(t *testing.T) {
	ctx := t.Context()
	name := filepath.Join(t.TempDir(), "private.sqlite3")
	fail := func(want string, args ...string) {
		t.Helper()
		var output strings.Builder
		err := archive(ctx, args, &output)
		if err == nil || !strings.Contains(err.Error(), want) || strings.Contains(err.Error(), "private") || output.Len() != 0 {
			t.Fatalf("want safe error containing %q and no output, got %v and %d bytes", want, err, output.Len())
		}
	}
	t.Setenv("DATABASE_URL", "")
	fail("YYYY-MM")
	fail("YYYY-MM", "2024-02", "extra")
	for _, month := range []string{"0000-01", "2024-13", "2024-2", "private"} {
		fail("YYYY-MM", month)
	}
	fail("DATABASE_URL", "2024-02")
	t.Setenv("DATABASE_URL", "postgresql://private.invalid/%ZZ")
	fail("DATABASE_URL", "2024-02")
	t.Setenv("DATABASE_URL", name)
	fail("DATABASE_URL", "2024-02")
	database, err := db.Open(ctx, name)
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	fail("posts", "2024-02")
	if _, err := database.ExecContext(ctx, "CREATE TABLE posts (id INTEGER, title TEXT, created_at TIMESTAMP)"); err != nil {
		t.Fatal(err)
	}
	fail("no posts", "2024-02")
}

func TestArchiveRenderError(t *testing.T) {
	page := view.MustParse("private", "partial {{index . 0}}").Render(view.Data{})
	var output strings.Builder
	err := writeArchive(t.Context(), &output, page)
	if err == nil || !strings.Contains(err.Error(), "render") || strings.Contains(err.Error(), "private") || output.Len() != 0 {
		t.Fatalf("want safe render error and no output, got %v and %d bytes", err, output.Len())
	}
}

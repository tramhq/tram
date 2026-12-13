package archive

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"example.com/blog/app/models/monthly"
	"example.com/blog/app/models/published"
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
		want, err := archives.Show("February 2024", []published.Summary{{
			ID: 83, Title: title, CreatedAt: time.Date(2024, 2, 29, 12, 0, 0, 0, time.UTC),
		}}, "").Content()
		if err != nil {
			t.Fatal(err)
		}
		var output strings.Builder
		if err := Run(ctx, []string{"2024-02"}, &output); err != nil {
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
		err := Run(ctx, args, &output)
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
	fail("check access to id, title and created_at", "2024-02")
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

func TestArchiveRailsSQLite(t *testing.T) {
	ctx := t.Context()
	name := filepath.Join(t.TempDir(), "rails.sqlite3")
	t.Setenv("DATABASE_URL", name)
	source, err := db.Open(ctx, name)
	if err != nil {
		t.Fatal(err)
	}
	defer source.Close()
	if _, err := source.ExecContext(ctx, "CREATE TABLE posts (id INTEGER PRIMARY KEY, title TEXT, created_at datetime(6))"); err != nil {
		t.Fatal(err)
	}
	if _, err := source.ExecContext(ctx, `INSERT INTO posts VALUES
		(1, 'December', '2017-12-31 23:59:59.999999'),
		(2, 'Opening', '2018-01-01 00:00:00'),
		(3, 'Fog & <Ferries>', '2018-01-06 00:00:00'),
		(4, 'Closing', '2018-01-31 23:59:59.999999'),
		(5, 'February', '2018-02-01 00:00:00')`); err != nil {
		t.Fatal(err)
	}
	var output strings.Builder
	if err := Run(ctx, []string{"2018-01"}, &output); err != nil {
		t.Fatal(err)
	}
	page := output.String()
	for _, want := range []string{
		`href="/posts/4">Closing</a>`,
		`href="/posts/3">Fog &amp; &lt;Ferries&gt;</a>`,
		`href="/posts/2">Opening</a>`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("archive missing %q", want)
		}
	}
	if strings.Count(page, "<article>") != 3 {
		t.Errorf("expected only the three January posts, got %s", page)
	}

	last := time.Date(2018, 1, 31, 23, 59, 59, 999999000, time.UTC)
	posts, err := monthly.Posts(archiveContext{ctx, source}, last)
	if err != nil || len(posts) != 3 || posts[0].CreatedAt != last {
		t.Fatalf("expected January ending at %v, got %v, %v", last, posts, err)
	}

	// The offline command must keep reading past the first web page.
	for range 21 {
		if _, err := source.ExecContext(ctx, "INSERT INTO posts (title, created_at) VALUES ('New', '2018-01-10 12:00:00')"); err != nil {
			t.Fatal(err)
		}
	}
	output.Reset()
	if err := Run(ctx, []string{"2018-01"}, &output); err != nil {
		t.Fatal(err)
	}
	if strings.Count(output.String(), "<article>") != 24 || strings.Contains(output.String(), "Older posts") {
		t.Fatal("expected the complete month without pagination")
	}

	// A bad date after valid rows must fail the entire read.
	for _, bad := range []string{
		"2018-01-32 00:00:00",
		"2018-01-01 00:00:00,123456",
		"2018-01-01 00:00:00.1234567",
		"2018-02-01 private", // The query also reads nearby dates for offsets.
	} {
		if _, err := source.ExecContext(ctx, "UPDATE posts SET created_at = $1 WHERE id = 2", bad); err != nil {
			t.Fatal(err)
		}
		output.Reset()
		err := Run(ctx, []string{"2018-01"}, &output)
		if err == nil || !strings.Contains(err.Error(), "invalid created_at") || !strings.Contains(err.Error(), "UTC") ||
			strings.Contains(err.Error(), bad) || strings.Contains(err.Error(), "private") || output.Len() != 0 {
			t.Fatalf("expected safe date error for %q and no output, got %v and %d bytes", bad, err, output.Len())
		}
	}

	if _, err := source.ExecContext(ctx, "UPDATE posts SET created_at = '2018-02-01 00:00:00' WHERE id = 2"); err != nil {
		t.Fatal(err)
	}
	output.Reset()
	if err := Run(ctx, []string{"2018-01"}, &output); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(output.String(), "Opening") || strings.Count(output.String(), "<article>") != 23 {
		t.Fatal("retry did not reflect the corrected February date")
	}
}

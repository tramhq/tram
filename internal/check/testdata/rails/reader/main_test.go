package main

import (
	"os"
	"path/filepath"
	"testing"

	"example.com/reader/apptest"
	"example.com/reader/routes"
	"github.com/tramhq/tram/db"
)

func TestMissingLibrary(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.sqlite3")
	t.Setenv("LIBRARY_DB", path)
	if library, err := openLibrary(t.Context()); err == nil {
		library.Close()
		t.Fatal("opened a missing library")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("expected missing library to stay absent, got %v", err)
	}
}

func TestLibraryReadOnly(t *testing.T) {
	path := filepath.Join(t.TempDir(), "library.sqlite3")
	writer, err := db.Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	if _, err := writer.ExecContext(t.Context(), "CREATE TABLE witness (body TEXT)"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("LIBRARY_DB", path)
	library, err := openLibrary(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer library.Close()
	var n int
	if err := library.QueryRowContext(t.Context(), "SELECT COUNT(*) FROM witness").Scan(&n); err != nil {
		t.Fatal(err)
	}
	for _, query := range []string{"INSERT INTO witness VALUES ('changed')", "CREATE TABLE another (id INTEGER)"} {
		_, err := library.ExecContext(t.Context(), query)
		if code, ok := err.(interface{ Code() int }); !ok || code.Code() != 8 { // SQLITE_READONLY
			t.Errorf("%s expected read-only database, got %v", query, err)
		}
	}
}

func TestReaderWithoutLibraryTables(t *testing.T) {
	reader, _ := apptest.NewReader(t)
	reader.Request("POST", "/books/coast/chapters/ferry").AssertStatus(405)
	reader.Get("/").AssertStatus(404)
	reader.Get("/pages").AssertStatus(404)
	reader.Get("/books/coast/chapters/ferry").AssertStatus(500).AssertBody("Internal server error\n")
}

func TestChapterLinks(t *testing.T) {
	reader, source := apptest.NewReader(t)
	source.Exec("CREATE TABLE books (id INTEGER, slug TEXT, title TEXT)")
	source.Exec("CREATE TABLE chapters (book_id INTEGER, slug TEXT, title TEXT, body TEXT, published BOOLEAN, members_only BOOLEAN DEFAULT FALSE)")
	source.Exec("INSERT INTO books VALUES (1, 'coast', 'Coast'), (2, 'hills', 'Hills')")
	source.Exec(`INSERT INTO chapters (book_id, slug, title, body, published) VALUES
		(1, 'ferry', 'Ferry', 'Crossing', TRUE),
		(1, 'storm', 'Draft', 'Secret', FALSE),
		(2, 'ferry', 'Valley Ferry', 'Across the valley', TRUE),
		(2, 'summit', 'Summit', 'Climbing', TRUE),
		(1, 'ferry.json', 'Other', 'Unsupported', TRUE)`)

	check := func(book, slug, body string) {
		t.Helper()
		base := "/books/" + book + "/chapters/" + slug
		if got := routes.ChapterPath(book, slug); got != base {
			t.Errorf("ChapterPath(%q, %q) = %q, want %q", book, slug, got, base)
		}
		for _, suffix := range []string{"", ".html", "/", ".html/"} {
			path := base + suffix
			t.Logf("GET %s", path)
			res := reader.Get(path)
			if body == "" {
				res = res.AssertStatus(404)
				res.AssertBody("Not found")
			} else {
				res.AssertContains("<p>" + body + "</p>")
			}
			res.AssertHeader("Cache-Control", "no-store")
		}
	}
	check("coast", "ferry", "Crossing")
	check("hills", "ferry", "Across the valley")
	check("ferry", "coast", "")
	for _, slug := range []string{"storm", "missing", "summit", "ferry.json", "ferry.xml"} {
		check("coast", slug, "")
	}
	source.Exec("UPDATE chapters SET members_only = TRUE WHERE book_id = 1 AND slug = 'ferry'")
	check("coast", "ferry", "")
	check("hills", "ferry", "Across the valley")
	source.Exec("UPDATE chapters SET members_only = FALSE, published = FALSE WHERE book_id = 1 AND slug = 'ferry'")
	check("coast", "ferry", "")
	check("hills", "ferry", "Across the valley")
}

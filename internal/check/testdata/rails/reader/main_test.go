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

func TestNextChapter(t *testing.T) {
	reader, source := apptest.NewReader(t)
	source.Exec("CREATE TABLE books (id INTEGER, slug TEXT, title TEXT)")
	source.Exec("CREATE TABLE chapters (book_id INTEGER, slug TEXT, title TEXT, body TEXT, published BOOLEAN, members_only BOOLEAN)")
	source.Exec("INSERT INTO books VALUES (1, 'coast', 'Coast'), (2, 'hills', 'Hills')")
	// A legacy copy may allow NULL even though the Rails fixture does not.
	source.Exec(`INSERT INTO chapters VALUES
		(1, 'zebra', 'Zebra', '', TRUE, FALSE),
		(1, 'ferry', 'Ferry', '', TRUE, FALSE),
		(2, 'fog', 'Fog', '', TRUE, FALSE),
		(1, 'gale', 'Gale', '', FALSE, FALSE),
		(1, 'high', 'High', '', TRUE, TRUE),
		(1, 'ice.json', 'Ice', '', TRUE, FALSE),
		(1, 'ice/sea', 'Sea', '', TRUE, FALSE),
		(1, 'ice\sky', 'Sky', '', TRUE, FALSE),
		(1, 'isle', NULL, '', TRUE, FALSE),
		(1, 'jaws', 'Jaws', NULL, TRUE, FALSE),
		(1, 'jetty', 'Jetty & <sea>', '', TRUE, FALSE)`)

	const base = "/books/coast/chapters/"
	for _, suffix := range []string{"", ".html", "/", ".html/"} {
		page := reader.Get(base + "ferry" + suffix).AssertStatus(200)
		page.AssertContains(`rel="next"`)
		page.AssertContains(`href="/books/coast/chapters/jetty"`)
		page.AssertContains(`Next chapter: Jetty &amp; &lt;sea&gt;`)
		for _, hidden := range []string{"Fog", "Gale", "High", "Ice", "Sea", "Sky", "Jaws", "Zebra"} {
			page.AssertNotContains(hidden)
		}
		reader.Get(base + "zebra" + suffix).AssertStatus(200).AssertNotContains(`rel="next"`)
	}
	reader.Get(base + "jetty").AssertStatus(200)
	source.Exec("UPDATE chapters SET members_only = TRUE WHERE slug = 'jetty'")
	reader.Get(base + "jetty.html/").AssertStatus(404).AssertBody("Not found")
	page := reader.Get(base + "ferry")
	page.AssertContains(`href="/books/coast/chapters/zebra"`)
	page.AssertNotContains("Jetty")
	source.Exec("UPDATE chapters SET published = FALSE WHERE slug = 'zebra'")
	reader.Get(base + "zebra/").AssertStatus(404).AssertBody("Not found")
	reader.Get(base + "ferry").AssertNotContains(`rel="next"`)
}

func TestBookLink(t *testing.T) {
	reader, source := apptest.NewReader(t)
	source.Exec("CREATE TABLE books (slug TEXT, title TEXT)")
	source.Exec("INSERT INTO books VALUES ('coast', 'Coast & Sound')")
	if path := routes.BookPath("coast"); path != "/books/coast" {
		t.Fatalf("BookPath returned %q", path)
	}
	page := reader.Get("/books/coast").AssertStatus(200)
	page.AssertHeader("Cache-Control", "no-store")
	page.AssertContains("<title>Coast &amp; Sound</title>")
	page.AssertContains("<h1>Coast &amp; Sound</h1>")
	reader.Get("/books/missing").AssertStatus(404).AssertBody("Not found")
	reader.Request("POST", "/books/coast").AssertStatus(405)
}

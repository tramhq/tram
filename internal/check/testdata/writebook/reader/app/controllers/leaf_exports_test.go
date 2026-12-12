package controllers_test

import (
	"strings"
	"testing"

	"example.com/reader/apptest"
	"example.com/reader/internal/router"
	"example.com/reader/routes"
	tramtest "github.com/tramhq/tram/apptest"
)

func seedBook(source *tramtest.Source) {
	source.Exec("CREATE TABLE books (id INTEGER PRIMARY KEY, slug TEXT, published BOOLEAN)")
	source.Exec("CREATE TABLE leaves (id INTEGER PRIMARY KEY, book_id INTEGER, title TEXT, status TEXT, leafable_type TEXT, leafable_id INTEGER)")
	source.Exec("CREATE TABLE pages (id INTEGER PRIMARY KEY)")
	source.Exec("CREATE TABLE action_text_markdowns (record_id INTEGER, record_type TEXT, name TEXT, content TEXT)")
	source.Exec("CREATE TABLE sections (id INTEGER PRIMARY KEY, body TEXT)")
	source.Exec("INSERT INTO books VALUES (1, 'abc', TRUE)")
	source.Exec("INSERT INTO leaves VALUES (1, 1, 'Start', 'active', 'Page', 8)")
	source.Exec("INSERT INTO pages VALUES (8)")
	source.Exec("INSERT INTO action_text_markdowns VALUES (8, 'Page', 'body', 'Hello!')")
}

func TestExportPath(t *testing.T) {
	reader, source := apptest.NewReader(t)
	seedBook(source)
	path := routes.LeafExportPath("1", "abc", "1", "start")
	if path != "/1/abc/1/start.md" {
		t.Fatalf("unexpected bookmark %q", path)
	}
	for _, link := range []string{path, "/1/old/1/stale.md", routes.LeafExportPath("1", "abc", "1", "old edition")} {
		response := reader.Get(link).AssertStatus(200)
		response.AssertHeader("Content-Type", "text/markdown; charset=utf-8")
		response.AssertContains("http://book.test/1/abc/1/start")
	}
	for _, link := range []string{"/1/abc/1/start", "/1/abc/1/start.md.md", "/1/abc/1/start.html", "/1/abc/1/not.md.json", "/1/abc/1/a.b.md", "/1/a.b/1/start.md", "/1/abc/+1/start.md"} {
		reader.Get(link).AssertStatus(404)
	}
}

func TestReadLeaf(t *testing.T) {
	reader, source := tramtest.NewReader(t, router.Reader)
	seedBook(source)
	response := reader.Get("/1/abc/1/start.md").AssertStatus(200)
	response.AssertHeader("Content-Type", "text/markdown; charset=utf-8")
	response.AssertHeader("Cache-Control", "max-age=0, private, must-revalidate")
	response.AssertHeader("Vary", "Sec-Fetch-Site")
	response.AssertHeader("ETag", `W/"609ad81393b1e5f7fe2d44962bdbdca0"`)
	response.AssertBody("---\ntitle: \"Start\"\nurl: \"http://book.test/1/abc/1/start\"\n---\n\nHello!\n")

	source.Exec("INSERT INTO sections VALUES (8, $1)", "One & two\n\n*Part one*")
	source.Exec("INSERT INTO leaves VALUES (2, 1, $1, 'active', 'Section', 8)", `Tom's "A & B" <Notes>`)
	section := reader.Get("/1/abc/2/old.md").AssertStatus(200)
	section.AssertHeader("ETag", `W/"e084b621d2dc32f1947740667a68c32c"`)
	section.AssertBody(`---
title: "Tom&#39;s &quot;A &amp; B&quot; &lt;Notes&gt;"
url: "http://book.test/1/abc/2/tom-s-a-b-notes"
---

One & two

*Part one*
`)

	const bookmark = "/1/abc/1/start.md"
	source.Exec("UPDATE books SET slug = 'coast'")
	source.Exec("UPDATE leaves SET title = 'New Intro' WHERE id = 1")
	source.Exec("UPDATE action_text_markdowns SET content = $1", "Read **this** & that.\n\n<em>Café</em>\n")
	renamed := reader.Get(bookmark).AssertStatus(200)
	renamed.AssertHeader("ETag", `W/"1390b3a9209e63cf79e9626c2b47c01c"`)
	renamed.AssertBody(`---
title: "New Intro"
url: "http://book.test/1/coast/1/new-intro"
---

Read **this** & that.

<em>Café</em>

`)

	source.Exec("INSERT INTO books VALUES (2, 'second', TRUE)")
	hidden := reader.Get("/2/abc/1/start.md").AssertStatus(404)
	hidden.AssertHeader("Cache-Control", "no-store")
	hidden.AssertBody("Not found")
	reader.Get("/1/abc/999/start.md").AssertStatus(404).AssertBody("Not found")
	source.Exec("UPDATE leaves SET status = 'trashed' WHERE id = 1")
	reader.Get(bookmark).AssertStatus(404).AssertBody("Not found")
	source.Exec("UPDATE leaves SET status = 'active' WHERE id = 1")
	source.Exec("UPDATE books SET published = FALSE WHERE id = 1")
	reader.Get(bookmark).AssertStatus(404).AssertBody("Not found")
	source.Exec("UPDATE books SET published = TRUE WHERE id = 1")
	reader.Get(bookmark).AssertStatus(200).AssertContains("Café")
	for _, path := range []string{"/1/abc/1/start", "/books/1/abc/1/start", "/1/abc/1/start.html", "/1/abc/1/a.b.md", "/1/abc/1/start.md/", "/1/abc/1/a%2fb.md", "/1/abc/+1/start.md", "/1/abc/9223372036854775808/start.md"} {
		reader.Get(path).AssertStatus(404)
	}
	reader.Request("POST", bookmark).AssertStatus(405)
}

func TestReturningReader(t *testing.T) {
	reader, source := tramtest.NewReader(t, router.Reader)
	seedBook(source)
	const bookmark = "/1/abc/1/start.md"
	first := reader.Get(bookmark).AssertStatus(200)
	tag := first.Header("ETag")
	repeat := reader.GetWithHeader(bookmark, "If-None-Match", tag).AssertStatus(304)
	repeat.AssertBody("")
	for _, name := range []string{"ETag", "Vary", "Cache-Control"} {
		repeat.AssertHeader(name, first.Header(name))
	}
	for _, other := range []string{strings.TrimPrefix(tag, "W/"), tag + ", " + tag, "*"} {
		reader.GetWithHeader(bookmark, "If-None-Match", other).AssertStatus(200).AssertContains("Hello!")
	}

	source.Exec("UPDATE action_text_markdowns SET content = 'Second draft'")
	edited := reader.GetWithHeader(bookmark, "If-None-Match", tag).AssertStatus(200)
	edited.AssertContains("Second draft")
	source.Exec("UPDATE books SET slug = 'coast'")
	renamed := reader.GetWithHeader(bookmark, "If-None-Match", edited.Header("ETag")).AssertStatus(200)
	renamed.AssertContains("http://book.test/1/coast/1/start")
	current := renamed.Header("ETag")
	reader.GetWithHeader("/1/coast/1/start.md", "If-None-Match", current).AssertStatus(304).AssertBody("")

	source.Exec("UPDATE books SET published = FALSE")
	hidden := reader.GetWithHeader(bookmark, "If-None-Match", current).AssertStatus(404)
	hidden.AssertHeader("Cache-Control", "no-store")
	hidden.AssertBody("Not found")
	source.Exec("UPDATE books SET published = TRUE")
	reader.GetWithHeader(bookmark, "If-None-Match", current).AssertStatus(304).AssertBody("")
	source.Exec("UPDATE leaves SET status = 'trashed'")
	reader.GetWithHeader(bookmark, "If-None-Match", current).AssertStatus(404).AssertBody("Not found")
}

func TestPublisherHandlesNonASCIITitles(t *testing.T) {
	reader, source := tramtest.NewReader(t, router.Reader)
	seedBook(source)
	const bookmark = "/1/abc/1/start.md"
	tag := reader.Get(bookmark).AssertStatus(200).Header("ETag")

	for _, title := range []string{"Café", "Straße", "東京"} {
		source.Exec("UPDATE leaves SET title = $1 WHERE id = 1", title)
		reader.GetWithHeader(bookmark, "If-None-Match", tag).AssertStatus(501).AssertBody("Use publisher")
		for _, link := range []string{bookmark, "/1/old/1/stale.md"} {
			response := reader.Get(link).AssertStatus(501)
			response.AssertHeader("Content-Type", "text/plain; charset=utf-8")
			response.AssertHeader("Cache-Control", "no-store")
			response.AssertBody("Use publisher")
		}
	}

	source.Exec("UPDATE books SET published = FALSE WHERE id = 1")
	reader.Get(bookmark).AssertStatus(404).AssertBody("Not found")
	source.Exec("UPDATE books SET published = TRUE WHERE id = 1")
	source.Exec("UPDATE leaves SET status = 'trashed' WHERE id = 1")
	reader.Get(bookmark).AssertStatus(404).AssertBody("Not found")

	source.Exec("UPDATE leaves SET status = 'active', title = 'Back Again' WHERE id = 1")
	reader.Get(bookmark).AssertStatus(200).AssertContains("http://book.test/1/abc/1/back-again")
}

package controllers_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"example.com/blog/app/controllers"
	"example.com/blog/app/models"
	"example.com/blog/apptest"
	"example.com/blog/internal/archive"
	"example.com/blog/routes"
	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/db"
)

func TestMonthlyArchive(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	publish := func(title string, date time.Time) models.Post {
		t.Helper()
		post, err := models.Posts().Create(s, models.PostParams{Title: title, Body: "Journal entry"})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.DB().ExecContext(s, `UPDATE posts SET created_at = $1 WHERE id = $2`, date, post.ID); err != nil {
			t.Fatal(err)
		}
		post.CreatedAt = date
		return post
	}
	start := time.Date(2024, time.February, 1, 0, 0, 0, 0, time.UTC)
	publish("Last year", start.AddDate(-1, 0, 0))
	// Still January on the Pacific coast when February begins in UTC.
	post := publish("Notes <one>", start.In(time.FixedZone("PST", -8*60*60)))
	publish("Leap day", start.AddDate(0, 1, 0).Add(-time.Second))
	publish("Next month", start.AddDate(0, 1, 0))

	path := routes.ArchivePath(post.ArchiveMonth())
	if path != "/archive/2024/02" {
		t.Fatalf("expected February in UTC, got %s", path)
	}
	index := s.Get(routes.PostsPath())
	index.AssertContains(`<time datetime="2024-02-01">`)
	index.AssertContains(`href="` + path + `">1 Feb 2024</a>`)
	var exported strings.Builder
	if err := archive.Export(s, start, &exported); err != nil {
		t.Fatal(err)
	}
	page := s.Get(path).AssertStatus(http.StatusOK)
	page.AssertBody(exported.String())
	page.AssertContains(`<time datetime="2024-02-01">`)
	page.AssertContains("<h1>February 2024</h1>")
	page.AssertContains(`href="` + routes.PostPath(post.ID) + `">Notes &lt;one&gt;</a>`)
	page.AssertNotContains(post.Title)
	page.AssertContains("Leap day")
	page.AssertNotContains("Last year")
	page.AssertNotContains("Next month")
	s.Get(routes.PostPath(post.ID)).AssertContains(post.Body)

	for _, month := range []string{
		"0000/01", "2024/04", "2024/00", "2024/13", "2024/2", "024/02", "02024/02", "year/02",
		"2024/02.html", "2024/02/", "2024/02.html/",
	} {
		s.Get("/archive/" + month).AssertStatus(http.StatusNotFound).AssertContains("404 page not found")
	}
}

func TestArchiveFromExistingPosts(t *testing.T) {
	t.Parallel()
	reader, source := apptest.NewReader(t)
	source.Exec("CREATE TABLE posts (id INTEGER PRIMARY KEY, title TEXT, created_at TIMESTAMP)")
	source.Exec("INSERT INTO posts VALUES (83, $1, '2024-02-29 12:00:00')", "Leap day <one>")

	const path = "/archive/2024/02"
	reader.Get(path).AssertContains(`href="/posts/83">Leap day &lt;one&gt;</a>`)

	source.Exec("UPDATE posts SET title = $1 WHERE id = 83", "Revised")
	page := reader.Get(path)
	page.AssertContains(`href="/posts/83">Revised</a>`)
	page.AssertNotContains("Leap day")

	source.Exec("DELETE FROM posts WHERE id = 83")
	reader.Get(path).AssertStatus(http.StatusNotFound).AssertNotContains("Revised")
}

func TestMonthlyArchivePages(t *testing.T) {
	t.Parallel()
	reader, source := apptest.NewReader(t)
	source.Exec("CREATE TABLE posts (id BIGINT PRIMARY KEY, title TEXT, created_at TIMESTAMP)")
	publish := func(id int64) {
		source.Exec("INSERT INTO posts VALUES ($1, $2, '2024-02-29 12:00:00')", id, fmt.Sprintf("Entry %d", id))
	}
	for id := int64(-21); id <= 19; id++ {
		publish(id)
	}

	checkEntries := func(body string, newest, oldest int64) {
		t.Helper()
		articles := strings.Split(body, "<article")[1:]
		if got, want := len(articles), int(newest-oldest+1); got != want {
			t.Fatalf("got %d articles, want %d", got, want)
		}
		if got := strings.Count(body, "Entry "); got != len(articles) {
			t.Fatalf("got %d entry titles for %d articles", got, len(articles))
		}
		for i, section := range articles {
			id := newest - int64(i)
			article, _, closed := strings.Cut(section, "</article>")
			link := fmt.Sprintf(`<a href="%s">Entry %d</a>`, routes.PostPath(id), id)
			if !closed || strings.Count(article, "</a>") != 1 || !strings.Contains(article, link) {
				t.Fatalf("article %d should link only to entry %d", i+1, id)
			}
		}
	}

	const path = "/archive/2024/02"
	first := reader.Get(path)
	checkEntries(first.Body(), 19, 0)
	first.AssertContains(`<a href="/archive/2024/02?before=0">Older posts</a>`)

	publish(20)
	second := reader.Get(path + "?before=0")
	checkEntries(second.Body(), -1, -20)
	second.AssertContains(`<a href="/archive/2024/02?before=-20">Older posts</a>`)

	last := reader.Get(path + "?before=-20")
	checkEntries(last.Body(), -21, -21)
	last.AssertNotContains("Older posts")
	reader.Get(path + "?before=-21").AssertStatus(http.StatusNotFound)
	for _, query := range []string{"before", "before=", "before=%2B1", "before=x", "before=9223372036854775808",
		"before=-9223372036854775809", "before=1&before=1", "before=1&before=%zz"} {
		reader.Get(path + "?" + query).AssertStatus(http.StatusBadRequest)
	}
}

func TestArchiveReadsWhileSQLiteWriterActive(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "archive.sqlite3")
	web, err := db.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer web.Close()
	if _, err := web.ExecContext(ctx, `
		PRAGMA busy_timeout = 1;
		CREATE TABLE posts (id INTEGER PRIMARY KEY, title TEXT, created_at TIMESTAMP);
		INSERT INTO posts VALUES (83, 'Leap day', '2024-02-29 12:00:00')`); err != nil {
		t.Fatal(err)
	}
	other, err := db.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	writer, err := other.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Rollback()
	if _, err := writer.ExecContext(ctx, "UPDATE posts SET title = 'Draft'"); err != nil {
		t.Fatal(err)
	}
	page := httptest.NewRecorder()
	r := app.NewRouter(web)
	r.Handle("GET /archive/2024/02", func(c *app.Context) error {
		return new(controllers.ArchivesController).Show(c, "2024", "02")
	})
	r.ServeHTTP(page, httptest.NewRequestWithContext(ctx, "GET", "/archive/2024/02", nil))
	if page.Code != http.StatusOK || !strings.Contains(page.Body.String(), `href="/posts/83">Leap day</a>`) {
		t.Fatalf("expected the committed archive entry during an edit, status %d", page.Code)
	}
}

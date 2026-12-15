package history_test

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"example.com/blog/internal/router/history"
	"github.com/tramhq/tram/apptest"
	"github.com/tramhq/tram/db"
)

func TestArchiveReader(t *testing.T) {
	t.Parallel()
	reader, source := apptest.NewReader(t, history.New)
	source.Exec("CREATE TABLE posts (id INTEGER PRIMARY KEY, title TEXT, created_at TIMESTAMP)")
	source.Exec("INSERT INTO posts VALUES (83, $1, '2024-02-29 12:00:00')", "Leap day <one>")

	const path = "/archive/2024/02"
	reader.Get(path).AssertContains(`href="/posts/83">Leap day &lt;one&gt;</a>`)
	for _, invalid := range []string{"/archive/2024", "/archive/2024/02.html", "/archive/2024/%2F", "/archive/2024/13"} {
		reader.Get(invalid).AssertStatus(http.StatusNotFound)
	}
	reader.Get(path + "?before=1&before=2").AssertStatus(http.StatusBadRequest)

	source.Exec("UPDATE posts SET title = $1 WHERE id = 83", "Revised")
	page := reader.Get(path)
	page.AssertContains(`href="/posts/83">Revised</a>`)
	page.AssertNotContains("Leap day")

	source.Exec("DELETE FROM posts WHERE id = 83")
	reader.Get(path).AssertStatus(http.StatusNotFound).AssertNotContains("Revised")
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
	r := history.New(web)
	r.ServeHTTP(page, httptest.NewRequestWithContext(ctx, "GET", "/archive/2024/02", nil))
	if page.Code != http.StatusOK || !strings.Contains(page.Body.String(), `href="/posts/83">Leap day</a>`) {
		t.Fatalf("expected the committed archive entry during an edit, status %d", page.Code)
	}
}

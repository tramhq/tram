package router

import (
	"net/http"
	"strings"
	"testing"

	_ "example.com/blog/db/migrate"
	"example.com/blog/db/setup"
	"example.com/blog/routes"
	"github.com/tramhq/tram/apptest"
	"github.com/tramhq/tram/cache"
	"github.com/tramhq/tram/db"
)

func TestDiscussionAcrossEditions(t *testing.T) {
	t.Parallel()
	mux := http.NewServeMux()
	shared := cache.WithStore(mux, cache.Memory())
	edition := func(title string) *apptest.Session {
		t.Helper()
		s := apptest.New(t, func(d *db.Database) http.Handler {
			// The prefixes only select a router for the test.
			mux.Handle("/"+title+"/", http.StripPrefix("/"+title, New(d)))
			return shared
		}, setup.Systems...)
		for _, q := range []string{
			"INSERT INTO posts(title,body,author_id) VALUES($1,'Story','guest')",
			"INSERT INTO comments(post_id,body) VALUES(1,$1 || ' reply')",
		} {
			if _, err := s.DB().ExecContext(s, q, title); err != nil {
				t.Fatal(err)
			}
		}
		return s
	}
	north, south := edition("North"), edition("South")
	check := func(s *apptest.Session, title, other, revision string) {
		t.Helper()
		var body string
		if err := s.DB().QueryRowContext(s, "SELECT body FROM comments WHERE post_id = 1").Scan(&body); err != nil {
			t.Fatal(err)
		}
		path := "/" + title + routes.PostCommentsPath(1)
		page := s.Get(path).AssertStatus(http.StatusOK)
		page.AssertContains("Comments on " + title)
		// The first stream message can replace the replies rendered in the page.
		for source, html := range map[string]string{"page": page.Body(), "snapshot": s.OpenPublicStream(path)()} {
			if !strings.Contains(html, body) || strings.Contains(html, other+" reply") ||
				!strings.Contains(html, `data-tram-revision="`+revision+`"`) {
				t.Errorf("%s %s: want only %q at revision %s", title, source, body, revision)
			}
		}
	}
	check(north, "North", "South", "1")
	check(south, "South", "North", "1")

	// Warm the opposite edition first at the next matching revision.
	for _, s := range []*apptest.Session{north, south} {
		if _, err := s.DB().ExecContext(s, "UPDATE comments SET body = body || ' edited'"); err != nil {
			t.Fatal(err)
		}
	}
	check(south, "South", "North", "2")
	check(north, "North", "South", "2")
}

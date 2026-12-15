package router

import (
	"net/http"
	"strings"
	"testing"

	"example.com/blog/app/models"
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
	type edition struct {
		*apptest.Session
		post  models.Post
		reply models.Comment
	}
	seed := func(title string) edition {
		t.Helper()
		s := apptest.New(t, func(d *db.Database) http.Handler {
			// The prefixes only select a router for the test.
			mux.Handle("/"+title+"/", http.StripPrefix("/"+title, New(d)))
			return shared
		}, setup.Systems...)
		post, err := models.Posts().Create(s, models.PostParams{Title: title, Body: "Story", AuthorID: "guest"})
		if err != nil {
			t.Fatal(err)
		}
		reply, err := post.Comments().Create(s, models.CommentParams{Body: title + " reply"})
		if err != nil {
			t.Fatal(err)
		}
		return edition{s, post, reply}
	}
	north, south := seed("North"), seed("South")
	if north.post.ID != south.post.ID {
		t.Fatalf("need matching story IDs, got %d and %d", north.post.ID, south.post.ID)
	}
	check := func(s, other edition, revision string) {
		t.Helper()
		var body string
		if err := s.DB().QueryRowContext(s, "SELECT body FROM comments WHERE id = $1 AND post_id = $2", s.reply.ID, s.post.ID).Scan(&body); err != nil {
			t.Fatal(err)
		}
		path := "/" + s.post.Title + routes.PostCommentsPath(s.post.ID)
		page := s.Get(path).AssertStatus(http.StatusOK)
		page.AssertContains("Comments on " + s.post.Title)
		// The first stream message can replace the replies rendered in the page.
		for source, html := range map[string]string{"page": page.Body(), "snapshot": s.OpenPublicStream(path)()} {
			if !strings.Contains(html, body) || strings.Contains(html, other.reply.Body) ||
				!strings.Contains(html, `data-tram-revision="`+revision+`"`) {
				t.Errorf("%s %s: want only %q at revision %s", s.post.Title, source, body, revision)
			}
		}
	}
	check(north, south, "1")
	check(south, north, "1")

	// Warm the opposite edition first at the next matching revision.
	for _, s := range []edition{north, south} {
		if _, err := s.DB().ExecContext(s, "UPDATE comments SET body = body || ' edited' WHERE id = $1 AND post_id = $2", s.reply.ID, s.post.ID); err != nil {
			t.Fatal(err)
		}
	}
	check(south, north, "2")
	check(north, south, "2")
}

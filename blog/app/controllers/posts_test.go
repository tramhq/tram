package controllers_test

import (
	"testing"

	"example.com/blog/app/models"
	"example.com/blog/apptest"
	"example.com/blog/routes"
)

func TestCreatePost(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	s.Get(routes.PostsPath()).AssertContains("No posts yet.")

	author := s.LoginAccount("first")
	res := s.As(author).Post(routes.PostsPath(), apptest.Form{
		"title":     "First <post>",
		"body":      "Hello & welcome",
		"byline":    "Another writer",
		"author_id": "someone-else",
	})

	post := apptest.Last(s, models.Posts())
	res.AssertRedirect(routes.PostPath(post.ID))
	if author.ID == "" || post.AuthorID != author.ID || post.Byline != "Another writer" {
		t.Fatalf("expected owner %q and an independent byline, got %+v", author.ID, post)
	}
	s.Get(routes.PostsPath()).AssertContains("First &lt;post&gt;")
	page := s.Get(routes.PostPath(post.ID))
	page.AssertContains(post.Published())
	page.AssertContains("Hello &amp; welcome")
}

func TestOverlappingSessions(t *testing.T) {
	t.Parallel()
	a, b := apptest.New(t), apptest.New(t)
	a.As(a.LoginAccount("first")).Post(routes.PostsPath(), apptest.Form{"title": "Private A", "body": "A"})
	b.Get(routes.PostsPath()).AssertContains("No posts yet.")
	b.As(b.LoginAccount("first")).Post(routes.PostsPath(), apptest.Form{"title": "Private B", "body": "B"})
	for session, want := range map[*apptest.Session]string{a: "Private A", b: "Private B"} {
		posts, err := models.Posts().All(session)
		if err != nil || len(posts) != 1 || posts[0].Title != want {
			t.Fatalf("session %q: %v, %v", want, posts, err)
		}
		// Two sessions can even share a testing.T. Both need a real row.
		post := session.Fixtures().Post("first")
		session.Get(routes.PostPath(post.ID)).AssertContains(post.Title)
	}
}

func TestInvalidPostKeepsDraft(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	s.As(s.LoginAccount("first"))
	page := s.Post(routes.PostsPath()+"?reading_minutes=9", apptest.Form{
		"title": "   ", "byline": "A & B", "reading_minutes": "+007",
		"body": "\n</textarea><script>private draft</script>", "author_id": "someone-else",
	}).AssertStatus(422)
	page.AssertHeader("Cache-Control", "no-store")
	page.AssertContains("A title and body are required.")
	page.AssertContains("A &amp; B")
	page.AssertContains("&lt;/textarea&gt;&lt;script&gt;private draft&lt;/script&gt;")
	page.AssertNotContains("someone-else")
	s.Get(routes.PostsPath()).AssertNotContains("private draft")
}

func TestMalformedDraftIsNotReflected(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	s.As(s.LoginAccount("first"))
	for _, body := range []string{"private\x00", "private\xff"} {
		page := s.Post(routes.PostsPath(), apptest.Form{
			"title": "   ", "body": body, "byline": "private",
		}).AssertStatus(422)
		page.AssertNotContains("private")
	}
}

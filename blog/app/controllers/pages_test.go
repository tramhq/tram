package controllers_test

import (
	"fmt"
	"net/http"
	"testing"

	"example.com/blog/app/models"
	"example.com/blog/apptest"
	"example.com/blog/routes"
)

func TestPostPages(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	first := s.LoginAccount("first")
	other := s.LoginAccount("other")
	publish := func(title, owner string) models.Post {
		t.Helper()
		post, err := models.Posts().Create(s, models.PostParams{
			Title: title, Body: "Full story", AuthorID: owner, Byline: first.Email,
		})
		if err != nil {
			t.Fatal(err)
		}
		return post
	}
	oldest := publish("First <entry>", first.ID)
	boundary := publish("At the boundary", first.ID)
	second := publish("Second oldest on page", first.ID)
	third := publish("Third oldest on page", first.ID)
	for i := range 17 {
		publish(fmt.Sprintf("Story %d", i), first.ID)
	}
	publish("Another author", other.ID)
	legacy := publish("Before accounts", "")

	public := s.Get("/posts?author_id=" + first.ID)
	public.AssertNotContains("My posts")
	public.AssertContains("Another author")
	public.AssertContains(`href="` + routes.PostPath(legacy.ID) + `">Before accounts</a>`)
	public.AssertNotContains(second.Title)
	public.AssertContains(third.Title)
	older := fmt.Sprintf("/posts?before=%d", third.ID)
	public.AssertContains(`href="` + older + `">Older posts</a>`)

	s.As(first).Get("/posts").AssertContains(`href="/my_posts">My posts</a>`)
	mine := s.Get("/my_posts?author_id=" + other.ID)
	mine.AssertHeader("Cache-Control", "no-store")
	mine.AssertContains("<h1>My posts</h1>")
	mine.AssertContains(`href="/posts"`)
	mine.AssertContains(boundary.Title)
	mine.AssertNotContains("Another author")
	mine.AssertNotContains(legacy.Title)
	mine.AssertNotContains("First &lt;entry&gt;")
	mine.AssertNotContains("Full story")
	more := fmt.Sprintf("/my_posts?before=%d", boundary.ID)
	mine.AssertContains(`href="` + more + `">Older posts</a>`)

	publish("Breaking news", first.ID)
	public = s.Get(older)
	public.AssertContains(second.Title)
	public.AssertNotContains(third.Title)
	public.AssertNotContains("Older posts")
	if _, err := s.DB().ExecContext(s, "DELETE FROM posts WHERE id = $1", boundary.ID); err != nil {
		t.Fatal(err)
	}
	last := s.Get(more + "&author_id=" + other.ID)
	last.AssertHeader("Cache-Control", "no-store")
	last.AssertContains(`href="` + routes.PostPath(oldest.ID) + `">First &lt;entry&gt;</a>`)
	last.AssertNotContains(second.Title)
	last.AssertNotContains("Older posts")
	last.AssertContains(`href="/my_posts">Latest posts</a>`)
	s.As(other).Get("/my_posts").AssertContains("Another author")
	s.Get("/my_posts").AssertNotContains("Breaking news")
}

func TestPostPageInput(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	s.Get("/my_posts").AssertStatus(http.StatusUnauthorized).AssertHeader("Cache-Control", "no-store")
	s.Get("/my_posts?before=").AssertStatus(http.StatusUnauthorized)
	s.As(s.LoginAccount("first"))
	for _, path := range []string{"/posts", "/my_posts"} {
		s.Get(path + "?from=email").AssertContains("No posts yet.")
		empty := s.Get(path + "?before=1")
		empty.AssertNotContains("Older posts")
		empty.AssertContains(`href="` + path + `">Latest posts</a>`)
		for _, query := range []string{"before", "before=", "before=0", "before=-1", "before=%2B2",
			"before=x", "before=9223372036854775808", "before=1&before=2", "before=1&before=%zz"} {
			s.Get(path + "?" + query).AssertStatus(http.StatusBadRequest).AssertContains("Invalid page")
		}
	}
}

func TestReturningReaderScripts(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	page := s.Get(routes.PostsPath())
	for path, element := range map[string]string{
		"/_tram/turbo.js":   "turbo-frame",
		"/_tram/streams.js": "tram-stream",
	} {
		page.AssertContains(`<script type="module" src="` + path + `"></script>`)
		first := s.Get(path)
		first.AssertContains(element)
		tag := first.Header("ETag")

		cached := s.GetWithHeader(path, "If-None-Match", tag)
		cached.AssertStatus(http.StatusNotModified).AssertBody("")
		stale := s.GetWithHeader(path, "If-None-Match", `"old"`)
		stale.AssertContains(element)
		stale.AssertHeader("ETag", tag)
	}
}

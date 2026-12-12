package controllers_test

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"example.com/blog/app/models"
	"example.com/blog/apptest"
)

func TestTitleSearch(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	author := s.LoginAccount("first")
	other := s.LoginAccount("other")
	publish := func(title, owner string) models.Post {
		t.Helper()
		post, err := models.Posts().Create(s, models.PostParams{
			Title: title, AuthorID: owner, Body: "50% a+b a_b", Byline: "Café",
		})
		if err != nil {
			t.Fatal(err)
		}
		return post
	}
	post := publish("Old Café 50% a+b a_b story", author.ID)
	publish("New café 500 a b axb story", author.ID)
	publish("Legacy 50%", "")
	publish("Another 50%", other.ID)
	if ok, err := models.Drafts().Save(s, models.DraftParams{Title: "Private 50%", AuthorID: author.ID}); !ok || err != nil {
		t.Fatalf("save draft: %v", err)
	}

	for _, part := range []string{"50%", "a+b", "a_b", "Café", " 50% "} {
		page := s.Get("/posts?q=" + url.QueryEscape(part))
		page.AssertContains("Old Café")
		page.AssertNotContains("New café")
		page.AssertNotContains("Private 50%")
	}
	s.Get("/posts?q=caf").AssertNotContains("Old Café")
	s.Get("/posts?q=++50%25").AssertContains("No matching posts.")
	s.Get("/posts?q=Cafe").AssertContains("No matching posts.")
	s.Get("/posts?q=50%25").AssertContains("Legacy 50%")
	s.Get("/my_posts?q=50%25").AssertStatus(http.StatusUnauthorized)
	s.Get("/my_posts?q=%00").AssertStatus(http.StatusUnauthorized)
	mine := s.As(author).Get("/my_posts?q=50%25&author_id=" + other.ID)
	mine.AssertHeader("Cache-Control", "no-store")
	mine.AssertContains("Old Café")
	mine.AssertNotContains("Another 50%")
	mine.AssertNotContains("Legacy 50%")
	mine.AssertNotContains("Private 50%")

	if ok, err := post.CorrectTitle(s, "Updated heading", post.TitleRevision); !ok || err != nil {
		t.Fatalf("correct title: %v", err)
	}
	s.Get("/my_posts?q=50%25").AssertContains("No matching posts.")
	s.Get("/posts?q=heading").AssertContains("Updated heading")
	for _, path := range []string{"/posts", "/my_posts"} {
		s.Get(path + "?q=").AssertContains("Updated heading")
		for _, query := range []string{"q=x&q=y", "q=%00", "q=%ff", "q=x%zz", "q=a%0Db", "q=a%0Ab", "q=x&before=0"} {
			s.Get(path + "?" + query).AssertStatus(http.StatusBadRequest)
		}
	}
}

func TestTitleSearchLinks(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	author := s.LoginAccount("first")
	other := s.LoginAccount("other")
	const part = `a+b & 50% "<x>`
	if _, err := models.Posts().Create(s, models.PostParams{
		Title: "Another writer " + part, AuthorID: other.ID, Body: "Story",
	}); err != nil {
		t.Fatal(err)
	}
	var boundary int64
	for i := range 21 {
		post, err := models.Posts().Create(s, models.PostParams{
			Title: fmt.Sprintf("Entry %d %s", i, part), AuthorID: author.ID, Body: "Story",
		})
		if err != nil {
			t.Fatal(err)
		}
		if i == 1 {
			boundary = post.ID
		}
		if _, err := models.Posts().Create(s, models.PostParams{Title: "Unrelated", AuthorID: author.ID, Body: "Story"}); err != nil {
			t.Fatal(err)
		}
	}
	q := "q=" + url.QueryEscape(part)
	link := strings.ReplaceAll(q, "+", "&#43;")
	saved := fmt.Sprintf("/my_posts?before=%d&%s", boundary, q)
	s.Get(saved).AssertStatus(http.StatusUnauthorized)
	theirs := s.As(other).Get(saved)
	theirs.AssertContains("Another writer")
	theirs.AssertNotContains("Entry 0 ")
	mine := s.As(author).Get(saved)
	mine.AssertContains("Entry 0 ")
	mine.AssertNotContains("Another writer")
	mine.AssertNotContains("Unrelated")

	for _, path := range []string{"/posts", "/my_posts"} {
		first := s.Get(path + "?" + q)
		first.AssertContains("Entry 1 ")
		first.AssertNotContains("Entry 0 ")
		first.AssertNotContains("Unrelated")
		first.AssertContains(fmt.Sprintf(`href="%s?before=%d&amp;%s">Older posts</a>`, path, boundary, link))
		last := s.Get(fmt.Sprintf("%s?before=%d&%s", path, boundary, q))
		last.AssertContains("Entry 0 ")
		last.AssertNotContains("Entry 1 ")
		last.AssertNotContains("Older posts")
		last.AssertContains(`href="` + path + "?" + link + `">Latest posts</a>`)
		last.AssertContains(`href="/posts?` + link + `">All posts</a>`)
		last.AssertContains(`href="/my_posts?` + link + `">My posts</a>`)
		last.AssertContains(`method="get" action="` + path + `"`)
		last.AssertContains(`name="q" value="a&#43;b &amp; 50% &#34;&lt;x&gt;" autocomplete="off"`)
		last.AssertContains(`href="` + path + `">Clear search</a>`)
	}
}

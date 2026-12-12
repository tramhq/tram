package controllers_test

import (
	"net/http"
	"testing"

	"example.com/blog/app/models"
	"example.com/blog/apptest"
	"example.com/blog/routes"
)

func TestReadingMinutes(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	author := s.LoginAccount("first")
	s.As(author)
	for _, minutes := range []string{"7", "9223372036854775807"} {
		res := s.Post(routes.PostsPath(), apptest.Form{
			"title": "A day on the coast", "body": "By ferry",
			"reading_minutes": minutes, "author_id": "someone-else",
		})
		post := apptest.Last(s, models.Posts())
		res.AssertRedirect(routes.PostPath(post.ID))
		if post.AuthorID != author.ID {
			t.Fatal("post did not belong to the signed-in author")
		}
		s.Get(routes.PostPath(post.ID)).AssertContains(minutes + " min read")
	}
	s.Get(routes.PostsPath()).AssertContains(`name="reading_minutes"`)
}

func TestReadingMinutesOptional(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	s.As(s.LoginAccount("first"))
	for _, form := range []apptest.Form{{}, {"reading_minutes": ""}, {"reading_minutes": "0"}} {
		form["title"], form["body"] = "Short note", "Hello"
		res := s.Post(routes.PostsPath()+"?reading_minutes=9", form)
		post := apptest.Last(s, models.Posts())
		res.AssertRedirect(routes.PostPath(post.ID))
		s.Get(routes.PostPath(post.ID)).AssertNotContains("min read")
	}
}

func TestReadingMinutesMalformed(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	s.As(s.LoginAccount("first"))
	for _, minutes := range []string{"1.5", " 7", "7 ", "1e2", "9223372036854775808", "-9223372036854775809"} {
		t.Logf("reading_minutes=%q", minutes)
		s.Post(routes.PostsPath(), apptest.Form{
			"title": "A draft", "body": "Text", "reading_minutes": minutes,
		}).AssertStatus(http.StatusBadRequest)
	}
	s.Get(routes.PostsPath()).AssertContains("No posts yet.")
}

func TestReadingMinutesNegative(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	s.As(s.LoginAccount("first"))
	for _, minutes := range []string{"-1", "-9223372036854775808"} {
		t.Logf("reading_minutes=%q", minutes)
		res := s.Post(routes.PostsPath(), apptest.Form{
			"title": "A draft", "body": "Text", "reading_minutes": minutes,
		})
		res.AssertStatus(http.StatusUnprocessableEntity).AssertContains("Reading minutes cannot be negative.")
	}
	s.Get(routes.PostsPath()).AssertContains("No posts yet.")
}

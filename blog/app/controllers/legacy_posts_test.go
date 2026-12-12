package controllers_test

import (
	"net/http"
	"testing"

	"example.com/blog/app/models"
	"example.com/blog/apptest"
	"example.com/blog/routes"
)

func TestMatchingBylineDoesNotClaimExistingPost(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	author := s.LoginAccount("first")
	old, err := models.Posts().Create(s, models.PostParams{
		Title: "Archive", Body: "Written before sign-in", Byline: author.Email,
	})
	if err != nil {
		t.Fatal(err)
	}
	s.Get(routes.PostPath(old.ID)).AssertContains("By " + author.Email)
	s.Post(routes.PostCommentsPath(old.ID), apptest.Form{"body": "Still here"}).
		AssertRedirect(routes.PostPath(old.ID))

	page := s.As(author).Get(routes.PostPath(old.ID))
	page.AssertContains("Still here")
	page.AssertNotContains(`name="attachment"`)
	s.Post(routes.PostAttachmentsPath(old.ID), apptest.Form{
		"attachment": apptest.File("testdata/notes.txt"), "author_id": author.ID,
	}).AssertStatus(http.StatusForbidden)
	s.Get(routes.PostAttachmentsPath(old.ID)).AssertStatus(http.StatusNotFound)
	res := s.Post(routes.PostsPath(), apptest.Form{
		"title": "Today", "body": "A new post", "byline": author.Email,
	})
	post := apptest.Last(s, models.Posts())
	res.AssertRedirect(routes.PostPath(post.ID))
	if post.AuthorID != author.ID {
		t.Fatal("new post does not belong to the signed-in author")
	}
	archive, err := models.Posts().Find(s, old.ID)
	if err != nil || archive.AuthorID != "" || archive.Byline != author.Email {
		t.Fatalf("expected unchanged ownerless post, got %+v, %v", archive, err)
	}
}

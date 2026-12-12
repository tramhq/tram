package controllers_test

import (
	"net/http"
	"testing"

	"example.com/blog/app/models"
	"example.com/blog/apptest"
	"example.com/blog/routes"
)

func TestPostAttachment(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	author := s.LoginAccount("first")
	res := s.As(author).Post(routes.PostsPath(), apptest.Form{
		"title": "Walking the river trail", "body": "Our route from the station.",
	})
	post := apptest.Last(s, models.Posts())
	res.AssertRedirect(routes.PostPath(post.ID))
	reply, err := post.Comments().Create(s, models.CommentParams{Body: "Cross <here> & turn left."})
	if err != nil {
		t.Fatal(err)
	}
	const escaped = "Cross &lt;here&gt; &amp; turn left."
	path := routes.PostAttachmentsPath(post.ID)
	page := s.Get(routes.PostPath(post.ID))
	page.AssertContains(escaped)
	page.AssertContains(reply.Published())
	page.AssertContains(`enctype="multipart/form-data"`)
	page.AssertContains(`name="attachment"`)
	page.AssertContains(`action="` + path + `"`)
	page.AssertContains("Anyone can download this file")
	s.Get(path).AssertStatus(http.StatusNotFound)
	token := page.FormToken()
	discussion := s.Get(routes.PostCommentsPath(post.ID))
	discussion.AssertContains(escaped)
	discussion.AssertContains(reply.Published())
	discussion.AssertNotContains(token)

	s.Post(path, apptest.Form{
		"_csrf":      token,
		"attachment": apptest.File("testdata/notes.txt"),
	}).AssertRedirect(routes.PostPath(post.ID))
	s.AssertStored(post.Attachment())
	s.Get(routes.PostPath(post.ID)).AssertNotContains(`name="attachment"`)
	s.Post(path, apptest.Form{"attachment": apptest.File("testdata/notes.txt")}).
		AssertStatus(http.StatusConflict)

	s.Post(routes.SignOutsPath(), nil).AssertRedirect("/")
	page = s.Get(routes.PostPath(post.ID))
	page.AssertHeader("Cache-Control", "no-store")
	page.AssertContains(`href="` + path + `"`)
	page.AssertContains("Download notes.txt")
	page.AssertContains(escaped)
	page.AssertContains(reply.Published())
	page.AssertNotContains(token)
	s.Get(path).AssertContains("Turn left after the footbridge.")
	s.Post(routes.PostCommentsPath(post.ID), apptest.Form{"body": "Thanks for the directions!"}).
		AssertRedirect(routes.PostPath(post.ID))
	s.Get(routes.PostPath(post.ID)).AssertContains("Thanks for the directions!")
}

func TestAttachmentRequiresOwnerAndToken(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	owner := s.LoginAccount("first")
	other := s.LoginAccount("other")
	post, err := models.Posts().Create(s, models.PostParams{
		Title: "Trail notes", Body: "A shared byline", AuthorID: owner.ID, Byline: other.Email,
	})
	if err != nil {
		t.Fatal(err)
	}
	path := routes.PostAttachmentsPath(post.ID)
	form := apptest.Form{"author_id": owner.ID, "attachment": apptest.File("testdata/notes.txt")}
	s.Get(routes.PostPath(post.ID)).AssertNotContains(`name="attachment"`)
	s.Post(path, form).AssertStatus(http.StatusUnauthorized)
	s.As(other).Get(routes.PostPath(post.ID)).AssertNotContains(`name="attachment"`)
	s.Post(path, form).AssertStatus(http.StatusForbidden)

	s.As(owner).Post(path, apptest.Form{
		"_csrf": "wrong", "attachment": apptest.File("testdata/notes.txt"),
	}).AssertStatus(http.StatusForbidden)
	s.Post(path, apptest.Form{"other": apptest.File("testdata/notes.txt")}).
		AssertStatus(http.StatusUnprocessableEntity)
	s.Post(routes.PostAttachmentsPath(post.ID+1), form).AssertStatus(http.StatusNotFound)
	s.Get(path).AssertStatus(http.StatusNotFound)
}

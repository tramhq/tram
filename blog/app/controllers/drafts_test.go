package controllers_test

import (
	"net/http"
	"testing"

	"example.com/blog/app/models"
	"example.com/blog/apptest"
	"example.com/blog/routes"
)

func TestResumeDraft(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	path := routes.DraftsPath()
	author := s.LoginAccount("first")
	other := s.LoginAccount("other")
	s.Get(path).AssertStatus(http.StatusUnauthorized).AssertNotContains(`name="_csrf"`)
	s.Post(path, apptest.Form{"revision": "0", "body": "Guest"}).AssertStatus(http.StatusUnauthorized)
	s.As(author).Get(routes.PostsPath()).AssertContains(`href="/drafts">My draft</a>`)
	first := s.Get(path).AssertStatus(http.StatusOK)
	first.AssertHeader("Cache-Control", "no-store")
	first.AssertContains(`action="/drafts"`)
	first.AssertNotContains(`action="/posts"`)
	first.AssertContains(`name="revision" value="0"`)
	s.Post(path, apptest.Form{"revision": "0", "body": "Forged", "_csrf": "wrong"}).AssertStatus(http.StatusForbidden)
	const body = "\nAn opening line\n</textarea><script>\n"
	s.Post(path, apptest.Form{
		"revision": "0", "body": body, "author_id": other.ID, "publish": "1", "_csrf": first.FormToken(),
	}).AssertRedirect(path)
	s.Post(routes.SignOutsPath(), nil).AssertRedirect("/")
	s.Get(path).AssertStatus(http.StatusUnauthorized).AssertNotContains("An opening line")
	s.Get(routes.PostsPath()).AssertContains("No posts yet.")
	s.As(other).Get(path + "?author_id=" + author.ID).AssertNotContains("An opening line")
	s.Post(path, apptest.Form{"revision": "0", "title": "Other draft", "author_id": author.ID}).AssertRedirect(path)
	s.Post(path, apptest.Form{"revision": "1", "title": "Other edit", "author_id": author.ID}).AssertRedirect(path)
	s.Get(path).AssertContains("Other edit")
	page := s.As(author).Get(path)
	page.AssertContains(`name="revision" value="1"`)
	page.AssertContains("\n\nAn opening line\n&lt;/textarea&gt;&lt;script&gt;\n</textarea>")
	page.AssertNotContains("Other edit")
	s.Get(routes.PostsPath()).AssertContains("No posts yet.")
	draft, err := models.Drafts().ForAuthor(s, author.ID)
	if err != nil || draft.Body != body || draft.AuthorID != author.ID {
		t.Fatalf("draft did not survive switching authors: %v", err)
	}
}

func TestDraftConflict(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	path := routes.DraftsPath()
	s.As(s.LoginAccount("first"))
	s.Post(path, apptest.Form{"revision": "0", "title": "First"}).AssertRedirect(path)
	late := s.Post(path, apptest.Form{"revision": "0", "body": "Late"}).AssertStatus(http.StatusConflict)
	late.AssertContains("First")
	late.AssertContains("Late</textarea>")
	late.AssertContains(`name="revision" value="1"`)
	s.Post(path, apptest.Form{"revision": "1", "title": "West <hill>", "body": "Saved <body>"}).AssertRedirect(path)
	stale := s.Post(path, apptest.Form{"revision": "1", "title": "East <hill>", "body": "Attempt <body>"}).AssertStatus(http.StatusConflict)
	stale.AssertHeader("Cache-Control", "no-store")
	stale.AssertContains(`role="alert"`)
	stale.AssertContains("West &lt;hill&gt;")
	stale.AssertContains("Saved &lt;body&gt;")
	stale.AssertContains(`name="title" value="East &lt;hill&gt;"`)
	stale.AssertContains("Attempt &lt;body&gt;</textarea>")
	stale.AssertContains(`name="revision" value="2"`)
	s.Get(path).AssertNotContains("Attempt")
	s.Post(path, apptest.Form{"revision": "2", "title": "Both hills", "_csrf": stale.FormToken()}).AssertRedirect(path)
	s.Get(path).AssertContains("Both hills")
}

func TestDraftValidation(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	path := routes.DraftsPath()
	s.As(s.LoginAccount("first"))
	s.Post(path+"?revision=0", apptest.Form{"title": "Missing"}).AssertStatus(http.StatusBadRequest)
	for _, revision := range []any{"", "1.2", "+0", "-0", "-1", "9223372036854775807", "9223372036854775808", []string{"0", "0"}, apptest.File("testdata/notes.txt")} {
		s.Post(path, apptest.Form{"revision": revision, "title": "Wrong"}).AssertStatus(http.StatusBadRequest).AssertNotContains("Wrong")
	}
	s.Post(path, apptest.Form{"revision": "0", "body": " \n"}).AssertStatus(http.StatusUnprocessableEntity)
	s.Post(path, apptest.Form{"revision": "0", "title": "First"}).AssertRedirect(path)
	for _, form := range []apptest.Form{
		{"revision": "0", "title": "Bad\xff", "body": "Keep"},
		{"revision": "0", "title": "Keep", "body": "Bad\x00"},
	} {
		page := s.Post(path, form).AssertStatus(http.StatusUnprocessableEntity)
		page.AssertHeader("Cache-Control", "no-store")
		page.AssertContains(`role="alert"`)
		page.AssertContains("Keep")
		page.AssertNotContains("Bad")
		page.AssertContains(`name="revision" value="0"`)
	}
	s.Get(path).AssertContains("First")
}

func TestDraftConflictWithoutSavedCopy(t *testing.T) {
	t.Parallel()
	for _, revision := range []string{"0", "3"} {
		t.Run("revision_"+revision, func(t *testing.T) {
			s := apptest.New(t)
			path := routes.DraftsPath()
			author := s.LoginAccount("first")
			s.As(author)
			if revision != "0" {
				// A newer app cleared the saved copy and advanced its revision.
				if _, err := s.DB().ExecContext(s, "INSERT INTO drafts (author_id, title, body, revision) VALUES ($1, '', '', 3)", author.ID); err != nil {
					t.Fatal(err)
				}
			}
			edits := apptest.Form{"revision": "2", "title": "Late title", "body": "Keep my edits"}
			page := s.Post(path, edits).AssertStatus(http.StatusConflict)
			page.AssertNotContains("Last saved draft")
			page.AssertContains("There’s no saved draft")
			page.AssertNotContains("published")
			page.AssertContains(`name="title" value="Late title"`)
			page.AssertContains("Keep my edits</textarea>")
			page.AssertContains(`name="revision" value="` + revision + `"`)
			s.Get(path).AssertNotContains("Keep my edits")
			edits["revision"], edits["_csrf"] = revision, page.FormToken()
			s.Post(path, edits).AssertRedirect(path)
			s.Get(path).AssertContains("Keep my edits")
		})
	}
}

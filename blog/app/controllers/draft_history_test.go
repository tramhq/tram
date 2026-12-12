package controllers_test

import (
	"net/http"
	"testing"

	"example.com/blog/apptest"
	"example.com/blog/routes"
)

func TestDraftAfterSwitchingAccounts(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	first, second := s.LoginAccount("first"), s.LoginAccount("other")
	path := routes.DraftsPath()
	s.As(first).Get(routes.PostsPath()).AssertContains(`href="` + path + `"`)
	s.Post(path, apptest.Form{"title": "First", "body": "Private A", "revision": "0"}).AssertRedirect(path)
	old := s.Get(path)
	old.AssertContains("Private A")
	unsent := apptest.Form{"_csrf": old.FormToken(), "title": "First edit", "body": "Unsent A", "revision": "1"}
	s.Post(routes.SignOutsPath(), nil).AssertRedirect("/")
	s.Post(path, unsent).AssertStatus(http.StatusUnauthorized).AssertNotContains("Unsent A")

	// Both accounts now have the same revision. Only the session token
	// distinguishes the original tab from the new author's form.
	s.As(second).Post(path, apptest.Form{"title": "Second", "body": "Private B", "revision": "0", "author_id": first.ID}).AssertRedirect(path)
	denied := s.Post(path, unsent).AssertStatus(http.StatusForbidden)
	denied.AssertNotContains("Private B")
	denied.AssertNotContains("Unsent A")
	s.Get(path).AssertContains("Private B")
	s.As(first).Get(path).AssertContains("Private A")
	s.Post(path, unsent).AssertStatus(http.StatusForbidden)
	s.AssertNoJobEnqueued()
	s.AssertNoEmailEnqueued()
}

func TestDraftValidationDoesNotAdvanceAStaleTab(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	s.As(s.LoginAccount("first"))
	path := routes.DraftsPath()
	s.Post(path, apptest.Form{"title": "Saved", "body": "Current", "revision": "0"}).AssertRedirect(path)
	stale := s.Post(path, apptest.Form{"title": " ", "body": " ", "revision": "0"}).AssertStatus(http.StatusUnprocessableEntity)
	stale.AssertHeader("Cache-Control", "no-store")
	stale.AssertContains(`name="revision" value="0"`)
	conflict := s.Post(path, apptest.Form{"title": "Corrected", "body": "Attempted", "revision": "0", "_csrf": stale.FormToken()}).AssertStatus(http.StatusConflict)
	conflict.AssertHeader("Cache-Control", "no-store")
	conflict.AssertContains("Current")
	conflict.AssertContains("Attempted")
	s.Get(path).AssertContains("Current")
}

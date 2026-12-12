package controllers_test

import (
	"net/http"
	"testing"

	"example.com/blog/apptest"
	"example.com/blog/routes"
)

func TestPublicPostNotice(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	const notice = "<p>Anyone can read your post and download its text and attached file.</p>"

	guest := s.Get(routes.PostsPath())
	guest.AssertContains("Sign in")
	guest.AssertContains(notice)

	author := s.As(s.LoginAccount("first")).Get(routes.PostsPath())
	author.AssertContains("Publish post")
	author.AssertContains(notice)
}

func TestGuestCannotPublish(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	s.Get(routes.PostsPath()).AssertContains(`href="` + routes.SessionsPath() + `"`)
	s.Post(routes.PostsPath(), apptest.Form{
		"title": "A guest post", "body": "Hello", "author_id": "someone-else",
	}).AssertStatus(http.StatusUnauthorized)
	s.Get(routes.PostsPath()).AssertContains("No posts yet.")
}

func TestSignOut(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	author := s.LoginAccount("first")
	page := s.As(author).Get(routes.PostsPath())
	page.AssertContains(author.Email)
	page.AssertContains(`action="` + routes.SignOutsPath() + `"`)
	page.AssertContains(`name="_csrf"`)

	s.Post(routes.SignOutsPath(), apptest.Form{"_csrf": "wrong"}).AssertStatus(http.StatusForbidden)
	s.Get(routes.PostsPath()).AssertContains(author.Email)
	s.Post(routes.PostsPath(), apptest.Form{
		"title": "Forged post", "body": "Hello", "_csrf": "wrong",
	}).AssertStatus(http.StatusForbidden)
	s.Get(routes.PostsPath()).AssertContains("No posts yet.")

	s.Post(routes.SignOutsPath(), apptest.Form{}).AssertRedirect("/")
	s.Get(routes.PostsPath()).AssertContains(`href="` + routes.SessionsPath() + `"`)
	s.Post(routes.PostsPath(), apptest.Form{
		"title": "Signed out", "body": "Hello", "author_id": author.ID,
	}).AssertStatus(http.StatusUnauthorized)
	s.Get(routes.PostsPath()).AssertContains("No posts yet.")
}

func TestAuthorAfterPasswordReset(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	author := s.LoginAccount("first")
	password := resetPassword(t, s.As(author), author)
	s.Get(routes.PostsPath()).AssertContains(`href="` + routes.SessionsPath() + `"`)
	s.Post(routes.SessionsPath(), apptest.Form{
		"_csrf": s.Get(routes.SessionsPath()).FormToken(),
		"email": author.Email, "password": password,
	}).AssertRedirect("/")
	s.Get(routes.PostsPath()).AssertContains(author.Email)
}

func TestSwitchAuthors(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	first := s.LoginAccount("first")
	other := s.LoginAccount("other")
	s.As(first).Get(routes.PostsPath()).AssertContains(first.Email)
	page := s.As(other).Get(routes.PostsPath())
	page.AssertContains(other.Email)
	page.AssertNotContains(first.Email)
	s.Post(routes.SignOutsPath(), nil).AssertRedirect("/")
	s.As(first).Get(routes.PostsPath()).AssertContains(first.Email)
}

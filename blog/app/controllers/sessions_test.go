package controllers_test

import (
	"net/http"
	"testing"

	"example.com/blog/apptest"
	"example.com/blog/routes"
)

func TestSignInForm(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	form := s.Get(routes.SessionsPath())
	form.AssertContains(`action="` + routes.SessionsPath() + `"`)
	form.AssertContains(`name="email"`)
	form.AssertContains(`type="password" name="password"`)
	form.AssertContains(`name="_csrf"`)
	form.AssertNotContains(`action="` + routes.SignOutsPath() + `"`)
	s.Post(routes.SessionsPath(), apptest.Form{}).AssertStatus(http.StatusForbidden)
}

func TestSessionControls(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	account := s.LoginAccount("first")
	page := s.As(account).Get(routes.SessionsPath())
	page.AssertContains("Signed in as " + account.Email)
	page.AssertContains(`action="` + routes.SignOutsPath() + `"`)
	// The sign-in token must not authorize sign-out.
	s.Post(routes.SignOutsPath(), apptest.Form{"_csrf": page.FormToken()}).AssertStatus(http.StatusForbidden)
	s.Get(routes.SessionsPath()).AssertContains(account.Email)
	s.Post(routes.SignOutsPath(), nil).AssertRedirect("/")
	s.Get(routes.SessionsPath()).AssertNotContains(account.Email)
	s.Post(routes.SignOutsPath(), nil).AssertStatus(http.StatusUnauthorized)
}

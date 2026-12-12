package apptest_test

import (
	"net/http"
	"testing"

	"example.com/blog/apptest"
	"example.com/blog/routes"
)

func TestSwitchAccounts(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	first := s.LoginAccount("first")
	other := s.LoginAccount("other")
	if first.ID == other.ID || first != s.LoginAccount("first") {
		t.Fatal("each fixture name should identify one account in this session")
	}
	s.As(first).Get(routes.SessionsPath()).AssertContains(first.Email)
	s.As(other).Get(routes.SessionsPath()).AssertContains(other.Email)
	s.Post(routes.SignOutsPath(), apptest.Form{"_csrf": ""}).AssertStatus(http.StatusForbidden)
	s.Post(routes.SignOutsPath(), nil).AssertRedirect("/")
	s.Get(routes.SessionsPath()).AssertStatus(http.StatusOK)
	s.Post(routes.SessionsPath(), nil).AssertStatus(http.StatusForbidden)
	s.As(first).Get(routes.SessionsPath()).AssertContains(first.Email)
}

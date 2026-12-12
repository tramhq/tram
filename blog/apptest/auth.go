package apptest

import (
	"example.com/blog/routes"
	"github.com/tramhq/tram/apptest/authtest"
	"github.com/tramhq/tram/auth"
)

// LoginAccount returns a named account for signing in with As.
func (s *Session) LoginAccount(name string) auth.Account {
	s.fixtures.t.Helper()
	emails := map[string]string{
		"first": "first@example.test",
		"other": "other@example.test",
	}
	email, ok := emails[name]
	if !ok {
		s.fixtures.t.Fatalf("unknown login account %q", name)
	}
	return authtest.Account(s.Session, email)
}

// As signs this browser in through the app's own form and controller.
func (s *Session) As(account auth.Account) *Session {
	s.fixtures.t.Helper()
	authtest.SignIn(s.Session, account, routes.SessionsPath()).AssertRedirect("/")
	return s
}

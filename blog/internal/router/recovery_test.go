package router_test

import (
	"crypto/rand"
	"net/http"
	"strings"
	"testing"

	"example.com/blog/apptest"
	"example.com/blog/routes"
	"github.com/tramhq/tram/apptest/authtest"
)

func TestExpiredFormKeepsResetCodeUsable(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	author := s.LoginAccount("first")
	s.Post(routes.PasswordsPath(), apptest.Form{
		"email": author.Email, "_csrf": s.Get(routes.PasswordsPath()).FormToken(),
	}).AssertRedirect(routes.PasswordResetsPath())
	messages := s.Emails()
	if len(messages) != 1 {
		t.Fatal("expected one email")
	}
	code, _, ok := strings.Cut(messages[0].Text, "\n")
	if !ok || code == "" {
		t.Fatal("expected a reset code on the first line")
	}
	password := rand.Text()
	path := routes.PasswordResetsPath()
	form := apptest.Form{
		"_csrf": s.Get(path).FormToken(), "code": code,
		"password": password, "confirmation": password,
	}

	// The session may have started several minutes before the code was sent.
	authtest.ExpireSessions(t, s.Session)
	page := s.Post(path, form).AssertStatus(http.StatusForbidden)
	page.AssertContains("same code")
	page.AssertContains(`action="` + path + `"`)
	page.AssertNotContains(code)
	page.AssertNotContains(password)
	if len(s.Emails()) != 1 {
		t.Fatal("retry sent another message")
	}
	token := page.FormToken()
	if token == "" || token == form["_csrf"] {
		t.Fatal("expected a renewed form")
	}
	form["_csrf"] = token
	s.Post(path, form).AssertRedirect(routes.SessionsPath())
}

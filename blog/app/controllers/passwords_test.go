package controllers_test

import (
	"crypto/rand"
	"net/http"
	"strings"
	"testing"

	"example.com/blog/app/mailers"
	"example.com/blog/apptest"
	"example.com/blog/routes"
	"github.com/tramhq/tram/auth"
)

func TestForgotPassword(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	account := s.LoginAccount("first")
	password := resetPassword(t, s, account)

	const notice = "Password changed. Sign in with your new password."
	signIn := s.Get(routes.SessionsPath())
	signIn.AssertContains(notice)
	signIn.AssertNotContains(account.Email)
	s.Get(routes.SessionsPath()).AssertNotContains(notice)
	s.Post(routes.SessionsPath(), apptest.Form{
		"_csrf": signIn.FormToken(),
		"email": account.Email, "password": password,
	}).AssertRedirect("/")
	s.Get(routes.SessionsPath()).AssertContains(account.Email)
}

func resetPassword(t *testing.T, s *apptest.Session, account auth.Account) string {
	t.Helper()
	signIn := s.Get(routes.SessionsPath())
	signIn.AssertContains("Forgot password?")
	signIn.AssertContains(`href="` + routes.PasswordsPath() + `"`)

	request := s.Get(routes.PasswordsPath())
	request.AssertContains(`action="` + routes.PasswordsPath() + `"`)
	request.AssertContains(`name="email"`)
	request.AssertContains("same browser")
	s.Post(routes.PasswordsPath(), apptest.Form{
		"email": account.Email, "_csrf": request.FormToken(),
	}).AssertRedirect(routes.PasswordResetsPath())

	messages := s.Emails()
	if len(messages) != 1 {
		t.Fatal("expected one reset email")
	}
	code, _, ok := strings.Cut(messages[0].Text, "\n")
	if !ok || code == "" {
		t.Fatal("expected a reset code on the first line")
	}
	s.AssertEmailEnqueued(mailers.PasswordReset(account, code))

	reset := s.Get(routes.PasswordResetsPath())
	reset.AssertContains(`action="` + routes.PasswordResetsPath() + `"`)
	reset.AssertContains(`name="code"`)
	reset.AssertContains("newest code")
	reset.AssertContains("browser where you requested it")
	reset.AssertContains(`type="password" name="password"`)
	reset.AssertContains(`type="password" name="confirmation"`)
	reset.AssertContains(`href="` + routes.PasswordsPath() + `"`)
	password := rand.Text()
	form := apptest.Form{
		"_csrf": reset.FormToken(), "code": code,
		"password": password, "confirmation": rand.Text(),
	}
	s.Post(routes.PasswordResetsPath(), form).AssertStatus(http.StatusUnprocessableEntity)
	form["confirmation"] = password
	s.Post(routes.PasswordResetsPath(), form).AssertRedirect(routes.SessionsPath())
	messages = s.Emails()
	if len(messages) != 2 || messages[1] != mailers.PasswordChanged(account) {
		t.Fatal("expected a password change notice")
	}
	return password
}

func TestUnknownAddressGetsResetInstructions(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	s.Post(routes.PasswordsPath(), apptest.Form{
		"_csrf": s.Get(routes.PasswordsPath()).FormToken(),
		"email": "unknown@example.test",
	}).AssertRedirect(routes.PasswordResetsPath())
	s.Get(routes.PasswordResetsPath()).AssertContains("If the address matches an account")
	s.AssertNoEmailEnqueued()
}

func TestRecoveryFormsRequireToken(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	account := s.LoginAccount("first")
	s.Get(routes.PasswordsPath()).AssertStatus(http.StatusOK)
	s.Post(routes.PasswordsPath(), apptest.Form{"email": account.Email}).AssertStatus(http.StatusForbidden)
	s.Get(routes.PasswordResetsPath()).AssertStatus(http.StatusOK)
	s.Post(routes.PasswordResetsPath(), apptest.Form{"_csrf": "wrong"}).AssertStatus(http.StatusForbidden)
	s.AssertNoEmailEnqueued()
}

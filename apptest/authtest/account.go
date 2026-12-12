// Package authtest signs fixture accounts in through the app's own routes.
package authtest

import (
	"crypto/rand"
	"errors"
	"strings"

	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/apptest"
	"github.com/tramhq/tram/auth"
)

// Keep passwords private to the session, separate from the account app tests use.
type password string

// Account returns one account per email in this session.
func Account(s *apptest.Session, email string) auth.Account {
	email = strings.ToLower(strings.TrimSpace(email))
	return apptest.Fixture(s, email, func() (auth.Account, error) {
		secret := rand.Text()
		account, err := auth.Create(s, email, secret, false)
		if err != nil {
			return auth.Account{}, err
		}
		apptest.Fixture(s, account.ID, func() (password, error) {
			return password(secret), nil
		})
		return account, nil
	})
}

// SignIn submits the real sign-in form and enables session tokens for later posts.
// The caller can assert the app's redirect on the returned response.
func SignIn(s *apptest.Session, account auth.Account, path string) apptest.Response {
	secret := apptest.Fixture(s, account.ID, func() (password, error) {
		return "", errors.New("sign-in needs an account fixture from this session")
	})
	token := s.Get(path).FormToken()
	response := s.Post(path, apptest.Form{
		"email": account.Email, "password": string(secret), "_csrf": token,
	})
	s.UseFormToken(func(ctx *app.Context) (string, error) {
		current, err := auth.Current(ctx)
		return current.FormToken, err
	})
	return response
}

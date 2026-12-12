package auth

import (
	"crypto/rand"
	"net/http"
	"net/url"
	"testing"

	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/internal/serve"
)

func signedInAuthor(t *testing.T) (command, Account, string, *http.Cookie) {
	t.Helper()
	t.Setenv(serve.DevMarkerEnv, "")
	ctx := installed(t)
	password := rand.Text()
	author, err := Create(ctx, email, password, false)
	if err != nil {
		t.Fatal(err)
	}
	initial := loginForm(t, ctx, nil)
	return ctx, author, password, run(t, ctx, initial.cookie, initial.form, 200, func(c *app.Context) error {
		return SignIn(c, email, password)
	})
}

type signInForm struct {
	cookie *http.Cookie
	form   url.Values
}

func loginForm(t *testing.T, ctx command, cookie *http.Cookie) signInForm {
	t.Helper()
	var token string
	issued := run(t, ctx, cookie, nil, 200, func(c *app.Context) error {
		var err error
		token, err = LoginToken(c)
		return err
	})
	if cookie == nil {
		cookie = issued
	}
	return signInForm{cookie, url.Values{"_csrf": {token}}}
}

func TestReapplySchemaWithSignedInAuthor(t *testing.T) {
	ctx, author, password, cookie := signedInAuthor(t)
	var before Session
	run(t, ctx, cookie, nil, 200, func(c *app.Context) error {
		var err error
		before, err = Require(c)
		return err
	})

	// Return to the v1 schema before adding recovery to a live app.
	for _, q := range []string{
		"DROP TABLE _tram_auth_resets",
		"DELETE FROM tram_migrations WHERE version='tram:auth:v2'",
		"CREATE TABLE _tram_auth_resets (id TEXT)",
	} {
		if _, err := ctx.DB().ExecContext(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := Schema(ctx, ctx.database); err == nil {
		t.Fatal("adopted an app table during upgrade")
	}
	if _, err := ctx.DB().ExecContext(ctx, "DROP TABLE _tram_auth_resets"); err != nil {
		t.Fatal(err)
	}
	if _, err := Schema(ctx, ctx.database); err != nil {
		t.Fatal(err)
	}

	// A form opened before migration still belongs to the same account.
	run(t, ctx, cookie, url.Values{"_csrf": {before.FormToken}}, 200, func(c *app.Context) error {
		current, err := Require(c)
		if err == nil && (current.ID != author.ID || current.Email != author.Email) {
			t.Fatal("migration changed the signed-in account")
		}
		return err
	})
	// A fresh browser can still use the original password.
	fresh := loginForm(t, ctx, nil)
	run(t, ctx, fresh.cookie, fresh.form, 200, func(c *app.Context) error {
		return SignIn(c, email, password)
	})
}

func TestSessionInsertionFailurePreservesPreviousLogin(t *testing.T) {
	ctx, author, password, cookie := signedInAuthor(t)
	original := loginForm(t, ctx, cookie)

	// Force the replacement INSERT to fail after the previous session's DELETE.
	// A second browser holds a session outside the transaction.
	other, err := Create(ctx, "other@example.test", password, false)
	if err != nil {
		t.Fatal(err)
	}
	switchAuthor := func(c *app.Context) error { return SignIn(c, other.Email, password) }
	fresh := loginForm(t, ctx, nil)
	run(t, ctx, fresh.cookie, fresh.form, 200, switchAuthor)
	if _, err := ctx.DB().ExecContext(ctx, "CREATE UNIQUE INDEX only_one_session ON _tram_auth_sessions (account_id)"); err != nil {
		t.Fatal(err)
	}
	if run(t, ctx, cookie, original.form, 500, switchAuthor) != nil {
		t.Fatal("failed transaction changed the browser cookie")
	}
	run(t, ctx, cookie, nil, 200, func(c *app.Context) error {
		current, err := Require(c)
		if err == nil && current.ID != author.ID {
			t.Fatal("failed transaction changed the signed-in author")
		}
		return err
	})
	if _, err := ctx.DB().ExecContext(ctx, "DROP INDEX only_one_session"); err != nil {
		t.Fatal(err)
	}
	run(t, ctx, cookie, original.form, 200, switchAuthor)
}

func TestPendingResetSurvivesReapplyingSchema(t *testing.T) {
	ctx, author, old, session := resetDB(t)
	// Start with an author and session on v1. Redeploy once after
	// issuing a code but before the author returns from their inbox.
	execReset(t, ctx, "DROP TABLE _tram_auth_resets")
	execReset(t, ctx, "DELETE FROM tram_migrations WHERE version='tram:auth:v2'")
	if _, err := Schema(ctx, ctx.database); err != nil {
		t.Fatal(err)
	}
	b := resetBrowser{command: ctx, signInForm: loginForm(t, ctx, nil)}
	b.requestCode(t, author.Email)
	code := message(t, ctx, author.Email, 1)
	if _, err := Schema(ctx, ctx.database); err != nil {
		t.Fatal(err)
	}

	check := func(c *app.Context) error { _, err := Require(c); return err }
	run(t, ctx, session, nil, 200, check)
	// Pause a second browser's login after verification. A real reset
	// must invalidate this proof as well as the existing session.
	f := loginForm(t, ctx, nil)
	proof, err := verify(ctx, author.Email, old, false, 100)
	if err != nil {
		t.Fatal(err)
	}
	next := rand.Text()
	if status := b.reset(code, next, next); status != 200 {
		t.Fatalf("redeeming a pending code after redeploy: %d", status)
	}
	run(t, ctx, session, nil, 401, check)
	if run(t, ctx, f.cookie, f.form, 422, func(c *app.Context) error {
		return request(c).signIn(c, proof)
	}) != nil {
		t.Fatal("issued a session for a password verified before recovery")
	}
	run(t, ctx, f.cookie, f.form, 200, func(c *app.Context) error {
		return SignIn(c, author.Email, next)
	})
}

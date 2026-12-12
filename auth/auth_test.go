package auth

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/internal/serve"
	"github.com/tramhq/tram/internal/testdb"
)

func database(t *testing.T) command {
	t.Helper()
	d, err := db.Open(t.Context(), testdb.URL(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := d.Close(); err != nil {
			t.Error(err)
		}
	})
	if err := db.Apply(t.Context(), d); err != nil {
		t.Fatal(err)
	}
	return command{t.Context(), d}
}

func installed(t *testing.T) command {
	t.Helper()
	ctx := database(t)
	if _, err := Schema(ctx, ctx.database); err != nil {
		t.Fatal(err)
	}
	return ctx
}

func TestSchemaOwnership(t *testing.T) {
	ctx := database(t)
	if _, err := ctx.DB().ExecContext(ctx, "CREATE TABLE _tram_auth_sessions (id TEXT)"); err != nil {
		t.Fatal(err)
	}
	if _, err := Schema(ctx, ctx.database); err == nil {
		t.Fatal("adopted existing table")
	}
	if _, err := ctx.DB().ExecContext(ctx, "DROP TABLE _tram_auth_sessions"); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if names, err := Schema(ctx, ctx.database); err != nil || len(names) != 3 {
			t.Fatalf("retry migration: %v %v", names, err)
		}
	}
	if _, err := ctx.DB().ExecContext(ctx, "DROP TABLE _tram_auth_sessions"); err != nil {
		t.Fatal(err)
	}
	if _, err := Schema(ctx, ctx.database); err == nil {
		t.Fatal("marker hid missing table")
	}
}

const email = "author@example.com"

func TestProvisionAndThrottle(t *testing.T) {
	ctx := installed(t)
	for _, password := range []string{strings.Repeat("文", 14), strings.Repeat("a", 1025), rand.Text() + "\x00"} {
		if _, err := Create(ctx, email, password, false); err == nil || strings.Contains(err.Error(), password) {
			t.Fatal("accepted or disclosed invalid password")
		}
	}
	password := " " + rand.Text() + " "
	account, err := Create(ctx, " Author@EXAMPLE.com ", password, false)
	if err != nil || account.ID == "" || account.Email != email {
		t.Fatalf("create: %v", err)
	}
	if _, err := Create(ctx, email, rand.Text(), false); err == nil {
		t.Fatal("overwrote account")
	}
	dev, err := Create(ctx, email, password, true)
	if err != nil || dev.ID == account.ID {
		t.Fatalf("separate dev account: %v", err)
	}
	var salt, verifier, devSalt, devVerifier []byte
	err = ctx.DB().QueryRowContext(ctx, `SELECT a.salt, a.verifier, b.salt, b.verifier FROM _tram_auth_accounts a,
		_tram_auth_accounts b WHERE a.id = $1 AND b.id = $2`, account.ID, dev.ID).Scan(&salt, &verifier, &devSalt, &devVerifier)
	if err != nil || len(salt) != 16 || len(verifier) != 32 || bytes.Equal(salt, devSalt) || bytes.Equal(verifier, devVerifier) || string(verifier) == password {
		t.Fatalf("password storage: %v", err)
	}
	if _, err := verify(ctx, "unknown@example.com", password, false, 100); !errors.Is(err, badCredentials) {
		t.Fatalf("unknown: %v", err)
	}
	for range 5 {
		if _, err := verify(ctx, email, strings.TrimSpace(password), false, 100); !errors.Is(err, badCredentials) {
			t.Fatalf("wrong: %v", err)
		}
	}
	if _, err := verify(ctx, email, password, false, 159); !errors.Is(err, badCredentials) {
		t.Fatalf("not throttled: %v", err)
	}
	if proof, err := verify(ctx, email, password, true, 159); err != nil || proof.id != dev.ID {
		t.Fatalf("throttled other mode: %v", err)
	}
	if proof, err := verify(ctx, email, password, false, 160); err != nil || proof.id != account.ID {
		t.Fatalf("retry after minute: %v", err)
	}
}

// Drive the real app error mapper and request parsing without importing
// apptest, which can itself depend on auth.
func run(t *testing.T, ctx command, cookie *http.Cookie, form url.Values, want int, action func(*app.Context) error) *http.Cookie {
	t.Helper()
	method := http.MethodGet
	if form != nil {
		method = http.MethodPost
	}
	r := httptest.NewRequestWithContext(ctx, method, "https://blog.example/", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if cookie != nil {
		r.AddCookie(cookie)
	}
	w := httptest.NewRecorder()
	router := app.NewRouter(ctx.database)
	router.Handle(method+" /", action)
	router.ServeHTTP(w, r)
	if w.Code != want || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("HTTP %d, cache %q, want %d with no-store", w.Code, w.Header().Get("Cache-Control"), want)
	}
	cookies := w.Result().Cookies()
	if len(cookies) == 0 {
		return nil
	}
	if len(cookies) != 1 || !cookies[0].HttpOnly || !cookies[0].Secure || cookies[0].SameSite != http.SameSiteLaxMode || cookies[0].Domain != "" || cookies[0].Path != "/" || !strings.HasPrefix(cookies[0].Name, "__Host-") {
		t.Fatal("unsafe cookie")
	}
	return cookies[0]
}

func TestSessionLifecycle(t *testing.T) {
	t.Setenv(serve.DevMarkerEnv, "")
	ctx := installed(t)
	password := rand.Text()
	account, err := Create(ctx, email, password, false)
	if err != nil {
		t.Fatal(err)
	}
	var token string
	login := func(c *app.Context) error {
		var err error
		token, err = LoginToken(c)
		return err
	}
	submit := func(c *app.Context) error { return SignIn(c, email, password) }
	write := func(c *app.Context) error { _, err := Require(c); return err }
	anonymous := run(t, ctx, nil, nil, 200, login)
	if anonymous == nil || anonymous.MaxAge != 600 || token == "" || token == anonymous.Value {
		t.Fatal("invalid pre-session")
	}
	form := url.Values{"_csrf": {token}}
	run(t, ctx, anonymous, form, 401, write)
	run(t, ctx, anonymous, url.Values{}, 403, submit)
	run(t, ctx, anonymous, url.Values{"_csrf": {token, token}}, 403, submit)
	session := run(t, ctx, anonymous, form, 200, submit)
	if session == nil || session.Value == anonymous.Value || session.MaxAge != 28800 {
		t.Fatal("failed to rotate")
	}
	run(t, ctx, anonymous, form, 403, submit)
	run(t, ctx, session, form, 403, write)
	var digest []byte
	sum := sha256.Sum256([]byte(session.Value))
	if err := ctx.DB().QueryRowContext(ctx, "SELECT digest FROM _tram_auth_sessions").Scan(&digest); err != nil || !bytes.Equal(sum[:], digest) {
		t.Fatalf("did not store only hashed token: %v", err)
	}
	var current Session
	read := func(c *app.Context) error {
		var err error
		current, err = Current(c)
		return err
	}
	run(t, ctx, session, nil, 200, read)
	if current.ID != account.ID || current.Email != email || current.FormToken == "" || current.FormToken == session.Value {
		t.Fatal("wrong session")
	}
	valid := url.Values{"_csrf": {current.FormToken}}
	if run(t, ctx, session, nil, 200, login) != nil || token == current.FormToken {
		t.Fatal("GET login replaced session or reused write token")
	}
	run(t, ctx, session, valid, 403, submit)
	run(t, ctx, session, valid, 200, write)
	run(t, ctx, session, url.Values{}, 403, SignOut)
	t.Setenv(serve.DevMarkerEnv, "dev")
	relabeled := *session
	relabeled.Name = "__Host-tram_dev_session"
	run(t, ctx, &relabeled, valid, 401, write)
	devAnon := run(t, ctx, nil, nil, 200, login)
	run(t, ctx, devAnon, url.Values{"_csrf": {token}}, 422, submit)
	t.Setenv(serve.DevMarkerEnv, "")
	cleared := run(t, ctx, session, valid, 200, SignOut)
	if cleared == nil || cleared.MaxAge >= 0 || cleared.Value != "" {
		t.Fatal("no cookie deletion")
	}
	run(t, ctx, session, valid, 401, write)
	anonymous = run(t, ctx, nil, nil, 200, login)
	session = run(t, ctx, anonymous, url.Values{"_csrf": {token}}, 200, submit)
	if _, err := ctx.DB().ExecContext(ctx, "UPDATE _tram_auth_sessions SET expires_at=$1", time.Now().Unix()-1); err != nil {
		t.Fatal(err)
	}
	run(t, ctx, session, nil, 200, read)
	if current != (Session{}) {
		t.Fatal("expired session retained")
	}
	run(t, ctx, session, valid, 401, write)
}

func TestAddAccount(t *testing.T) {
	ctx := installed(t)
	provision := func(lines string) error {
		t.Helper()
		r, w, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		defer r.Close()
		if _, err := w.WriteString(lines); err != nil {
			t.Fatal(err)
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		return addAccount(ctx, true, r)
	}
	for _, lines := range []string{"", email + "\n", email + "\n" + strings.Repeat("a", 1025), "invalid\n" + rand.Text()} {
		if err := provision(lines); err == nil {
			t.Fatal("provisioned invalid input")
		}
	}
	for _, invalid := range []string{
		"privaté@example.test", "K@example.test", "author@bad_domain", "author@-bad.test",
		strings.Repeat("a", 65) + "@example.test", "author@" + strings.Repeat("a", 64) + ".test",
	} {
		if err := provision(invalid + "\n" + rand.Text()); err == nil {
			t.Error("provisioned an address that mail would reject")
		}
	}
	password := " " + rand.Text() + " "
	if err := provision(email + "\r\n" + password + "\r\n"); err != nil {
		t.Fatal(err)
	}
	if _, err := verify(ctx, email, password, true, 100); err != nil {
		t.Fatal(err)
	}
	if _, err := verify(ctx, email, password, false, 100); !errors.Is(err, badCredentials) {
		t.Fatal("accepted development credentials in deployment")
	}
}

func TestPasswordChangeDuringSignIn(t *testing.T) {
	t.Setenv(serve.DevMarkerEnv, "")
	ctx := installed(t)
	password := rand.Text()
	account, err := Create(ctx, email, password, false)
	if err != nil {
		t.Fatal(err)
	}
	var token string
	anonymous := run(t, ctx, nil, nil, 200, func(c *app.Context) error {
		var err error
		token, err = LoginToken(c)
		return err
	})
	form := url.Values{"_csrf": {token}}
	proof, err := verify(ctx, email, password, false, 100)
	if err != nil {
		t.Fatal(err)
	}

	// Another request changes the password after verification but before
	// the session transaction. Its throttle state must survive a stale login.
	replacement := rand.Text()
	var salt [16]byte
	rand.Read(salt[:])
	verifier, err := hash(ctx, replacement, salt[:])
	if err != nil {
		t.Fatal(err)
	}
	_, err = ctx.DB().ExecContext(ctx, `UPDATE _tram_auth_accounts SET salt=$1, verifier=$2,
		attempts=2, retry_at=200 WHERE id=$3`, salt[:], verifier, account.ID)
	if err != nil {
		t.Fatal(err)
	}
	cookie := run(t, ctx, anonymous, form, 422, func(c *app.Context) error {
		return request(c).signIn(c, proof)
	})
	if cookie != nil {
		t.Fatal("issued a cookie for the old password")
	}
	var attempts, retryAt, sessions int
	err = ctx.DB().QueryRowContext(ctx, `SELECT attempts, retry_at,
		(SELECT COUNT(*) FROM _tram_auth_sessions WHERE account_id=$1)
		FROM _tram_auth_accounts WHERE id=$1`, account.ID).Scan(&attempts, &retryAt, &sessions)
	if err != nil || attempts != 2 || retryAt != 200 || sessions != 0 {
		t.Fatalf("attempts=%d retry_at=%d sessions=%d err=%v", attempts, retryAt, sessions, err)
	}
	// The original login form can still be used with the new password.
	run(t, ctx, anonymous, form, 200, func(c *app.Context) error {
		return SignIn(c, email, replacement)
	})
}

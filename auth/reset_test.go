package auth

import (
	"bytes"
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/internal/serve"
	"github.com/tramhq/tram/mail"
)

type resetQueue struct{ fail bool }

func (q resetQueue) EnqueueMail(ctx context.Context, tx *sql.Tx, m mail.Message) error {
	_, err := tx.ExecContext(ctx, "INSERT INTO messages (recipient, body) VALUES ($1, $2)", m.To, m.Text)
	if err == nil && q.fail {
		return errors.New("queue unavailable")
	}
	return err
}

func resetDB(t *testing.T) (command, Account, string, *http.Cookie) {
	t.Helper()
	ctx, account, password, cookie := signedInAuthor(t)
	if _, err := ctx.DB().ExecContext(ctx, "CREATE TABLE messages (recipient TEXT, body TEXT)"); err != nil {
		t.Fatal(err)
	}
	return ctx, account, password, cookie
}

type resetBrowser struct {
	command
	signInForm
	binding *http.Cookie
	fail    bool
}

func (b resetBrowser) post(action func(*app.Context) error) *httptest.ResponseRecorder {
	req := httptest.NewRequestWithContext(b, http.MethodPost, "https://blog.example/", strings.NewReader(b.form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.AddCookie(b.cookie)
	if b.binding != nil {
		req.AddCookie(b.binding)
	}
	w := httptest.NewRecorder()
	router := app.NewRouter(b.database)
	router.Handle("POST /", action)
	app.WithMailQueue(router, resetQueue{b.fail}).ServeHTTP(w, req)
	return w
}

func (b *resetBrowser) requestCode(t *testing.T, address string) {
	t.Helper()
	w := b.post(func(c *app.Context) error {
		return RequestReset(c, address, func(a Account, code string) mail.Message {
			return mail.Message{From: "sender@example.com", To: a.Email, Subject: "reset", Text: code}
		})
	})
	cookies := w.Result().Cookies()
	if w.Code != 200 || w.Header().Get("Cache-Control") != "no-store" || len(cookies) != 1 {
		t.Fatalf("reset request status=%d, cookies=%d", w.Code, len(cookies))
	}
	b.binding = cookies[0]
	if !b.binding.HttpOnly || !b.binding.Secure || b.binding.MaxAge != 600 || !strings.HasPrefix(b.binding.Name, "__Host-") {
		t.Fatal("unsafe binding")
	}
}

func (b resetBrowser) reset(code, password, confirmation string) int {
	return b.resetResponse(code, password, confirmation).Code
}

func (b resetBrowser) resetResponse(code, password, confirmation string) *httptest.ResponseRecorder {
	return b.post(func(c *app.Context) error {
		return ResetPassword(c, code, password, confirmation, func(a Account) mail.Message {
			return mail.Message{From: "sender@example.com", To: a.Email, Subject: "confirmation", Text: "changed"}
		})
	})
}

func message(t *testing.T, ctx command, recipient string, count int) string {
	t.Helper()
	var body string
	var n int
	err := ctx.DB().QueryRowContext(ctx, "SELECT count(*), COALESCE(MAX(body),'') FROM messages WHERE recipient=$1", recipient).Scan(&n, &body)
	if err != nil || n != count {
		t.Fatalf("messages=%d want %d: %v", n, count, err)
	}
	return body
}

func TestResetTransactions(t *testing.T) {
	ctx, account, old, session := resetDB(t)
	b := resetBrowser{command: ctx, signInForm: loginForm(t, ctx, nil)}
	b.requestCode(t, "unknown@example.com")
	b.fail = true
	b.requestCode(t, email)
	message(t, ctx, email, 0)
	b.fail = false
	b.requestCode(t, " AUTHOR@EXAMPLE.COM ")
	code := message(t, ctx, email, 1)
	next := rand.Text()
	b.fail = true
	if status := b.reset(code, next, next); status != 500 {
		t.Fatalf("failed confirmation: %d", status)
	}
	message(t, ctx, email, 1)
	if _, err := verify(ctx, account.Email, old, false, 100); err != nil {
		t.Fatal(err)
	}
	check := func(c *app.Context) error { _, err := Require(c); return err }
	run(t, ctx, session, nil, 200, check)
	b.fail = false
	if status := b.reset(" \n"+code+" ", next, next); status != 200 {
		t.Fatalf("retry: %d", status)
	}
	message(t, ctx, email, 2)
	run(t, ctx, session, nil, 401, check)
	if _, err := verify(ctx, email, next, false, 100); err != nil {
		t.Fatal(err)
	}
	if _, err := verify(ctx, email, old, false, 100); !errors.Is(err, badCredentials) {
		t.Fatalf("old password: %v", err)
	}
}

func execReset(t *testing.T, ctx command, query string) {
	t.Helper()
	if _, err := ctx.DB().ExecContext(ctx, query); err != nil {
		t.Fatal(err)
	}
}

func TestResetFormRenewal(t *testing.T) {
	ctx, _, _, _ := resetDB(t)
	b := resetBrowser{command: ctx, signInForm: loginForm(t, ctx, nil)}
	b.requestCode(t, email)
	code := message(t, ctx, email, 1)
	next := rand.Text()
	execReset(t, ctx, "UPDATE _tram_auth_sessions SET expires_at=0 WHERE account_id IS NULL")
	if status := b.reset(code, next, next); status != 403 {
		t.Fatalf("expired form: %d", status)
	}
	b.signInForm = loginForm(t, ctx, nil)
	b.requestCode(t, email) // throttled, keep the original code valid
	message(t, ctx, email, 1)
	if status := b.reset(code, next, next); status != 200 {
		t.Fatalf("fresh login form: %d", status)
	}
}

func TestResetBrowserAndMode(t *testing.T) {
	ctx, _, _, _ := resetDB(t)
	b := resetBrowser{command: ctx, signInForm: loginForm(t, ctx, nil)}
	b.requestCode(t, email)
	code := message(t, ctx, email, 1)
	next := rand.Text()
	other := resetBrowser{command: ctx, signInForm: loginForm(t, ctx, nil)}
	other.requestCode(t, email)
	message(t, ctx, email, 1)
	if status := other.reset(code, next, next); status != 422 {
		t.Fatalf("another browser: %d", status)
	}

	t.Setenv(serve.DevMarkerEnv, "dev")
	if _, err := Create(ctx, email, rand.Text(), true); err != nil {
		t.Fatal(err)
	}
	dev := resetBrowser{command: ctx, signInForm: loginForm(t, ctx, nil)}
	dev.requestCode(t, email)
	message(t, ctx, email, 2)
	dev.binding.Value = b.binding.Value
	if status := dev.reset(code, next, next); status != 422 {
		t.Fatalf("relabeled cookie: %d", status)
	}

	t.Setenv(serve.DevMarkerEnv, "")
	for _, input := range []struct {
		code, password, confirmation string
		retry                        bool
	}{
		{rand.Text(), next, next, false},
		{code, "short", "short", true},
		{code, next, rand.Text(), true},
	} {
		w := b.resetResponse(input.code, input.password, input.confirmation)
		if w.Code != 422 || strings.Contains(w.Body.String(), "same code") != input.retry {
			t.Fatalf("bad input: status %d, expected retry hint %t", w.Code, input.retry)
		}
	}
	if status := b.reset(code, next, next); status != 200 {
		t.Fatalf("valid code: %d", status)
	}
}

func TestResetExpiredAndReplaced(t *testing.T) {
	ctx, _, _, _ := resetDB(t)
	b := resetBrowser{command: ctx, signInForm: loginForm(t, ctx, nil)}
	b.requestCode(t, email)
	code := message(t, ctx, email, 1)
	next := rand.Text()
	var digest []byte
	var expires int64
	err := ctx.DB().QueryRowContext(ctx, "SELECT digest, expires_at FROM _tram_auth_resets").Scan(&digest, &expires)
	if err != nil || !bytes.Equal(digest, resetDigest(b.binding.Value, code)) || expires-time.Now().Unix() < 590 || expires-time.Now().Unix() > 600 {
		t.Fatalf("incorrect proof or lifetime: %v", err)
	}
	execReset(t, ctx, "UPDATE _tram_auth_resets SET retry_at=0")
	execReset(t, ctx, "DELETE FROM messages")
	b.requestCode(t, email)
	if status := b.reset(code, next, next); status != 422 {
		t.Fatalf("replaced code: %d", status)
	}
	newCode := message(t, ctx, email, 1)
	execReset(t, ctx, "UPDATE _tram_auth_resets SET expires_at=0")
	if status := b.reset(newCode, next, next); status != 422 {
		t.Fatalf("expired code: %d", status)
	}
	message(t, ctx, email, 1)
}

func TestConcurrentReset(t *testing.T) {
	ctx, _, old, session := resetDB(t)
	other, err := Create(ctx, "reader@example.com", old, false)
	if err != nil {
		t.Fatal(err)
	}
	signIn := func(address string) *http.Cookie {
		f := loginForm(t, ctx, nil)
		return run(t, ctx, f.cookie, f.form, 200, func(c *app.Context) error { return SignIn(c, address, old) })
	}
	second := signIn(email)
	reader := signIn(other.Email)
	b := resetBrowser{command: ctx, signInForm: loginForm(t, ctx, reader)}
	b.requestCode(t, email)
	code := message(t, ctx, email, 1)
	passwords := []string{rand.Text(), rand.Text()}
	type result struct{ index, status int }
	results := make(chan result, 2)
	for i, p := range passwords {
		go func() { results <- result{i, b.reset(code, p, p)} }()
	}
	first, last := <-results, <-results
	if first.status != 200 {
		first, last = last, first
	}
	if first.status != 200 || last.status != 422 {
		t.Fatalf("simultaneous submissions: %d and %d", first.status, last.status)
	}
	if _, err := verify(ctx, email, passwords[first.index], false, 100); err != nil {
		t.Fatal(err)
	}
	if status := b.reset(code, old, old); status != 422 {
		t.Fatalf("reuse: %d", status)
	}
	message(t, ctx, email, 2)
	check := func(c *app.Context) error { _, err := Require(c); return err }
	run(t, ctx, session, nil, 401, check)
	run(t, ctx, second, nil, 401, check)
	run(t, ctx, reader, nil, 200, check)
}

func TestResetFormProtection(t *testing.T) {
	ctx, _, _, _ := resetDB(t)
	f := loginForm(t, ctx, nil)
	for _, action := range []func(*app.Context) error{
		func(c *app.Context) error { return RequestReset(c, email, nil) },
		func(c *app.Context) error { return ResetPassword(c, "", "", "", nil) },
	} {
		run(t, ctx, f.cookie, nil, 403, action)
		run(t, ctx, nil, f.form, 403, action)
		run(t, ctx, f.cookie, url.Values{}, 403, action)
		run(t, ctx, f.cookie, url.Values{"_csrf": {f.form.Get("_csrf"), f.form.Get("_csrf")}}, 403, action)
	}
}

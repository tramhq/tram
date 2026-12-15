package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/tramhq/tram/view"
)

func TestActionErrors(t *testing.T) {
	for _, test := range []struct {
		err  error
		want int
		body string
	}{
		{fmt.Errorf("login: %w", Unauthorized), 401, "Unauthorized"},
		{fmt.Errorf("form: %w", Forbidden), 403, "Forbidden"},
		{fmt.Errorf("lookup: %w", sql.ErrNoRows), 404, "404 page not found"},
		{fmt.Errorf("create: %w", Invalid("missing title")), 422, "missing title"},
		{errors.New("private database details"), 500, "Internal Server Error"},
	} {
		r := NewRouter(nil)
		r.Handle("GET /", func(*Context) error { return test.err })
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil))
		if w.Code != test.want || strings.TrimSpace(w.Body.String()) != test.body {
			t.Errorf("%v: got %d %q", test.err, w.Code, w.Body)
		}
	}
}

func captureActionLogs(t *testing.T) *strings.Builder {
	t.Helper()
	var output strings.Builder
	writer, flags := log.Writer(), log.Flags()
	t.Cleanup(func() {
		log.SetOutput(writer)
		log.SetFlags(flags)
	})
	log.SetOutput(&output)
	log.SetFlags(0)
	return &output
}

func TestActionErrorLogs(t *testing.T) {
	output := captureActionLogs(t)

	for _, test := range []struct {
		started bool
		err     error
		status  int
		body    string
		line    string
	}{
		{false, errors.New("private database details"), 500, "Internal Server Error\n", "controller error on \"GET /posts/{slug}\": HTTP 500\n"},
		{true, fmt.Errorf("private details: %w", sql.ErrNoRows), 202, "accepted", "controller error on \"GET /posts/{slug}\" after response started\n"},
		{false, fmt.Errorf("private details: %w", sql.ErrNoRows), 404, "404 page not found\n", ""},
	} {
		output.Reset()
		r := NewRouter(nil)
		r.Handle("GET /posts/{slug}", func(c *Context) error {
			if test.started {
				if err := c.TextStatus(test.status, test.body); err != nil {
					return err
				}
			}
			return test.err
		})
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/posts/private-title?q=private-query", nil))
		if w.Code != test.status || w.Body.String() != test.body {
			t.Errorf("got %d %q, want %d %q", w.Code, w.Body, test.status, test.body)
		}
		if got := output.String(); got != test.line {
			t.Errorf("HTTP %d log = %q, want %q", test.status, got, test.line)
		}
	}
}

func TestActionCancellationLogs(t *testing.T) {
	output := captureActionLogs(t)
	const (
		failure  = "controller error on \"POST /posts/{slug}\": HTTP 500\n"
		during   = "controller error on \"POST /posts/{slug}\": HTTP 500 (request canceled)\n"
		canceled = "request canceled on \"POST /posts/{slug}\": HTTP 500\n"
		late     = "request canceled on \"POST /posts/{slug}\" after response started\n"
	)
	active := t.Context()
	ended, cancel := context.WithCancelCause(active)
	cancel(errors.New("private cause"))
	expired, stop := context.WithDeadline(active, time.Time{})
	defer stop()
	broken := errors.New("private database details")
	child := func(c *Context) error {
		var stop context.CancelFunc
		c.Context, stop = context.WithCancel(c.Context)
		stop()
		return c.Err()
	}
	partial := func(c *Context) error {
		if err := c.TextStatus(202, "accepted"); err != nil {
			return err
		}
		return c.Err()
	}
	for _, test := range []struct {
		name   string
		ctx    context.Context
		action func(*Context) error
		status int
		log    string
	}{
		{"direct", ended, (*Context).Err, 500, canceled},
		{"wrapped", ended, func(c *Context) error { return fmt.Errorf("private details: %w", c.Err()) }, 500, canceled},
		{"after write", ended, partial, 202, late},
		{"unrelated failure", ended, func(*Context) error { return broken }, 500, during},
		{"joined", ended, func(c *Context) error { return fmt.Errorf("save: %w", errors.Join(c.Err(), broken)) }, 500, during},
		{"mapped", ended, func(*Context) error { return sql.ErrNoRows }, 404, ""},
		{"healthy", active, func(*Context) error { return context.Canceled }, 500, failure},
		{"child", active, child, 500, failure},
		{"deadline", expired, (*Context).Err, 500, failure},
	} {
		t.Run(test.name, func(t *testing.T) {
			output.Reset()
			r := NewRouter(nil)
			r.Handle("POST /posts/{slug}", test.action)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequestWithContext(test.ctx, "POST", "/posts/private-title?q=private-query", nil))
			body := map[int]string{202: "accepted", 404: "404 page not found\n", 500: "Internal Server Error\n"}[test.status]
			if w.Code != test.status || w.Body.String() != body || output.String() != test.log {
				t.Errorf("got %d %q, log %q; want %d %q, log %q", w.Code, w.Body, output.String(), test.status, body, test.log)
			}
		})
	}
}

func TestQueryAndForm(t *testing.T) {
	r := NewRouter(nil)
	r.Handle("POST /", func(c *Context) error {
		q, err := c.Query()
		if err != nil {
			return err
		}
		if !slices.Equal(q["q"], []string{"one two", "+"}) || q.Has("body") {
			t.Error("expected both decoded query values without form fields")
		}
		form, err := c.Form()
		if err != nil {
			return err
		}
		if form.Get("body") != "text" || form.Has("q") || form.Has("_csrf") {
			t.Error("expected only body fields, without the query token")
		}
		return nil
	})
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/?q=one+two&q=%2B&_csrf=url", strings.NewReader("body=text"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("got %d", w.Code)
	}
}

func TestMalformedQuery(t *testing.T) {
	r := NewRouter(nil)
	r.Handle("GET /", func(c *Context) error {
		q, err := c.Query()
		if q != nil {
			t.Error("returned partial query values")
		}
		return err
	})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/?key=valid&bad=%zz", nil))
	if w.Code != http.StatusBadRequest || w.Body.String() != "Invalid query\n" {
		t.Errorf("got %d %q", w.Code, w.Body)
	}
}

func TestFormErrors(t *testing.T) {
	r := NewRouter(nil)
	r.Handle("POST /", func(c *Context) error {
		_, err := c.Form()
		return err
	})
	for _, body := range []string{"body=%zz", "body=" + strings.Repeat("a", 1<<20)} {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusBadRequest {
			t.Errorf("bad input accepted: %d", w.Code)
		}
	}
}

func TestBrowserForgeryProtection(t *testing.T) {
	r := NewRouter(nil)
	calls := 0
	r.Handle("POST /", func(*Context) error { calls++; return nil })
	for _, test := range []struct {
		site, origin string
		want         int
	}{
		{"cross-site", "", 403},
		{"same-site", "", 403},
		{"", "https://attacker.example", 403},
		{"", "null", 403},
		{"same-origin", "", 200},
		{"", "http://example.com", 200},
		{"", "", 200}, // Non-browser clients may omit both headers.
	} {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "http://example.com/", nil)
		if test.site != "" {
			req.Header.Set("Sec-Fetch-Site", test.site)
		}
		if test.origin != "" {
			req.Header.Set("Origin", test.origin)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != test.want {
			t.Errorf("%+v: got %d", test, w.Code)
		}
	}
	if calls != 3 {
		t.Fatalf("expected three same-origin or non-browser requests, got %d", calls)
	}
}

func TestLoopbackHTTP(t *testing.T) {
	for _, tc := range []struct {
		target, peer string
		local        bool
	}{
		{"http://127.0.0.1:3000/", "127.0.0.1:50000", true},
		{"http://localhost/", "[::1]:50000", true},
		{"http://[::1]/", "[::1]:50000", true},
		{"https://localhost/", "127.0.0.1:50000", false},
		{"http://localhost/", "192.0.2.1:50000", false},
		{"http://blog.example/", "127.0.0.1:50000", false},
		{"http://localhost.example/", "127.0.0.1:50000", false},
	} {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, tc.target, nil)
		req.RemoteAddr = tc.peer
		req.Header.Set("X-Forwarded-Host", "localhost")
		req.Header.Set("X-Forwarded-For", "127.0.0.1")
		req.Header.Set("X-Forwarded-Proto", "http")
		c := Context{request: req}
		if c.LoopbackHTTP() != tc.local {
			t.Errorf("unexpected loopback decision for %s via %s", tc.target, tc.peer)
		}
	}
}

func TestFormInt64(t *testing.T) {
	for _, tc := range []struct {
		body        string
		zeroDefault bool
		want        string
	}{
		{"", false, "Invalid form"},
		{"amount=", false, "Invalid form"},
		{"", true, "0"},
		{"amount=", true, "0"},
		{"amount=0", false, "0"},
		{"amount=%2B010", false, "10"},
		{"amount=-9223372036854775808", false, "-9223372036854775808"},
		{"amount=9223372036854775807", true, "9223372036854775807"},
		{"amount=9223372036854775808", true, "Invalid form"},
		{"amount=-9223372036854775809", false, "Invalid form"},
		{"amount=1.5", false, "Invalid form"},
		{"amount=1e3", true, "Invalid form"},
		{"amount=+1", false, "Invalid form"},
		{"amount=1+", true, "Invalid form"},
		{"amount=0x10", false, "Invalid form"},
		{"amount=1&amount=1", false, "Invalid form"},
		{"amount=&amount=1", true, "Invalid form"},
		{"amount=&amount=", true, "Invalid form"},
	} {
		r := NewRouter(nil)
		r.Handle("POST /", func(c *Context) error {
			form, err := c.Form()
			if err != nil {
				return err
			}
			value, err := c.FormInt64(form, "amount", tc.zeroDefault)
			if err != nil {
				return err
			}
			return c.TextStatus(200, fmt.Sprint(value))
		})
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/?amount=9", strings.NewReader(tc.body))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		status := http.StatusOK
		if tc.want == "Invalid form" {
			status = http.StatusBadRequest
		}
		if w.Code != status || strings.TrimSuffix(w.Body.String(), "\n") != tc.want {
			t.Errorf("%+v: got %d %q", tc, w.Code, w.Body)
		}
	}
}

func TestFormBool(t *testing.T) {
	for _, tc := range []struct {
		body         string
		falseDefault bool
		want         string
	}{
		{"", false, "Invalid form"},
		{"", true, "false"},
		{"closed=true", false, "true"},
		{"closed=false", false, "false"},
		{"closed=true", true, "true"},
		{"closed=false", true, "false"},
		{"closed=", true, "Invalid form"},
		{"closed=", false, "Invalid form"},
		{"closed=TRUE", true, "Invalid form"},
		{"closed=1", true, "Invalid form"},
		{"closed=0", false, "Invalid form"},
		{"closed=on", true, "Invalid form"},
		{"closed=false+", true, "Invalid form"},
		{"closed=true&closed=true", false, "Invalid form"},
		{"closed=false&closed=true", true, "Invalid form"},
	} {
		r := NewRouter(nil)
		r.Handle("POST /", func(c *Context) error {
			form, err := c.Form()
			if err != nil {
				return err
			}
			value, err := c.FormBool(form, "closed", tc.falseDefault)
			if err != nil {
				return err
			}
			return c.TextStatus(200, fmt.Sprint(value))
		})
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/?closed=true", strings.NewReader(tc.body))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		status := http.StatusOK
		if tc.want == "Invalid form" {
			status = http.StatusBadRequest
		}
		if w.Code != status || strings.TrimSuffix(w.Body.String(), "\n") != tc.want {
			t.Errorf("%+v: got %d %q", tc, w.Code, w.Body)
		}
	}
}

func TestResourceNotFound(t *testing.T) {
	output := captureActionLogs(t)
	r := NewRouter(nil)
	handle := WithNotFound(r.Handle, func() view.HTML { return view.TrustedHTML("<p>Missing</p>") })
	missing := func(*Context) error { return fmt.Errorf("lookup: %w", sql.ErrNoRows) }
	handle("GET /missing", missing)
	r.Handle("GET /ordinary", missing)
	handle("GET /custom", func(c *Context) error { return c.TextStatus(404, "specific") })
	handle("GET /draft", func(c *Context) error { return c.HTMLStatus(409, view.TrustedHTML("<textarea>draft</textarea>")) })
	handle("GET /denied", func(*Context) error { return Forbidden })
	handle("GET /started", func(c *Context) error {
		if err := c.HTMLStatus(404, view.TrustedHTML("<p>Gone</p>")); err != nil {
			return err
		}
		return sql.ErrNoRows
	})
	for _, tc := range []struct {
		path   string
		status int
		body   string
	}{
		{"/missing", 404, "<p>Missing</p>"},
		{"/ordinary", 404, "404 page not found\n"},
		{"/custom", 404, "specific"},
		{"/draft", 409, "<textarea>draft</textarea>"},
		{"/denied", 403, "Forbidden\n"},
		{"/started", 404, "<p>Gone</p>"},
	} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), "GET", tc.path, nil))
		if w.Code != tc.status || w.Body.String() != tc.body {
			t.Errorf("%s: got %d %q", tc.path, w.Code, w.Body)
		}
	}
	if got := output.String(); got != "controller error on \"GET /started\" after response started\n" {
		t.Errorf("log = %q", got)
	}
}

func TestNotFoundRenderFailure(t *testing.T) {
	output := captureActionLogs(t)
	r := NewRouter(nil)
	broken := view.MustParse("private", "{{index . 1}}")
	handle := WithNotFound(r.Handle, func() view.HTML { return broken.Render(view.Data{}) })
	handle("GET /{slug}", func(*Context) error { return sql.ErrNoRows })
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), "GET", "/private", nil))
	if w.Code != 500 || w.Body.String() != "Internal Server Error\n" || output.String() != "controller error on \"GET /{slug}\": HTTP 500\n" {
		t.Fatalf("got %d %q, log %q", w.Code, w.Body, output)
	}
}

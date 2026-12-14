// Package apptest drives the real app router with an isolated database per test.
package apptest

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/cache"
	"github.com/tramhq/tram/db"
	"golang.org/x/net/html"
	"golang.org/x/net/http/httpguts"
)

type Session struct {
	context.Context
	t testing.TB
	*testApp
	jar       *cookiejar.Jar
	formToken func(*app.Context) (string, error)
}

type testApp struct {
	counts   *sqlCounter
	database *db.Database
	handler  http.Handler
	queue    *testQueue
	store    *testStore
	fixtures map[any]any
}

func New(t *testing.T, router func(*db.Database) http.Handler, systems ...db.SystemSchema) *Session {
	t.Helper()
	return newSession(t, router, NewDatabase(t, systems...))
}

func newSession(t *testing.T, router func(*db.Database) http.Handler, database *db.Database) *Session {
	t.Helper()
	queue := newTestQueue(t, database)
	store := &testStore{objects: make(map[string][]byte)}
	handler := app.WithStorage(app.WithMailQueue(router(database), queue), store)
	shared := &testApp{
		database: database,
		handler:  cache.WithStore(handler, cache.Memory()),
		store:    store,
		queue:    queue,
		fixtures: make(map[any]any),
	}
	return shared.newBrowser(t)
}

// NewBrowser starts with empty cookies and no form token helper. It shares
// the app, database, fixtures and test fakes with the original browser.
// Make requests and look up fixtures in turn.
func (s *Session) NewBrowser() *Session {
	s.t.Helper()
	return s.testApp.newBrowser(s.t)
}

func (a *testApp) newBrowser(t testing.TB) *Session {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	return &Session{Context: t.Context(), t: t, testApp: a, jar: jar}
}

// Keep jobs and mail in the session database so both follow real transaction
// rollback. The leading underscore is outside the migration DSL's app names.
type testQueue struct {
	failMail atomic.Bool
	failJobs atomic.Bool
}

func newTestQueue(t *testing.T, database *db.Database) *testQueue {
	t.Helper()
	id := "INTEGER PRIMARY KEY"
	if database.IsPostgres() {
		id = "BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY"
	}
	for _, statement := range []string{
		"CREATE TABLE _tram_test_jobs (name TEXT NOT NULL, record_id TEXT NOT NULL)",
		`CREATE TABLE _tram_test_mail (
			id ` + id + `,
			sender TEXT NOT NULL, recipient TEXT NOT NULL, subject TEXT NOT NULL, body TEXT NOT NULL
		)`,
	} {
		if _, err := database.ExecContext(t.Context(), statement); err != nil {
			t.Fatal(err)
		}
	}
	return &testQueue{}
}

func (s *Session) DB() db.Executor { return s.database.DB }

const origin = "https://example.test"

func (s *Session) Post(path string, form Form) Response {
	s.t.Helper()
	values, files, err := form.fields()
	if err != nil {
		s.t.Fatal(err)
	}
	if _, explicit := form["_csrf"]; !explicit && s.formToken != nil {
		// Look up the token from this browser on each write. A logout or a
		// new login immediately changes the token, just as in the app.
		router := app.NewRouter(s.database)
		router.Handle("GET /", func(ctx *app.Context) error {
			token, err := s.formToken(ctx)
			if token != "" {
				values.Set("_csrf", token)
			}
			return err
		})
		s.request(router, httptest.NewRequestWithContext(s, http.MethodGet, origin+"/", nil)).AssertStatus(http.StatusOK)
	}
	var body io.Reader
	contentType := "application/x-www-form-urlencoded"
	if len(files) == 0 {
		body = strings.NewReader(values.Encode())
	} else {
		body, contentType, err = multipartBody(values, files)
		if err != nil {
			s.t.Fatal(err)
		}
	}
	r := httptest.NewRequestWithContext(s, http.MethodPost, origin+path, body)
	r.Header.Set("Content-Type", contentType)
	return s.request(s.handler, r)
}

func (s *Session) Get(path string) Response {
	s.t.Helper()
	return s.request(s.handler, httptest.NewRequestWithContext(s, http.MethodGet, origin+path, nil))
}

// GetWithHeader sends one GET with an additional request header.
func (s *Session) GetWithHeader(path, name, value string) Response {
	s.t.Helper()
	return s.request(s.handler, getWithHeader(s.t, s, path, name, value))
}

func getWithHeader(t testing.TB, ctx context.Context, path, name, value string) *http.Request {
	t.Helper()
	if !httpguts.ValidHeaderFieldName(name) || strings.EqualFold(name, "Host") || !httpguts.ValidHeaderFieldValue(value) {
		t.Fatal("invalid request header")
	}
	req := newRequest(ctx, http.MethodGet, path)
	if req == nil {
		t.Fatal("invalid request method or path")
	}
	req.Header.Set(name, value)
	return req
}

// UseFormToken opts into sending a session form token on subsequent posts.
// An explicit _csrf field, including an empty value, always takes precedence.
func (s *Session) UseFormToken(read func(*app.Context) (string, error)) {
	s.formToken = read
}

func (s *Session) request(handler http.Handler, r *http.Request) Response {
	for _, c := range s.jar.Cookies(r.URL) {
		r.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	response := Response{t: s.t, rec: rec}
	if s.counts == nil {
		handler.ServeHTTP(rec, r)
	} else {
		response.calls = s.counts.measure(s, handler, rec, r)
		response.measured = s.counts.pool == s.database.DB
	}
	s.jar.SetCookies(r.URL, rec.Result().Cookies())
	return response
}

// Response page helpers expect HTTP 200 unless called on the result of AssertStatus.
// Failures omit page content, redirects and search text, which may contain credentials.
type Response struct {
	t             testing.TB
	rec           *httptest.ResponseRecorder
	statusChecked bool
	measured      bool
	calls         int64
}

// FormToken reads the first nonempty hidden _csrf input on the page.
// It fails the test if the page has none.
func (r Response) FormToken() string {
	r.t.Helper()
	r.assertPage()
	z := html.NewTokenizer(bytes.NewReader(r.rec.Body.Bytes()))
	for {
		switch z.Next() {
		case html.ErrorToken:
			r.t.Fatal("missing hidden _csrf input")
		case html.StartTagToken, html.SelfClosingTagToken:
			tag := z.Token()
			if tag.Data != "input" {
				continue
			}
			attrs := make(map[string]string)
			for _, attr := range tag.Attr {
				attrs[attr.Key] = attr.Val
			}
			if attrs["name"] == "_csrf" && strings.EqualFold(attrs["type"], "hidden") && strings.TrimSpace(attrs["value"]) != "" {
				return attrs["value"]
			}
		}
	}
}

// AssertStatus checks the status and returns a copy for inspecting that page.
// For example, page := s.Post(path, form).AssertStatus(422) lets the test
// read a validation error. The original response still expects HTTP 200.
func (r Response) AssertStatus(code int) Response {
	r.t.Helper()
	if r.rec.Code != code {
		r.t.Fatalf("want HTTP %d, got %d", code, r.rec.Code)
	}
	r.statusChecked = true
	return r
}

func (r Response) assertPage() {
	r.t.Helper()
	if !r.statusChecked {
		r.AssertStatus(http.StatusOK)
	}
}

func (r Response) AssertRedirect(path string) {
	r.t.Helper()
	r.AssertStatus(http.StatusSeeOther)
	if got := r.rec.Header().Get("Location"); got != path {
		r.t.Fatal("unexpected redirect location")
	}
}

// Header reads one nonempty value from the committed response.
func (r Response) Header(name string) string {
	r.t.Helper()
	r.assertPage()
	if !httpguts.ValidHeaderFieldName(name) {
		r.t.Fatal("invalid response header name")
	}
	values := r.rec.Result().Header.Values(name)
	if len(values) != 1 || strings.Trim(values[0], " \t") == "" || !httpguts.ValidHeaderFieldValue(values[0]) {
		r.t.Fatalf("expected one nonempty value for header %q", name)
	}
	return values[0]
}

// AssertHeader checks that the response sent exactly one value for name.
// Header names are case-insensitive. Values must match exactly and are
// omitted from failures because they may contain credentials.
func (r Response) AssertHeader(name, value string) {
	r.t.Helper()
	r.assertPage()
	if got := r.rec.Result().Header.Values(name); len(got) != 1 || got[0] != value {
		r.t.Fatalf("expected one matching value for header %q", name)
	}
}

// Body returns the exact response bytes as a string. The body may contain
// private data, so avoid printing it in test failures.
func (r Response) Body() string {
	r.t.Helper()
	r.assertPage()
	return r.rec.Body.String()
}

// AssertBody checks the entire response body byte for byte.
func (r Response) AssertBody(want string) {
	r.t.Helper()
	if r.Body() != want {
		r.t.Fatal("unexpected response body")
	}
}

func (r Response) AssertContains(text string) {
	r.t.Helper()
	if !strings.Contains(r.Body(), text) {
		r.t.Fatal("response missing expected text")
	}
}

func (r Response) AssertNotContains(text string) {
	r.t.Helper()
	if strings.Contains(r.Body(), text) {
		r.t.Fatal("response contains unexpected text")
	}
}

type LastQuery[T any] interface {
	Last(db.Context) (T, error)
}

func Last[T any](s *Session, query LastQuery[T]) T {
	s.t.Helper()
	record, err := query.Last(s)
	if err != nil {
		s.t.Fatal(err)
	}
	return record
}

package apptest

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/internal/testdb"
)

// Reader sends requests to a router connected to an existing database.
type Reader struct {
	t       *testing.T
	handler http.Handler
}

// Source is the test's writable connection, separate from the router's reader.
type Source struct {
	t        *testing.T
	database *db.Database
}

// NewReader starts with an empty private SQLite file or PostgreSQL test schema.
// Use Source.Exec to reproduce the original tables and data. No migrations,
// system schemas or session fakes are installed.
func NewReader(t *testing.T, router func(*db.Database) http.Handler) (*Reader, *Source) {
	t.Helper()
	name := testdb.URL(t)
	if name == ":memory:" {
		// Separate SQLite connections need a shared file.
		name = filepath.Join(t.TempDir(), "source.sqlite3")
	}
	writer, err := db.Open(t.Context(), name)
	if err != nil {
		t.Fatal(testdb.Diagnostic("could not open test source", err))
	}
	t.Cleanup(func() {
		if err := writer.Close(); err != nil {
			t.Error("could not close test source")
		}
	})
	reader, err := db.OpenReader(t.Context(), name)
	if err != nil {
		t.Fatal("could not open test reader")
	}
	t.Cleanup(func() {
		if err := reader.Close(); err != nil {
			t.Error("could not close test reader")
		}
	})
	return &Reader{t: t, handler: router(reader)}, &Source{t: t, database: writer}
}

// Exec runs a statement on the source and fails the test on error.
// Driver errors may contain SQL or bound values.
func (s *Source) Exec(query string, args ...any) {
	s.t.Helper()
	if _, err := s.database.ExecContext(s.t.Context(), query, args...); err != nil {
		s.t.Fatal(testdb.Diagnostic("could not execute test source statement", err))
	}
}

func (r *Reader) Get(path string) Response {
	r.t.Helper()
	return r.Request(http.MethodGet, path)
}

// GetWithHeader sends one GET with an additional request header.
func (r *Reader) GetWithHeader(path, name, value string) Response {
	r.t.Helper()
	return r.serve(getWithHeader(r.t, r.t.Context(), path, name, value))
}

// Request sends a request without a body.
func (r *Reader) Request(method, path string) Response {
	r.t.Helper()
	req := newRequest(r.t.Context(), method, path)
	if req == nil {
		r.t.Fatal("invalid request method or path")
	}
	return r.serve(req)
}

func (r *Reader) serve(req *http.Request) Response {
	rec := httptest.NewRecorder()
	r.handler.ServeHTTP(rec, req)
	return Response{t: r.t, rec: rec}
}

// httptest panics with the request target on malformed input. Keep credentials
// out of failures without intercepting panics from the handler.
func newRequest(ctx context.Context, method, path string) *http.Request {
	if method == "" || !strings.HasPrefix(path, "/") {
		return nil
	}
	defer func() { recover() }()
	return httptest.NewRequestWithContext(ctx, method, origin+path, nil)
}

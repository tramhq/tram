package app

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

func TestMarkdown(t *testing.T) {
	for _, source := range []string{"", "# Café & tea\r\n\r\n<script>alert(1)</script>  "} {
		r := NewRouter(nil)
		r.Handle("GET /post.md", func(c *Context) error {
			if err := c.Markdown(source); err != nil {
				t.Fatal(err)
			}
			// Even a normally public validation message must stay out of the source.
			return Invalid("private details")
		})
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/post.md", nil))
		res := w.Result()
		if res.StatusCode != http.StatusOK || w.Body.String() != source {
			t.Errorf("got %d %q, want 200 %q", res.StatusCode, w.Body, source)
		}
		if got := res.Header.Values("Content-Type"); !slices.Equal(got, []string{"text/markdown; charset=utf-8"}) {
			t.Errorf("Content-Type = %q", got)
		}
		if got := res.Header.Values("X-Content-Type-Options"); !slices.Equal(got, []string{"nosniff"}) {
			t.Errorf("X-Content-Type-Options = %q", got)
		}
	}
}

type disconnectedWriter struct{ http.ResponseWriter }

func (disconnectedWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestMarkdownWriteError(t *testing.T) {
	c := Context{response: disconnectedWriter{httptest.NewRecorder()}}
	if err := c.Markdown("source"); !errors.Is(err, io.ErrClosedPipe) {
		t.Errorf("Markdown returned %v, want closed pipe", err)
	}
	if !c.wroteResponse {
		t.Error("lost committed status after a failed write")
	}
}

package apptest

import (
	"net/http/httptest"
	"testing"
)

func TestBody(t *testing.T) {
	t.Parallel()
	for _, body := range []string{"", "private\x00\xff\r\n"} {
		rec := httptest.NewRecorder()
		rec.WriteString(body)
		r := Response{t: t, rec: rec}
		first := r.Body()
		if first != body || r.Body() != body {
			t.Fatal("expected the complete response on each read")
		}
		r.AssertBody(body)
	}
}

func TestAssertBody(t *testing.T) {
	t.Parallel()
	rec := httptest.NewRecorder()
	rec.WriteHeader(404)
	rec.WriteString("private\n")
	r := Response{t: captureFailure{t}, rec: rec}
	page := r.AssertStatus(404)
	page.AssertBody("private\n")
	wantFailure(t, "want HTTP 200, got 404", func() { r.AssertBody("private\n") })
	for _, want := range []string{"private", "PRIVATE\n", "", "other private value"} {
		wantFailure(t, "unexpected response body", func() { page.AssertBody(want) })
	}
}

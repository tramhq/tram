package apptest

import (
	"net/http/httptest"
	"testing"
)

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

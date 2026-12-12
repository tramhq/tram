package router

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRepeatedIfNoneMatchReturnsFullPage(t *testing.T) {
	w := httptest.NewRecorder()
	page := leafResponse{header: w.Header(), status: http.StatusOK}
	page.WriteString("Hello")
	const tag = `W/"185f8db32271fe25f561a6fc938b2e26"`
	page.send(w, []string{tag, tag})
	if w.Code != 200 || w.Header().Get("ETag") != tag || w.Body.String() != "Hello" {
		t.Error("expected the current page for repeated validators")
	}
}

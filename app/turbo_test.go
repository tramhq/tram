package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestEmbeddedTurbo(t *testing.T) {
	testModule(t, "/_tram/turbo.js", "/*\n"+turboLicense+"*/\n"+turboSource+"\n"+integerSource+"\n"+submitSource)
}

func TestEmbeddedStreams(t *testing.T) {
	testModule(t, "/_tram/streams.js", streamsSource)
}

func testModule(t *testing.T, path, source string) {
	router := NewRouter(nil)
	request := func(method, etag string) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequestWithContext(t.Context(), method, path, nil)
		if etag != "" {
			r.Header.Set("If-None-Match", etag)
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, r)
		return w
	}
	first := request("GET", "")
	etag := first.Header().Get("ETag")
	if first.Code != 200 || etag == "" || !strings.HasPrefix(first.Header().Get("Content-Type"), "text/javascript") ||
		source == "" || first.Body.String() != source {
		t.Fatalf("unexpected module response: %d, %v", first.Code, first.Header())
	}
	if cached := request("GET", etag); cached.Code != 304 || cached.Body.Len() != 0 {
		t.Fatalf("cached asset: %d, %d bytes", cached.Code, cached.Body.Len())
	}
	if stale := request("GET", `"old"`); stale.Code != 200 || stale.Body.String() != first.Body.String() {
		t.Fatal("outdated asset was not refreshed")
	}
	if w := request("POST", ""); w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST returned %d", w.Code)
	}
}

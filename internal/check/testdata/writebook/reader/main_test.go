package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAnonymous(t *testing.T) {
	handler := anonymous(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	for _, tc := range []struct {
		host, header string
		values       []string
		want         int
	}{
		{"book.test", "", nil, 200},
		{"other.test", "", nil, 404},
		{"book.test", "Authorization", []string{"present"}, 404},
		{"book.test", "Authorization", []string{""}, 404},
		{"book.test", "Authorization", []string{"", "present"}, 404},
		{"book.test", "Cookie", []string{"present"}, 404},
		{"book.test", "Cookie", []string{""}, 404},
		{"book.test", "Cookie", []string{"", "present"}, 404},
	} {
		req := httptest.NewRequest("GET", "http://"+tc.host+"/1/abc/1/start.md", nil)
		for _, value := range tc.values {
			req.Header.Add(tc.header, value)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		if w.Code != tc.want {
			t.Errorf("%s %s %q got %d, want %d", tc.host, tc.header, tc.values, w.Code, tc.want)
		}
	}
}

package apptest

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/db"
)

func TestTextFormEncoding(t *testing.T) {
	t.Parallel()
	s := New(t, func(*db.Database) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Content-Type") != "application/x-www-form-urlencoded" || r.PostFormValue("title") != "One & two" {
				t.Fatal("expected a URL-encoded text form")
			}
		})
	})
	s.Post("/", Form{"title": "One & two"}).AssertStatus(http.StatusOK)
}

func TestRepeatedFormFields(t *testing.T) {
	t.Parallel()
	s := New(t, func(*db.Database) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r.PostFormValue("tag")
			if !slices.Equal(r.PostForm["tag"], []string{"A & B", "", "A & B", "C"}) {
				t.Error("repeated values changed in transit")
			}
			if r.PostForm.Has("unused") || r.PostForm.Has("_csrf") {
				t.Error("empty slices should send no values")
			}
			if (r.MultipartForm != nil) != (r.URL.Path == "/upload") {
				t.Error("unexpected form encoding")
			}
		})
	})
	s.UseFormToken(func(*app.Context) (string, error) {
		t.Fatal("explicit empty token should suppress automatic lookup")
		return "", nil
	})
	form := Form{"tag": []string{"A & B", "", "A & B", "C"}, "unused": []string{}, "_csrf": []string{}}
	s.Post("/", form).AssertStatus(http.StatusOK)
	form["attachment"] = File("testdata/notes.txt")
	s.Post("/upload", form).AssertStatus(http.StatusOK)
}

func TestBadFormValues(t *testing.T) {
	t.Parallel()
	for _, value := range []any{42, []any{"sensitive"}} {
		if _, _, err := (Form{"title": value}).fields(); err == nil {
			t.Fatal("accepted an unsupported field type")
		} else if strings.Contains(err.Error(), "sensitive") {
			t.Fatal("form error exposed a submitted value")
		}
	}
	if _, _, err := multipartBody(nil, map[string]File{"attachment": File("testdata/missing.txt")}); err == nil {
		t.Fatal("missing file accepted")
	}
}

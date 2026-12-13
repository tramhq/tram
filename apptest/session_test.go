package apptest_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/apptest"
	"github.com/tramhq/tram/cache"
	"github.com/tramhq/tram/db"
)

func TestSessionCookies(t *testing.T) {
	t.Parallel()
	router := func(*db.Database) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.TLS == nil {
				t.Error("session did not use HTTPS")
			}
			switch r.URL.Path {
			case "/start", "/end":
				cookie := &http.Cookie{Name: "example", Value: "present", Path: "/private", Secure: true, HttpOnly: true}
				if r.URL.Path == "/end" {
					cookie.MaxAge = -1
				}
				http.SetCookie(w, cookie)
			default:
				if _, err := r.Cookie("example"); err != nil {
					w.WriteHeader(http.StatusUnauthorized)
				}
			}
		})
	}
	a, b := apptest.New(t, router), apptest.New(t, router)
	a.Get("/start").AssertStatus(http.StatusOK)
	a.GetWithHeader("/private", "Accept", "text/plain").AssertStatus(http.StatusOK)
	a.Post("/private", nil).AssertStatus(http.StatusOK)
	a.Get("/public").AssertStatus(http.StatusUnauthorized)
	other := a.NewBrowser()
	other.Get("/private").AssertStatus(http.StatusUnauthorized)
	other.Get("/start").AssertStatus(http.StatusOK)
	b.Get("/private").AssertStatus(http.StatusUnauthorized)
	a.Post("/end", nil).AssertStatus(http.StatusOK)
	a.Get("/private").AssertStatus(http.StatusUnauthorized)
	other.Get("/private").AssertStatus(http.StatusOK)
}

func TestBrowserFormTokens(t *testing.T) {
	t.Parallel()
	first := apptest.New(t, func(*db.Database) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte(r.PostFormValue("_csrf")))
		})
	})
	first.UseFormToken(func(*app.Context) (string, error) { return "first", nil })
	second := first.NewBrowser()
	second.Post("/", nil).AssertBody("")
	second.UseFormToken(func(*app.Context) (string, error) { return "second", nil })
	first.Post("/", nil).AssertBody("first")
	second.Post("/", nil).AssertBody("second")
}

func TestBrowsersShareAppCache(t *testing.T) {
	t.Parallel()
	comments := cache.Group{Table: "comments", By: "post_id"}
	schema := func(ctx context.Context, database *db.Database) ([]string, error) {
		_, err := database.ExecContext(ctx, "CREATE TABLE comments (id BIGINT PRIMARY KEY, post_id BIGINT NOT NULL)")
		return nil, err
	}
	loads := 0
	router := func(database *db.Database) http.Handler {
		r := app.NewRouter(database)
		r.Handle("GET /", func(ctx *app.Context) error {
			_, err := cache.Fetch(ctx, comments.Key(1, "replies"), time.Hour, func(db.Context) (string, error) {
				loads++
				return "shared", nil
			})
			return err
		})
		return r
	}
	first := apptest.New(t, router, schema, cache.Schema(comments))
	first.Get("/").AssertStatus(http.StatusOK)
	first.NewBrowser().Get("/").AssertStatus(http.StatusOK)
	if loads != 1 {
		t.Fatalf("want one load across browsers, got %d", loads)
	}
	apptest.New(t, router, schema, cache.Schema(comments)).Get("/").AssertStatus(http.StatusOK)
	if loads != 2 {
		t.Fatalf("want a fresh cache for each test app, got %d loads", loads)
	}
}

func TestSessionInstallsSystemsBeforeRouter(t *testing.T) {
	t.Parallel()
	install := func(ctx context.Context, database *db.Database) ([]string, error) {
		_, err := database.ExecContext(ctx, "CREATE TABLE _test_system AS SELECT version FROM tram_migrations")
		return []string{"_test_system"}, err
	}
	apptest.New(t, func(database *db.Database) http.Handler {
		if _, err := database.ExecContext(t.Context(), "DELETE FROM _test_system"); err != nil {
			t.Fatal(err)
		}
		return http.NewServeMux()
	}, install)
}

func TestFixtureCacheUsesTypeAndSession(t *testing.T) {
	t.Parallel()
	router := func(*db.Database) http.Handler { return http.NewServeMux() }
	a, b := apptest.New(t, router), apptest.New(t, router)
	next := 0
	create := func() (int, error) { next++; return next, nil }
	first := apptest.Fixture(a, "one", create)
	apptest.Fixture(a, "one", func() (string, error) { return "one", nil })
	if first != apptest.Fixture(a, "one", create) ||
		first == apptest.Fixture(a, "two", create) ||
		first == apptest.Fixture(b, "one", create) {
		t.Fatal("fixtures must be cached by session, type, and name")
	}
}

func TestFormTokenReadsHiddenInput(t *testing.T) {
	t.Parallel()
	s := apptest.New(t, func(*db.Database) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Write([]byte(`
				<!-- <input type="hidden" name="_csrf" value="comment"> -->
				<script>const html = '<input type="hidden" name="_csrf" value="script">'</script>
				<input type=text name=_csrf value=visible>
				<input type=hidden name=other value=unrelated>
				<INPUT value='one&amp;two' data-label=">"
					NAME=_csrf type=Hidden />`))
		})
	})
	if s.Get("/").FormToken() != "one&two" {
		t.Fatal("expected the decoded value of the hidden _csrf input")
	}
}

func TestCheckedErrorForm(t *testing.T) {
	t.Parallel()
	for _, status := range []int{http.StatusOK, http.StatusForbidden, http.StatusUnprocessableEntity} {
		s := apptest.New(t, func(*db.Database) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(status)
				w.Write([]byte(`Try again <input value='one&amp;two' name="_csrf" type=hidden>`))
			})
		})
		page := s.Post("/", nil).AssertStatus(status)
		page.AssertContains("Try again")
		page.AssertNotContains("Unexpected")
		if page.FormToken() != "one&two" {
			t.Fatal("expected a decoded token on the checked page")
		}
	}
}

func TestGetWithHeaderAppliesToOneRequest(t *testing.T) {
	t.Parallel()
	router := func(*db.Database) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet || r.URL.RequestURI() != "/read?page=2" {
				t.Error("expected GET with the original target")
			}
			if r.Header.Get("Authorization") == "private" {
				http.SetCookie(w, &http.Cookie{Name: "example", Value: "updated"})
				w.WriteHeader(http.StatusNoContent)
				return
			}
			if _, err := r.Cookie("example"); err == nil {
				w.Write([]byte("cookie saved"))
			}
		})
	}
	const path = "/read?page=2"
	s := apptest.New(t, router)
	s.GetWithHeader(path, "authorization", "private").AssertStatus(204)
	s.Get(path).AssertBody("cookie saved")

	reader, _ := apptest.NewReader(t, router)
	reader.GetWithHeader(path, "authorization", "private").AssertStatus(204)
	reader.Get(path).AssertBody("")
}

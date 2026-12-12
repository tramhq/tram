package app_test

import (
	"bytes"
	"errors"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/apptest"
	"github.com/tramhq/tram/storage"
)

func uploadRequest(t *testing.T, files int, contents string, extra string) *http.Request {
	t.Helper()
	var body bytes.Buffer
	m := multipart.NewWriter(&body)
	if err := m.WriteField("_csrf", "body"); err != nil {
		t.Fatal(err)
	}
	for range files {
		f, err := m.CreateFormFile("attachment", "café notes.txt")
		if err != nil {
			t.Fatal(err)
		}
		if _, err = f.Write([]byte(contents)); err != nil {
			t.Fatal(err)
		}
	}
	if err := m.Close(); err != nil {
		t.Fatal(err)
	}
	body.WriteString(extra)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/?_csrf=query", &body)
	req.Header.Set("Content-Type", m.FormDataContentType())
	return req
}

func TestMultipartForm(t *testing.T) {
	r := app.NewRouter(nil)
	r.Handle("POST /", func(c *app.Context) error {
		for range 2 {
			form, err := c.Form()
			if err != nil {
				return err
			}
			if strings.Join(form["_csrf"], ",") != "body" {
				return errors.New("missing body token")
			}
		}
		return nil
	})
	malformed := uploadRequest(t, 1, "ok", "")
	malformed.Header.Set("Content-Type", "multipart/form-data; boundary=wrong")
	large := strings.Repeat("a", 6<<20)
	for _, tc := range []struct {
		req    *http.Request
		status int
	}{
		{uploadRequest(t, 1, large[:5<<20], ""), 200},
		{malformed, 400},
		{uploadRequest(t, 1, large, ""), 413},
		{uploadRequest(t, 1, "ok", large), 413},
	} {
		tc.req.ContentLength = -1
		w := httptest.NewRecorder()
		r.ServeHTTP(w, tc.req)
		if w.Code != tc.status {
			t.Errorf("want %d, got %d", tc.status, w.Code)
		}
	}
}

func TestMultipartCleanup(t *testing.T) {
	var h *multipart.FileHeader
	r := app.NewRouter(nil)
	r.Handle("POST /", func(c *app.Context) error {
		if _, err := c.Form(); err != nil {
			return err
		}
		h = c.File("attachment")
		return app.Forbidden
	})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, uploadRequest(t, 1, strings.Repeat("x", 2<<20), ""))
	if w.Code != 403 || h == nil {
		t.Fatalf("expected rejected upload, got %d", w.Code)
	}
	if f, err := h.Open(); err == nil {
		f.Close()
		t.Error("multipart temporary file remained after controller error")
	}
}

func TestDownload(t *testing.T) {
	database := apptest.NewDatabase(t)
	if _, err := database.ExecContext(t.Context(), "CREATE TABLE posts (id INTEGER PRIMARY KEY)"); err != nil {
		t.Fatal(err)
	}
	if _, err := storage.Schema("posts")(t.Context(), database); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(t.Context(), "INSERT INTO posts (id) VALUES (1)"); err != nil {
		t.Fatal(err)
	}
	a := storage.Attachment{Record: "posts", ID: 1, Field: "attachment", Types: []string{"text/plain"}, MaxBytes: 1024}
	r := app.NewRouter(database)
	r.Handle("POST /", func(c *app.Context) error {
		if _, err := c.Form(); err != nil {
			return err
		}
		return a.Attach(c, c.File("attachment"))
	})
	r.Handle("GET /", func(c *app.Context) error { return c.Download(a) })
	handler := app.WithStorage(r, storage.Local{Root: t.TempDir()})
	request := func(req *http.Request, status int) *httptest.ResponseRecorder {
		t.Helper()
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		if w.Code != status {
			t.Fatalf("want %d, got %d %s", status, w.Code, w.Body)
		}
		return w
	}
	get := func() *http.Request { return httptest.NewRequestWithContext(t.Context(), "GET", "/", nil) }
	request(get(), 404)
	request(uploadRequest(t, 0, "", ""), 422)
	request(uploadRequest(t, 2, "hello", ""), 422)
	request(uploadRequest(t, 1, "hello", ""), 200)
	request(uploadRequest(t, 1, "again", ""), 409)
	w := request(get(), 200)
	kind, p, err := mime.ParseMediaType(w.Header().Get("Content-Disposition"))
	if err != nil || kind != "attachment" || p["filename"] != "café notes.txt" ||
		w.Header().Get("Content-Type") != "application/octet-stream" ||
		w.Header().Get("X-Content-Type-Options") != "nosniff" || w.Body.String() != "hello" {
		t.Errorf("invalid download %v %q", w.Header(), w.Body)
	}
	if _, err := database.ExecContext(t.Context(), "UPDATE _tram_attachments_posts SET digest = 'changed'"); err != nil {
		t.Fatal(err)
	}
	w = request(get(), 500)
	if w.Header().Get("Content-Disposition") != "" || w.Body.String() != "Internal Server Error\n" {
		t.Errorf("failed verification published %v %q", w.Header(), w.Body)
	}
}

func TestFormInt64RejectsUploads(t *testing.T) {
	for _, files := range []int{1, 2} {
		r := app.NewRouter(nil)
		r.Handle("POST /", func(c *app.Context) error {
			form, err := c.Form()
			if err != nil {
				return err
			}
			_, err = c.FormInt64(form, "attachment", true)
			return err
		})
		w := httptest.NewRecorder()
		r.ServeHTTP(w, uploadRequest(t, files, "7", ""))
		if w.Code != 400 || w.Body.String() != "Invalid form\n" {
			t.Errorf("%d uploads: got %d %q", files, w.Code, w.Body)
		}
	}
}

func TestFormBoolRejectsUploads(t *testing.T) {
	r := app.NewRouter(nil)
	r.Handle("POST /", func(c *app.Context) error {
		form, err := c.Form()
		if err != nil {
			return err
		}
		_, err = c.FormBool(form, "closed", true)
		return err
	})
	for _, withText := range []bool{false, true} {
		var body bytes.Buffer
		m := multipart.NewWriter(&body)
		if _, err := m.CreateFormFile("closed", "flag.txt"); err != nil {
			t.Fatal(err)
		}
		if withText {
			if err := m.WriteField("closed", "true"); err != nil {
				t.Fatal(err)
			}
		}
		if err := m.Close(); err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", &body)
		req.Header.Set("Content-Type", m.FormDataContentType())
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != 400 || w.Body.String() != "Invalid form\n" {
			t.Errorf("with text %t: got %d %q", withText, w.Code, w.Body)
		}
	}
}

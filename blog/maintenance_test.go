package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"example.com/blog/app/views/comments"
	"example.com/blog/routes"
	"github.com/tramhq/tram/view"
)

func TestMaintenanceCommand(t *testing.T) {
	t.Setenv("ADDR", "127.0.0.1:0")
	t.Setenv("DATABASE_URL", "invalid://unused")
	t.Setenv("BLOG_CACHE", "unused")
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := run(ctx, []string{"maintenance"}); err != nil {
		t.Fatal(err)
	}
	if err := run(ctx, []string{"maintenance", "extra"}); err == nil {
		t.Fatal("accepted an unexpected argument")
	}
}

func TestMaintenanceMessage(t *testing.T) {
	const message = "Copy <your reply> & leave"
	for _, page := range []view.HTML{comments.Maintenance(message, "draft"), comments.MaintenanceStream(message)} {
		html, err := page.Content()
		if err != nil || !strings.Contains(html, "Copy &lt;your reply&gt; &amp; leave") {
			t.Fatalf("expected escaped warning, got %q, %v", html, err)
		}
	}
}

func TestMaintenance(t *testing.T) {
	path := routes.PostCommentsPath(12)
	form := "body=" + url.QueryEscape("\nMy reply </textarea> & more")
	const id = "ABCDEFGHIJKLMNOPQRSTUVW234"
	for _, tc := range []struct {
		name, method, path, form, frame, origin, mediaType string
	}{
		{"old link", "GET", routes.PostPath(12), "", "", "", "text/plain"},
		{"discussion", "GET", path, "", "", "", "text/plain"},
		{"frame", "POST", path, form, "comments", "", "text/vnd.turbo-stream.html"},
		{"native", "POST", path + "?body=private", form, "", "", "text/html"},
		{"keyed", "POST", path, form + "&reply_id=" + id, "", "", "text/html"},
		{"empty ID", "POST", path, form + "&reply_id=", "", "", "text/plain"},
		{"invalid ID", "POST", path, form + "&reply_id=private", "", "", "text/plain"},
		{"repeated ID", "POST", path, form + "&reply_id=" + id + "&reply_id=" + id, "", "", "text/plain"},
		{"keyed extra", "POST", path, form + "&reply_id=" + id + "&title=private", "", "", "text/plain"},
		{"author", "POST", routes.PostsPath(), form, "", "", "text/plain"},
		{"wrong case", "POST", strings.ToUpper(path), form, "", "", "text/plain"},
		{"escaped slash", "POST", "/posts/12%2Fcomments", form, "", "", "text/plain"},
		{"wrong suffix", "POST", path + "/other", form, "", "", "text/plain"},
		{"invalid post", "POST", routes.PostCommentsPath(0), form, "", "", "text/plain"},
		{"other origin", "POST", path, form, "", "https://other.example", "text/plain"},
		{"other fields", "POST", path, form + "&title=private", "", "", "text/plain"},
		{"duplicate", "POST", path, form + "&body=private", "", "", "text/plain"},
		{"invalid text", "POST", path, form + "%00", "", "", "text/plain"},
		{"oversize", "POST", path, form + strings.Repeat("x", 1<<20), "", "", "text/plain"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.form))
			r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			if tc.frame != "" {
				r.Header.Set("Turbo-Frame", tc.frame)
			}
			if tc.origin != "" {
				r.Header.Set("Origin", tc.origin)
			}
			w := httptest.NewRecorder()
			maintenance(w, r)
			h := w.Header()
			if w.Code != http.StatusServiceUnavailable || h.Get("Cache-Control") != "no-store" ||
				h.Get("Location") != "" || h.Get("Content-Type") != tc.mediaType+"; charset=utf-8" {
				t.Fatalf("got %d %v", w.Code, h)
			}
			body := w.Body.String()
			if !strings.Contains(body, "maintenance") || strings.Contains(body, "private") || strings.Contains(body, id) {
				t.Fatal("missing notice or returned unrelated text")
			}
			if tc.mediaType != "text/plain" && (strings.Count(body, `role="alert"`) != 1 || !strings.Contains(body, "This attempt did not save your reply. Copy it before leaving")) {
				t.Fatal("expected one warning to copy the unsaved reply")
			}
			if tc.mediaType == "text/html" {
				if !strings.Contains(body, "<textarea readonly") || !strings.Contains(body, "\n\nMy reply &lt;/textarea&gt; &amp; more</textarea>") {
					t.Fatal("missing escaped copy of the submitted reply")
				}
			} else if strings.Contains(body, "My reply") || strings.Contains(body, "<textarea") {
				t.Fatal("unexpected reply or replacement textarea")
			}
		})
	}
}

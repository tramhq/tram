package router

import (
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"example.com/blog/config"
	"example.com/blog/routes"
	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/route"
)

// Check both generated outputs against the user's declaration. Capture
// every registration so an extra public endpoint also fails this test.
func TestDeclaredRoutes(t *testing.T) {
	var registered, declared []string
	draw(func(pattern string, _ func(*app.Context) error) {
		registered = append(registered, pattern)
	})

	var root, exportPath string
	for _, resource := range config.Routes {
		path := "/" + resource.Name
		if resource.Under != "" {
			parent := strings.TrimSuffix(resource.Under, "s")
			path = "/" + resource.Under + "/{" + parent + "_id}" + path
		}
		if resource.Root {
			if root != "" || resource.Under != "" || resource.Only&route.Index == 0 {
				t.Fatal("root must select one top-level index")
			}
			root = path
			declared = append(declared, "GET /{$}")
		}
		if resource.Only&route.Index != 0 {
			declared = append(declared, "GET "+path)
		}
		if resource.Only&route.Show != 0 {
			show := path + "/{id}"
			if resource.Path != "" {
				show = resource.Path
			}
			if resource.Name == "post_exports" {
				exportPath = show
				// ServeMux captures the entire last segment, including the extension.
				show = strings.TrimSuffix(show, ".md")
			}
			declared = append(declared, "GET "+show)
		}
		if resource.Only&route.Create != 0 {
			declared = append(declared, "POST "+path)
		}
	}
	slices.Sort(registered)
	slices.Sort(declared)
	if !slices.Equal(registered, declared) {
		t.Fatalf("stale router\nregistered %q\ndeclared   %q", registered, declared)
	}

	w := httptest.NewRecorder()
	New(nil).ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), "GET", "/", nil))
	if w.Code != 303 || w.Header().Get("Location") != root {
		t.Fatalf("expected redirect to %q, got %d %q", root, w.Code, w.Header().Get("Location"))
	}
	if got := routes.ArchivePath("2024", "02"); got != "/archive/2024/02" || !slices.Contains(declared, "GET /archive/{year}/{month}") {
		t.Fatalf("stale archive helper %q for %q", got, declared)
	}
	if got := routes.PostExportPath("2024", "02", "4321"); got != "/2024/02/posts/4321.md" || exportPath != "/{year}/{month}/posts/{id}.md" {
		t.Fatalf("stale post export helper %q for %q", got, exportPath)
	}
	for _, helper := range []struct{ method, path, key string }{
		{"GET", routes.SessionsPath(), ""},
		{"POST", routes.SessionsPath(), ""},
		{"POST", routes.SignOutsPath(), ""},
		{"GET", routes.PostsPath(), ""},
		{"POST", routes.PostsPath(), ""},
		{"GET", routes.PostPath(4321), "id"},
		{"GET", routes.PostAttachmentsPath(4321), "post_id"},
		{"POST", routes.PostAttachmentsPath(4321), "post_id"},
		{"GET", routes.PostCommentsPath(4321), "post_id"},
		{"POST", routes.PostCommentsPath(4321), "post_id"},
	} {
		pattern := helper.method + " " + helper.path
		if helper.key != "" {
			pattern = strings.Replace(pattern, "/4321", "/{"+helper.key+"}", 1)
		}
		if !slices.Contains(declared, pattern) {
			t.Errorf("stale helper: %q does not match %q", pattern, declared)
		}
	}
}

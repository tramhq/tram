package router

import (
	"cmp"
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

	segments := make(map[string]string)
	for _, resource := range config.Routes {
		segments[resource.Name] = cmp.Or(resource.Segment, resource.Name)
	}

	var root, exportPath string
	paths := make(map[string]string)
	for _, resource := range config.Routes {
		path := "/" + segments[resource.Name]
		if resource.Under != "" {
			parent := strings.TrimSuffix(resource.Under, "s")
			path = "/" + segments[resource.Under] + "/{" + parent + "_id}" + path
		}
		declare := func(action, method, pattern string) {
			declared = append(declared, method+" "+pattern)
			paths[resource.Name+"."+action] = pattern
		}
		if resource.Root {
			if root != "" || resource.Under != "" || resource.Only&route.Index == 0 {
				t.Fatal("root must select one top-level index")
			}
			root = path
			// The redirect precedes every resource, wherever Root was declared.
			declared = append([]string{"GET /{$}"}, declared...)
		}
		if resource.Only&route.Index != 0 {
			declare("Index", "GET", path)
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
			declare("Show", "GET", show)
		}
		if resource.Only&route.Create != 0 {
			declare("Create", "POST", path)
		}
	}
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
	// Substitute captures in the declaration. A literal segment can itself be "4321".
	sample := strings.NewReplacer("{post_id}", "4321", "{id}", "4321")
	for _, helper := range []struct{ action, path string }{
		{"sessions.Index", routes.SessionsPath()},
		{"sessions.Create", routes.SessionsPath()},
		{"sign_outs.Create", routes.SignOutsPath()},
		{"posts.Index", routes.PostsPath()},
		{"posts.Create", routes.PostsPath()},
		{"posts.Show", routes.PostPath(4321)},
		{"attachments.Index", routes.PostAttachmentsPath(4321)},
		{"attachments.Create", routes.PostAttachmentsPath(4321)},
		{"comments.Index", routes.PostCommentsPath(4321)},
		{"comments.Create", routes.PostCommentsPath(4321)},
	} {
		pattern, ok := paths[helper.action]
		if !ok || helper.path != sample.Replace(pattern) {
			t.Errorf("stale helper for %s: got %q, declared %q", helper.action, helper.path, pattern)
		}
	}
}

package generate

import (
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSession(t *testing.T) {
	dir := copyBlog(t)
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	read := func(name string) string {
		t.Helper()
		data, err := root.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	write := func(name, data string) {
		t.Helper()
		if err := root.WriteFile(name, []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
	}
	var session Session
	run := func() {
		t.Helper()
		if err := session.Run(t.Context(), dir); err != nil {
			t.Fatal(err)
		}
		if err := Check(t.Context(), dir); err != nil {
			t.Fatal(err)
		}
	}

	const src = "app/views/posts/example.html"
	const out = "app/views/posts/example_gen.go"
	const original = `{{ view Example() }}
{{ layout layouts.Page("Title") }}
<p>One</p>`
	write(src, original)
	key := viewKey{"example.com/blog", src, original}
	run()
	raw := session.compiled[key]
	formatted := session.formatted[raw]
	if len(formatted) == 0 || string(formatted) != read(out) {
		t.Fatal("missing compiled and formatted view")
	}

	// An invalid edit must leave the last successful results available.
	write(src, "broken")
	if err := session.Run(t.Context(), dir); err == nil || !strings.Contains(err.Error(), src) {
		t.Fatalf("invalid view: %v", err)
	}
	if session.compiled[key] != raw || read(out) != string(formatted) {
		t.Fatal("invalid edit displaced the working view")
	}
	write(src, original)

	// Check every target on disk even when the inputs match again.
	if err := root.Remove(out); err != nil {
		t.Fatal(err)
	}
	write("app/models/post_gen.go", header+"package models\n")
	run()
	if data := session.formatted[raw]; len(data) == 0 || &data[0] != &formatted[0] {
		t.Fatal("formatted unchanged source again")
	}

	write(out, "package posts\n")
	if err := session.Run(t.Context(), dir); err == nil || !strings.Contains(err.Error(), "refusing to replace user file") || read(out) != "package posts\n" {
		t.Fatalf("user output: %v", err)
	}
	write(out, string(formatted))
	run()

	write(src, strings.Replace(original, "One", "Two", 1))
	run()
	if _, ok := session.compiled[key]; ok {
		t.Fatal("retained old view")
	}
	if _, ok := session.formatted[raw]; ok {
		t.Fatal("retained old Go source")
	}
	write("go.mod", "module example.com/site\n")
	run()
	if err := root.Rename(src, "app/views/posts/listing.html"); err != nil {
		t.Fatal(err)
	}
	run()
}

func TestNotFoundViewEdits(t *testing.T) {
	dir := copyBlog(t)
	const plain = `{Name:"archives", ControllerPackage:"history", Only:route.Show}`
	const custom = `{Name:"archives", ControllerPackage:"history", Only:route.Show, NotFound:"MissingArchive"}`
	file := filepath.Join(dir, "app/views/errors/archive.html")
	var session Session
	run := func(wantPage bool) {
		t.Helper()
		if err := session.Run(t.Context(), dir); err != nil {
			t.Fatal(err)
		}
		if err := Check(t.Context(), dir); err != nil {
			t.Fatal(err)
		}
		full := string(session.outputs["internal/router/router_gen.go"])
		group := string(session.outputs[groupFile("history")])
		if strings.Contains(full, "app/views/errors") ||
			strings.Contains(group, "app/views/errors") != wantPage ||
			strings.Contains(group, "errorPages.MissingArchive") != wantPage {
			t.Fatal("only the selected controller package should import the page")
		}
	}
	writeSegmentRoutes(t, dir, plain)
	run(false)
	writeSegmentRoutes(t, dir, custom)
	for _, source := range []string{
		"", // Selected before the view exists.
		"{{ view Other() }}\n",
		"{{ view MissingArchive(year string) }}\n",
		"{{ view MissingArchive() }}\nFirst",
		"{{ view MissingArchive() }}\nSecond",
		"", // Deleted while the last successful output still exists.
	} {
		if source != "" {
			if err := os.WriteFile(file, []byte(source), 0644); err != nil {
				t.Fatal(err)
			}
		} else if err := os.Remove(file); err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		if strings.HasPrefix(source, "{{ view MissingArchive() }}") {
			run(true)
			continue
		}
		before := seedSnapshot(t, dir)
		err := session.Run(t.Context(), dir)
		if err == nil || !strings.Contains(err.Error(), "config/routes.go") ||
			!strings.Contains(err.Error(), "app/views/errors") || !strings.Contains(err.Error(), "MissingArchive()") {
			t.Fatalf("view %q: %v", source, err)
		}
		if !maps.Equal(before, seedSnapshot(t, dir)) {
			t.Fatal("bad route changed files")
		}
	}
	writeSegmentRoutes(t, dir, plain)
	run(false)
}

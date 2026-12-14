package generate

import (
	"bytes"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Compare every generated file in the blog. The independent boundary test
// checks the explicit target list and the standard generated header.
func blogTargets(t *testing.T) []string {
	t.Helper()
	var targets []string
	err := fs.WalkDir(os.DirFS("../../blog"), ".", func(name string, entry fs.DirEntry, err error) error {
		if err == nil && entry.Type().IsRegular() && strings.HasSuffix(name, "_gen.go") {
			targets = append(targets, name)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return targets
}

func copyBlog(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	targets := blogTargets(t)
	inputs := []string{"go.mod", "db/schema.json", "config/routes.go"}
	if _, err := os.Stat("../../blog/db/setup/setup.go"); err == nil {
		inputs = append(inputs, "db/setup/setup.go")
	} else if !os.IsNotExist(err) {
		t.Fatal(err)
	}
	for _, name := range targets {
		if strings.HasPrefix(name, "app/views/") {
			inputs = append(inputs, strings.TrimSuffix(name, "_gen.go")+".html")
		}
	}
	for _, name := range append(inputs, targets...) {
		src, err := os.ReadFile(filepath.Join("../../blog", name))
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(dir, name)
		if err = os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(path, src, 0644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestRegenerate(t *testing.T) {
	targets := blogTargets(t)
	dir := copyBlog(t)
	for _, name := range targets {
		if err := os.Remove(filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
	}
	if err := Run(t.Context(), dir); err != nil {
		t.Fatal(err)
	}
	for _, name := range targets {
		got, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Error(err)
			continue
		}
		want, err := os.ReadFile(filepath.Join("../../blog", name))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("stale %s, regenerated:\n%s", name, got)
		}
	}
}

func TestProtectUserFiles(t *testing.T) {
	dir := copyBlog(t)
	first := filepath.Join(dir, "app/models/comment_gen.go")
	if err := os.Remove(first); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "routes/paths_gen.go")
	const user = "package routes\n"
	if err := os.WriteFile(path, []byte(user), 0644); err != nil {
		t.Fatal(err)
	}
	if err := Check(t.Context(), dir); err == nil || !strings.Contains(err.Error(), "refusing to replace user file routes/paths_gen.go") {
		t.Fatalf("expected ownership error despite missing output, got %v", err)
	}
	if err := Run(t.Context(), dir); err == nil || !strings.Contains(err.Error(), "refusing") {
		t.Fatalf("unexpected result: %v", err)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != user {
		t.Fatalf("user file changed: %s %v", data, err)
	}
	if _, err := os.Stat(first); !os.IsNotExist(err) {
		t.Fatalf("wrote a partial batch: %v", err)
	}
}

func TestIdempotentAndRelocatable(t *testing.T) {
	dir := copyBlog(t)
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module sample.test/myapp\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := Run(t.Context(), dir); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "apptest/app_gen.go")
	data, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(data), "sample.test/myapp/internal/router") {
		t.Fatalf("%s: %v", data, err)
	}
	before, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := Run(t.Context(), dir); err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(path)
	if err != nil || !os.SameFile(before, after) || !before.ModTime().Equal(after.ModTime()) {
		t.Fatalf("rewrote identical output: %v", err)
	}
}

func TestCheckDrift(t *testing.T) {
	dir := copyBlog(t)
	const router = "internal/router/router_gen.go"
	submitted := seedSnapshot(t, dir)
	routes := strings.Replace(submitted["config/routes.go"], `"byline",`, "", 1)
	if routes == submitted["config/routes.go"] || !strings.Contains(submitted[router], `"byline"`) {
		t.Fatal("expected the blog to permit and bind byline")
	}
	if err := os.WriteFile(filepath.Join(dir, "config/routes.go"), []byte(routes), 0644); err != nil {
		t.Fatal(err)
	}
	model := filepath.Join(dir, "app/models/post_gen.go")
	if err := os.WriteFile(model, []byte(header+"package models\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(dir, "app/views/posts/show.html")); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(dir, "routes")); err != nil {
		t.Fatal(err)
	}
	check := func() error {
		t.Helper()
		stamp := time.Unix(1600000000, 0)
		if err := os.Chtimes(model, stamp, stamp); err != nil {
			t.Fatal(err)
		}
		before := seedSnapshot(t, dir)
		err := Check(t.Context(), dir)
		if !maps.Equal(before, seedSnapshot(t, dir)) {
			t.Fatal("check changed files")
		}
		if info, statErr := os.Stat(model); statErr != nil || !info.ModTime().Equal(stamp) {
			t.Fatalf("check touched model output: %v", statErr)
		}
		return err
	}
	const want = `generated files are out of date
update app/models/post_gen.go
remove app/views/posts/show_gen.go
update internal/router/router_gen.go
create routes/paths_gen.go
run go tool tram generate`
	if err := check(); err == nil || err.Error() != want {
		t.Fatalf("expected %q, got %v", want, err)
	}
	if _, err := os.Lstat(filepath.Join(dir, "routes")); !os.IsNotExist(err) {
		t.Fatalf("expected routes directory to stay absent, got %v", err)
	}
	if err := Run(t.Context(), dir); err != nil {
		t.Fatal(err)
	}
	if err := check(); err != nil {
		t.Fatalf("after repair: %v", err)
	}
	repaired := seedSnapshot(t, dir)[router]
	if !strings.Contains(repaired, `"reading_minutes"`) || strings.Contains(repaired, `"byline"`) {
		t.Fatal("expected the regenerated router to bind reading_minutes and omit byline")
	}
}

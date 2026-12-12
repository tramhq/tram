package generate

import (
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDockerfileProtectsEdits(t *testing.T) {
	for _, name := range []string{"Dockerfile", "dockerfile"} {
		t.Run(name, func(t *testing.T) {
			dir := copyBlog(t)
			if err := os.WriteFile(filepath.Join(dir, name), []byte("FROM myimage\n"), 0644); err != nil {
				t.Fatal(err)
			}
			before := seedSnapshot(t, dir)
			if err := Dockerfile(t.Context(), dir); err == nil || !strings.Contains(err.Error(), "refusing to replace Dockerfile") {
				t.Fatalf("expected refusal for %s, got %v", name, err)
			}
			if !maps.Equal(before, seedSnapshot(t, dir)) {
				t.Fatal("changed app on failure")
			}
		})
	}
}

func TestDockerfileProtectsSymlink(t *testing.T) {
	dir := copyBlog(t)
	path := filepath.Join(dir, "Dockerfile")
	if err := os.Symlink("missing", path); err != nil {
		t.Skip(err)
	}
	if err := Dockerfile(t.Context(), dir); err == nil || !strings.Contains(err.Error(), "refusing to replace Dockerfile") {
		t.Fatalf("expected refusal for symlink, got %v", err)
	}
	if target, err := os.Readlink(path); err != nil || target != "missing" {
		t.Fatalf("changed symlink: %q, %v", target, err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("expected missing target, got %v", err)
	}
}

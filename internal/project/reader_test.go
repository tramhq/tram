package project

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tramhq/tram/internal/generate"
)

func TestReaderStarter(t *testing.T) {
	t.Setenv("GOWORK", "off")
	t.Setenv("CGO_ENABLED", "0")
	t.Setenv("SOURCE_DATABASE_URL", "invalid://must-not-be-opened")
	t.Setenv("DATABASE_URL", "invalid://must-not-be-opened")
	parent := t.TempDir()
	if err := NewReader(t.Context(), parent, "travel_archive"); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(parent, "travel_archive")
	if _, err := os.Stat(filepath.Join(dir, "cmd/migrate")); !os.IsNotExist(err) {
		t.Fatalf("reader should have no migration command, stat returned %v", err)
	}
	if err := generate.Check(t.Context(), dir); err != nil {
		t.Fatal(err)
	}
	for file, want := range map[string]string{
		"README.md":                     "SOURCE_DATABASE_URL",
		"main.go":                       "db.OpenReader(",
		"app/controllers/pages_test.go": "apptest.NewReader(t)",
		"app/views/pages/index.html":    "app/controllers/pages_test.go",
	} {
		data, err := os.ReadFile(filepath.Join(dir, file))
		if err != nil || !strings.Contains(string(data), want) || strings.Contains(string(data), "go tool tram db:migrate") {
			t.Errorf("expected reader version of %s, got %s (%v)", file, data, err)
		}
	}
	cmd := exec.CommandContext(t.Context(), "go", "test", "./...")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("reader tests: %v\n%s", err, out)
	}
}

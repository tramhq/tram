package main

import (
	"errors"
	"io/fs"
	"os"
	"strings"
	"testing"
)

func TestMissingMigrationCommand(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, args := range [][]string{
		{"db:migrate"},
		{"generate", "scaffold", "Post", "title:string"},
		{"generate", "auth"},
		{"generate", "auth", "--keep-custom-startup"},
	} {
		err := run(t.Context(), args)
		if !errors.Is(err, fs.ErrNotExist) || !strings.Contains(err.Error(), "Readers") ||
			!strings.Contains(err.Error(), "restore cmd/migrate") {
			t.Errorf("%v: expected reader and recovery advice, got %v", args, err)
		}
	}
	if files, err := os.ReadDir("."); err != nil || len(files) != 0 {
		t.Fatalf("unexpected files after refusal: %v (%v)", files, err)
	}
}

func TestCustomMigrationCommand(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.MkdirAll("cmd/migrate", 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("cmd/migrate/upgrade.go", []byte("package main\nfunc main() {}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := requireMigrationCommand(); err != nil {
		t.Fatal(err)
	}
}

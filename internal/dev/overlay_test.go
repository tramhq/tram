package dev

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestBuildOverlay(t *testing.T) {
	t.Setenv("GOENV", "off")
	t.Setenv("GOFLAGS", `"-ldflags=-X main.note=hello -overlay=unused"`)
	dir := filepath.Join(t.TempDir(), "app with spaces")
	scratch := filepath.Join(dir, "tmp with spaces")
	for _, path := range []string{scratch, filepath.Join(dir, "views")} {
		if err := os.MkdirAll(path, 0700); err != nil {
			t.Fatal(err)
		}
	}
	write := func(name, data string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("main.go", "package main\nimport _ \"example.com/overlay/views\"\nfunc main(){}\n")
	write("go.mod", "module example.com/overlay\n\ngo 1.26\n")
	write("views/page.go", "package views\nvar _ = badGo\n//line index.html:7\nvar _ = badView\n")
	sources, err := inputs(t.Context(), dir, true)
	if err != nil {
		t.Fatal(err)
	}
	// A subsequent save must not change what this compile reads.
	write("views/page.go", "package views\nvar _ = nextEdit\n")
	var env builder
	compile := func() string {
		t.Helper()
		var log bytes.Buffer
		cmd := exec.CommandContext(t.Context(), "go", "build", "-o", filepath.Join(scratch, "app"))
		cmd.Dir = dir
		var timing commandTiming
		start := time.Now()
		if err := env.compile(t.Context(), cmd, scratch, sources, &log, &timing); err == nil {
			t.Fatal("expected compile error")
		}
		if timing.start.Before(start) || timing.end.Before(timing.start) || timing.end.After(time.Now()) {
			t.Fatalf("missing or misplaced go build interval: %+v", timing)
		}
		return filepath.ToSlash(log.String())
	}
	got := compile()
	if !strings.Contains(got, "views/page.go:2:") || !strings.Contains(got, "views/index.html:7:") || strings.Contains(got, ".src") {
		t.Fatalf("expected editable paths, got %q", got)
	}

	// A rename must remove the old file from both the private tree and
	// the overlay, even if the new directory resembles the manifest.
	if err := os.Rename(filepath.Join(dir, "views"), filepath.Join(dir, "overlay.json")); err != nil {
		t.Fatal(err)
	}
	write("main.go", "package main\nimport _ \"example.com/overlay/overlay.json\"\nfunc main(){}\n")
	sources, err = inputs(t.Context(), dir, true)
	if err != nil {
		t.Fatal(err)
	}
	if got := compile(); !strings.Contains(got, "overlay.json/page.go:2:") || !strings.Contains(got, "undefined: nextEdit") {
		t.Fatalf("rename lost: %q", got)
	}
	if _, err := os.Stat(filepath.Join(scratch, ".src", "views", "page.go")); !os.IsNotExist(err) {
		t.Fatalf("stale overlay source: %v", err)
	}

	env = builder{}
	write("custom", "package views\nvar _ = developerOverlay\n")
	write("chosen overlay.json", `{"Replace":{"overlay.json/page.go":"custom"}}`)
	t.Setenv("GOFLAGS", `"-overlay=chosen overlay.json"`)
	if got := compile(); !strings.Contains(got, "undefined: developerOverlay") || !strings.Contains(got, "using -overlay from GOFLAGS") {
		t.Fatalf("developer overlay lost: %q", got)
	}
}

func TestLinePaths(t *testing.T) {
	dir := t.TempDir()
	unchanged := "package views\nconst title = `\n//line fake.html:8\n/*line fake.html:2*/\n`\n//line :8:2\n//line " + filepath.Join(dir, "other.html") + ":4\n"
	src := unchanged + "/*line page.html:7*/var _ = title\n"
	want := unchanged + "/*line " + filepath.Join(dir, "page.html") + ":7*/var _ = title\n"
	if got := string(linePaths(dir, []byte(src))); got != want {
		t.Fatalf("line paths: got %q, want %q", got, want)
	}
}

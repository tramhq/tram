package dev

import (
	"context"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/fsnotify/fsnotify"
)

func TestWatchDirectories(t *testing.T) {
	parent := t.TempDir()
	root := filepath.Join(parent, "app")
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"vendor/sub", "node_modules/dir", "var/storage/files", ".git/logs", "other/var/storage"} {
		check(os.MkdirAll(filepath.Join(root, name), 0700))
	}
	check(os.Symlink("other", filepath.Join(root, "link")))
	stage := filepath.Join(parent, "stage")
	check(os.MkdirAll(filepath.Join(stage, "child"), 0700))
	check(os.WriteFile(filepath.Join(stage, "child/main.go"), []byte("package one"), 0600))
	stamp := time.Unix(1700000000, 0)
	check(os.Chtimes(filepath.Join(stage, "child/main.go"), stamp, stamp))

	check(os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/site\n"), 0600))
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	// Observe the real subscriptions, including replacements made by watch.
	opened := make(chan map[string]bool)
	open := func(ctx context.Context, dir string) sourceEvents {
		e := subscribe(ctx, dir)
		select {
		case opened <- e.dirs:
		case <-ctx.Done():
		}
		return e
	}
	var log diagnostics
	work, done := t.TempDir(), make(chan struct{})
	go func() {
		defer close(done)
		watch(ctx, root, work, newHandler(ctx, nil), &log, open)
	}()
	defer func() { cancel(); <-done }()

	dirs := func(extra ...string) {
		t.Helper()
		want := map[string]bool{".": true, "var": true, "other": true, "other/var": true, "other/var/storage": true}
		for _, name := range extra {
			want[name] = true
		}
		select {
		case got := <-opened:
			if got == nil {
				// Only skip when the backend itself cannot watch this tree.
				w, err := fsnotify.NewWatcher()
				if err != nil {
					t.Skip(err)
				}
				defer w.Close()
				for name := range want {
					if err := w.Add(filepath.Join(root, name)); err != nil {
						t.Skip(err)
					}
				}
			}
			if !maps.Equal(got, want) {
				t.Fatalf("watched %v, want %v", got, want)
			}
		case <-ctx.Done():
			t.Fatalf("missing subscription for %v", want)
		}
	}
	// No schema. Each accepted edit gives one diagnostic without invoking Go.
	attempts := func(want int) {
		t.Helper()
		for strings.Count(log.String(), "tram dev: generate:") != want {
			select {
			case <-ctx.Done():
				t.Fatalf("wanted %d attempts, got %s", want, log.String())
			case <-time.After(5 * time.Millisecond):
			}
		}
	}
	dirs()
	attempts(1)
	dest := filepath.Join(root, "new")
	check(os.Rename(stage, dest))
	dirs("new", "new/child")
	attempts(2)
	// The editor replaces the source while preserving size and timestamp.
	file := filepath.Join(dest, "child/main.go")
	replacement := filepath.Join(parent, "next")
	check(os.WriteFile(replacement, []byte("package two"), 0600))
	check(os.Chtimes(replacement, stamp, stamp))
	check(os.Rename(replacement, file))
	attempts(3)
	check(os.Rename(dest, stage))
	dirs()
	attempts(4)
}

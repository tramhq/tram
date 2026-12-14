package dev

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/fsnotify/fsnotify"
)

func TestWatchHints(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		dir, work := t.TempDir(), t.TempDir()
		file := filepath.Join(dir, "go.mod")
		save := func(text string) {
			t.Helper()
			if err := os.WriteFile(file, []byte("module example.com/"+text+"\n"), 0600); err != nil {
				t.Fatal(err)
			}
		}
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		// With no schema each attempt reports one error without invoking Go.
		var log diagnostics
		events := make(chan fsnotify.Event)
		failures := make(chan error)
		hints := sourceEvents{events: events, errors: failures}
		save("first")
		go watch(ctx, dir, work, newHandler(ctx, nil), &log, func(context.Context, string) sourceEvents { return hints })
		check := func(ms, want int) {
			t.Helper()
			time.Sleep(time.Duration(ms) * time.Millisecond)
			synctest.Wait()
			if got := strings.Count(log.String(), "tram dev: generate:"); got != want {
				t.Fatalf("expected %d attempts, got %d (%s)", want, got, log.String())
			}
		}
		check(55, 1)
		// An unannounced edit reveals a premature scan. Even a burst of
		// generated writes must wait for the regular reconciliation.
		save("other")
		for range 100 {
			events <- fsnotify.Event{Name: filepath.Join(dir, "page_gen.go"), Op: fsnotify.Write}
		}
		check(60, 1)
		check(50, 2)
		check(40, 2)

		save("third")
		events <- fsnotify.Event{Name: file, Op: fsnotify.Write}
		check(30, 3)
		check(40, 3)

		// A lost event on overflow needs an immediate scan, then normal
		// 25 ms polling, even without any further notifications.
		save("fourth")
		failures <- fsnotify.ErrEventOverflow
		check(10, 4)
		check(45, 4)
		save("fifth")
		check(30, 5)
	})
}

func TestWatchTestHint(t *testing.T) {
	dir := t.TempDir()
	event := fsnotify.Event{Name: filepath.Join(dir, "page_test.go"), Op: fsnotify.Write}
	if err := os.WriteFile(event.Name, nil, 0600); err != nil {
		t.Fatal(err)
	}
	var events sourceEvents
	if wake, _ := events.changed(dir, event, nil); wake {
		t.Fatal("test edit woke a healthy watcher")
	}
	tests := testFiles{}
	tests.observe(t.Context(), dir)
	tests.changed(dir)
	if err := os.Remove(event.Name); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if wake, reset := events.changed(dir, event, tests); !wake || reset {
			t.Fatal("repair must wake a comparison without resetting watches")
		}
		if edit, _, confirm := tests.changed(dir); edit || !confirm {
			t.Fatal("a write between observations must restart confirmation")
		}
	}
	if edit, _, _ := tests.changed(dir); !edit {
		t.Fatal("missed a settled deletion")
	}
}

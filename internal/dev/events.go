package dev

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/fsnotify/fsnotify"
)

// A zero value means poll on every tick. One watch per directory lets an
// editor replace the whole file without losing the next notification.
type sourceEvents struct {
	events <-chan fsnotify.Event
	errors <-chan error
	dirs   map[string]bool
	close  func() error
}

func (e *sourceEvents) stop() {
	if e.close != nil {
		e.close()
	}
	*e = sourceEvents{}
}

func subscribe(ctx context.Context, dir string) sourceEvents {
	w, err := fsnotify.NewWatcher()
	if err != nil {
		return sourceEvents{}
	}
	dirs := make(map[string]bool)
	// WalkDir visits each parent before reading its children.
	err = walkSources(ctx, os.DirFS(dir), func(name string, entry fs.DirEntry) error {
		if !entry.IsDir() {
			return nil
		}
		dirs[name] = true
		return w.Add(filepath.Join(dir, name))
	})
	if err != nil {
		// A partial subscription can miss whole trees. Return to polling.
		w.Close()
		return sourceEvents{}
	}
	return sourceEvents{w.Events, w.Errors, dirs, w.Close}
}

// A directory can arrive already full. Refresh the watches before reading
// sources, so subsequent saves in the new subtree can wake us too.
func (e sourceEvents) changed(dir string, event fsnotify.Event, tests testFiles) (wake, refresh bool) {
	name, err := filepath.Rel(dir, event.Name)
	name = filepath.ToSlash(name)
	if err != nil || skipSource(name) {
		return false, false
	}
	if event.Has(fsnotify.Create) {
		if info, err := os.Lstat(event.Name); err == nil && info.IsDir() {
			return true, true
		}
	}
	if e.dirs[name] && event.Has(fsnotify.Remove|fsnotify.Rename) {
		return true, true
	}
	if test, ok := tests[name]; ok {
		// Two observations of a missing file can straddle a replacement.
		// Confirm it again after the last event for this particular test.
		test.pending = test.before
		tests[name] = test
		return true, false
	}
	return watchedFile(name), false
}

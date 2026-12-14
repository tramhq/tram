package dev

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type sourceFile struct {
	hash [sha256.Size]byte
	info fs.FileInfo
	data []byte
}

type snapshot map[string]sourceFile

func (s snapshot) sameContents(other snapshot) bool {
	return maps.EqualFunc(s, other, func(a, b sourceFile) bool { return a.hash == b.hash })
}

var errSuperseded = errors.New("sources changed during build")

// Go reads the live tree. A save followed by an undo can leave a binary
// built from the intermediate version. Check identity and modification time
// too, but only around builds, so touching a file never triggers a reload.
func (s snapshot) superseded(ctx context.Context, dir string) bool {
	current, err := inputs(ctx, dir, true)
	return err != nil || !maps.EqualFunc(s, current, func(a, b sourceFile) bool {
		return a.hash == b.hash && a.info.ModTime().Equal(b.info.ModTime()) && os.SameFile(a.info, b.info)
	})
}

func ignoredEntry(name string) bool {
	return strings.HasPrefix(name, ".") || name == "vendor" || name == "node_modules"
}

func watchedFile(name string) bool {
	view, _ := path.Match("app/views/*/*.html", name)
	code := strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go") && !strings.HasSuffix(name, "_gen.go")
	return code || view || name == "db/schema.json" || name == "go.mod" || name == "go.sum"
}

// Generation can read through a link that WalkDir never follows. Only
// resettle an unexpected read if the next poll can actually see that path.
func addedSource(dir, name string) bool {
	if !watchedFile(name) {
		return false
	}
	for part := range strings.SplitSeq(name, "/") {
		if ignoredEntry(part) {
			return false
		}
		dir = filepath.Join(dir, part)
		info, err := os.Lstat(dir)
		if err != nil {
			return errors.Is(err, fs.ErrNotExist)
		}
		if info.Mode()&fs.ModeSymlink != 0 {
			return false
		}
	}
	return true
}

// The default upload directory can hold thousands of objects.
func skipSource(name string) bool {
	return name != "." && (name == "var/storage" || ignoredEntry(path.Base(name)))
}

func walkSources(ctx context.Context, source fs.FS, visit func(string, fs.DirEntry) error) error {
	return fs.WalkDir(source, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if skipSource(name) {
			if entry.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		return visit(name, entry)
	})
}

// Compare names and contents. An editor may replace a file without changing
// its timestamp or size. Never wake up on our own generated outputs.
func inputs(ctx context.Context, dir string, recordInfo bool) (snapshot, error) {
	source := os.DirFS(dir)
	files := make(snapshot)
	err := walkSources(ctx, source, func(name string, entry fs.DirEntry) error {
		if !entry.Type().IsRegular() {
			return nil
		}
		if watchedFile(name) {
			data, err := fs.ReadFile(source, name)
			if err != nil {
				return err
			}
			file := sourceFile{hash: sha256.Sum256(data)}
			if recordInfo {
				file.data = data
				file.info, err = entry.Info()
				if err != nil {
					return err
				}
			}
			files[name] = file
		}
		return nil
	})
	return files, err
}

// A poll can land between truncating a file and writing its new contents.
// Require two matching reads before building a change, even an empty file.
func settledInputs(ctx context.Context, dir string, last snapshot) (snapshot, error) {
	now, err := inputs(ctx, dir, false)
	for err == nil && (last == nil || !last.sameContents(now)) {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(5 * time.Millisecond):
		}
		previous := now
		now, err = inputs(ctx, dir, true)
		if previous.sameContents(now) {
			break
		}
	}
	return now, err
}

// Go checks test package declarations even when it never compiles the
// tests. Take these hints after generation, which can itself touch a
// package directory. They must never stop an otherwise good build.
type testFile struct {
	before, pending fs.FileInfo
}

type testFiles map[string]testFile

func (files testFiles) observe(ctx context.Context, dir string) {
	source := os.DirFS(dir)
	_ = walkSources(ctx, source, func(name string, entry fs.DirEntry) error {
		if !entry.Type().IsRegular() || !strings.HasSuffix(name, ".go") {
			return nil
		}
		parent := path.Dir(name)
		if _, seen := files[parent]; !seen {
			if info, err := fs.Stat(source, parent); err == nil {
				files[parent] = testFile{before: info}
			}
		}
		if _, seen := files[name]; !seen && strings.HasSuffix(name, "_test.go") {
			if info, err := entry.Info(); err == nil {
				files[name] = testFile{before: info, pending: info}
			}
		}
		return nil
	})
}

// Distinguish a test edit from a possible edit seen only in directory
// metadata. A SQLite journal can also touch the directory on every build.
func (files testFiles) changed(dir string) (test, directory, confirm bool) {
	for name, file := range files {
		after, err := os.Lstat(filepath.Join(dir, name))
		if file.before.IsDir() {
			delete(files, name)
			directory = directory || err != nil || !sameTestInput(file.before, after)
			continue
		}
		// Don't retry on every write to a busy test. Confirm just this
		// file on the next pass, without delaying other repairs.
		if err != nil {
			// Two consecutive missing observations confirm a deletion.
			if file.pending == nil {
				return true, false, false
			}
			confirm = true
		} else if !sameTestInput(file.before, after) {
			if file.pending != nil && sameTestInput(file.pending, after) {
				return true, false, false
			}
			confirm = true
		}
		files[name] = testFile{before: file.before, pending: after}
	}
	return false, directory, confirm
}

func watch(ctx context.Context, dir, work string, proxy *handler, log io.Writer, open func(context.Context, string) sourceEvents) {
	changes := open(ctx, dir)
	defer changes.stop()
	tick := time.NewTicker(25 * time.Millisecond)
	defer tick.Stop()
	var env builder
	defer os.RemoveAll(filepath.Join(work, ".src"))
	var last snapshot
	var retriedDirectory bool
	var readError string
	var previewShown bool
	var exited <-chan error
	var removals sync.WaitGroup
	defer func() {
		proxy.use(ctx, nil)
		proxy.retirements.Wait()
		removals.Wait()
	}()
	first := proxy.firstBuild
	for {
		previous := last
		test, directory, confirm := env.failedTests.changed(dir)
		if test || directory && !retriedDirectory {
			last = nil
		}
		now, err := settledInputs(ctx, dir, last)
		// Check promptly after a build too. A save may have landed during startup.
		dirty := err != nil || last == nil || !last.sameContents(now)
		if err != nil {
			if ctx.Err() == nil && err.Error() != readError {
				readError = err.Error()
				fmt.Fprintln(log, "tram dev: reading sources:", err)
			}
			last = nil
		} else if dirty {
			// Remember the inputs *before* generation and compilation. An edit
			// during the build will cause another pass, even on failure.
			last, readError = now, ""
			next, err := env.build(ctx, dir, work, proxy.public, log, &removals, now)
			retriedDirectory = directory && previous.sameContents(now)
			if err == errSuperseded {
				// Settle again even after an undo. The first GET keeps waiting
				// and a running app stays in place until a build finishes.
				last = nil
				continue
			}
			if err != nil {
				if ctx.Err() == nil {
					fmt.Fprintln(log, "tram dev:", err, "(waiting for an edit)")
				}
			} else {
				proxy.use(ctx, next)
				exited = next.done
				next.logReady(log)
				if link := next.previewURL(proxy.public); link != "" && !previewShown {
					fmt.Fprintln(log, "tram dev: mail preview", link)
					previewShown = true
				}
			}
		}
		if first != nil {
			close(first)
			first = nil
		}
		// Events can advance a scan and restart confirmation for one test.
		// Scan at least every five ticks for missed events and hard-link writes.
		var refresh bool
	wait:
		for ticks := 0; ; {
			select {
			case <-ctx.Done():
				return
			case err := <-exited:
				proxy.use(ctx, nil)
				exited = nil
				if ctx.Err() == nil {
					fmt.Fprintln(log, "tram dev: app exited:", err, "(waiting for an edit)")
				}
				break wait
			case event, ok := <-changes.events:
				if !ok {
					changes.stop()
					break wait
				}
				wake, reset := changes.changed(dir, event, env.failedTests)
				dirty = dirty || wake
				refresh = refresh || reset
			case <-changes.errors:
				changes.stop()
				break wait
			case <-tick.C:
				ticks++
				// Confirm a test repair on the next tick, even without a second event.
				if changes.events == nil || dirty || confirm || ticks >= 5 {
					break wait
				}
			}
		}
		if refresh && changes.events != nil {
			changes.stop()
			changes = open(ctx, dir)
		}
	}
}

// The live checks retain this log on failure. These phases exclude polling
// for the edit and waiting for the new HTTP response.
func (c *child) logReady(log io.Writer) {
	if cmd := c.goBuild; cmd != nil {
		ready := time.Now()
		swap := ready.Sub(c.started) - c.generation - c.buildTime - c.startup
		before := cmd.start.Sub(c.started.Add(c.generation))
		during := cmd.end.Sub(cmd.start)
		after := c.buildTime - before - during
		fmt.Fprintf(log, "tram dev: app ready (generate %v, build %v, startup %v, swap %v) [start %d ready %d] "+
			"[before go build %v, go build %v, after go build %v]\n",
			c.generation.Round(time.Millisecond), c.buildTime.Round(time.Millisecond), c.startup.Round(time.Millisecond),
			swap.Round(time.Millisecond), c.started.UnixNano(), ready.UnixNano(),
			before.Round(time.Millisecond), during.Round(time.Millisecond), after.Round(time.Millisecond))
		return
	}
	fmt.Fprintln(log, "tram dev: app ready")
}

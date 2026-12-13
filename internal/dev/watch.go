package dev

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path"
	"strings"
	"sync"
	"time"
)

type snapshot map[string][sha256.Size]byte

// Compare names and contents. An editor may replace a file without changing
// its timestamp or size. Never wake up on our own generated outputs.
func inputs(ctx context.Context, dir string) (snapshot, error) {
	source := os.DirFS(dir)
	files := make(snapshot)
	err := fs.WalkDir(source, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		// The default upload directory can hold thousands of objects.
		if name == "var/storage" && entry.IsDir() {
			return fs.SkipDir
		}
		if name != "." && (strings.HasPrefix(entry.Name(), ".") || entry.Name() == "vendor" || entry.Name() == "node_modules") {
			if entry.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		view, _ := path.Match("app/views/*/*.html", name)
		code := strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go") && !strings.HasSuffix(name, "_gen.go")
		if code || view || name == "db/schema.json" || name == "go.mod" || name == "go.sum" {
			data, err := fs.ReadFile(source, name)
			if err != nil {
				return err
			}
			files[name] = sha256.Sum256(data)
		}
		return nil
	})
	return files, err
}

// A poll can land between truncating a file and writing its new contents.
// Require two matching reads before building a change, even an empty file.
func settledInputs(ctx context.Context, dir string, last snapshot) (snapshot, error) {
	now, err := inputs(ctx, dir)
	for err == nil && (last == nil || !maps.Equal(last, now)) {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(5 * time.Millisecond):
		}
		previous := now
		now, err = inputs(ctx, dir)
		if maps.Equal(previous, now) {
			break
		}
	}
	return now, err
}

func watch(ctx context.Context, dir, work string, proxy *handler, log io.Writer) {
	tick := time.NewTicker(25 * time.Millisecond)
	defer tick.Stop()
	var env builder
	var last snapshot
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
		now, err := settledInputs(ctx, dir, last)
		if err != nil {
			if ctx.Err() == nil && err.Error() != readError {
				readError = err.Error()
				fmt.Fprintln(log, "tram dev: reading sources:", err)
			}
			last = nil
		} else if last == nil || !maps.Equal(last, now) {
			// Remember the inputs *before* generation and compilation. An edit
			// during the build will cause another pass, even on failure.
			last, readError = now, ""
			next, err := env.build(ctx, dir, work, proxy.public, log, &removals)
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
		select {
		case <-ctx.Done():
			return
		case err := <-exited:
			proxy.use(ctx, nil)
			exited = nil
			if ctx.Err() == nil {
				fmt.Fprintln(log, "tram dev: app exited:", err, "(waiting for an edit)")
			}
		case <-tick.C:
		}
	}
}

// The live checks retain this log on failure. These phases exclude polling
// for the edit and waiting for the new HTTP response.
func (c *child) logReady(log io.Writer) {
	if mode := os.Getenv("_TRAM_DEV_TIMINGS"); mode == "1" || mode == "trace" {
		ready := time.Now()
		swap := ready.Sub(c.started) - c.generation - c.buildTime - c.startup
		fmt.Fprintf(log, "tram dev: app ready (generate %v, build %v, startup %v, swap %v) [start %d ready %d]\n",
			c.generation.Round(time.Millisecond), c.buildTime.Round(time.Millisecond), c.startup.Round(time.Millisecond),
			swap.Round(time.Millisecond), c.started.UnixNano(), ready.UnixNano())
		return
	}
	fmt.Fprintln(log, "tram dev: app ready")
}

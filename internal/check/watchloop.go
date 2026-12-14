package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type liveCheck struct {
	checkRename, trace bool
}

func (c liveCheck) watchloop(ctx context.Context, dir string) error {
	tram, err := buildTram(ctx, dir)
	if err != nil {
		return err
	}
	if err := command(ctx, dir, tram, "db:migrate").Run(); err != nil {
		return err
	}
	return c.checkLiveEdits(ctx, dir, tram)
}

func liveEdits(ctx context.Context, dir, tram string) error {
	return liveCheck{}.checkLiveEdits(ctx, dir, tram)
}

// Both callers supply a disposable, migrated app. Only the running CLI
// regenerates, builds and restarts it. Keep the same URL for every request.
func (c liveCheck) checkLiveEdits(ctx context.Context, dir, tram string) error {
	mode := "1"
	if c.trace {
		if err := os.Mkdir(filepath.Join(dir, ".tram-watchtrace"), 0700); err != nil {
			return errors.New("cannot create private watchtrace directory")
		}
		mode = "trace"
	}
	return withDev(ctx, dir, tram, []string{"_TRAM_DEV_TIMINGS=" + mode}, func(ctx context.Context, s *server, log string) error {
		return c.checkSaves(ctx, dir, s, log)
	})
}

func withDev(ctx context.Context, dir, tram string, env []string, check func(context.Context, *server, string) error) (err error) {
	fmt.Println("$ tram dev")
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	log, err := os.CreateTemp(dir, "dev-*.log")
	if err != nil {
		return err
	}
	// CI interprets Go diagnostics as errors, even the ones we provoke.
	// Keep the complete development log available on every failure.
	defer func() {
		err = errors.Join(err, log.Close())
		if err != nil {
			output, readErr := os.ReadFile(log.Name())
			_, writeErr := os.Stderr.Write(output)
			err = errors.Join(err, readErr, writeErr)
		}
	}()
	cmd := command(ctx, dir, tram, "dev")
	cmd.Env = append(cmd.Env, env...)
	cmd.Stderr = log
	in, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	cmd.Cancel = in.Close
	cmd.WaitDelay = 5 * time.Second
	s, err := startCommand(cmd, cancel)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, in.Close(), cmd.Wait(), s.verifyStopped()) }()

	return check(ctx, s, log.Name())
}

func (c liveCheck) checkSaves(ctx context.Context, dir string, s *server, log string) (err error) {
	var timing error
	var target edit
	var totals []time.Duration
	// Preserve completed saves even if a later request or repair fails.
	defer func() { err = errors.Join(timing, target.report(totals), err) }()
	var controllerHeading string
	for _, target = range []edit{controllerEdit, viewEdit} {
		file := filepath.Join(dir, target.file)
		original, err := target.read(file)
		if err != nil {
			return err
		}
		if err := s.awaitHeading(ctx, target.html, target == controllerEdit); err != nil {
			return err
		}
		fmt.Println("tram dev save to HTTP:", target.file, "(first save by rename)")
		var lastHeading string
		for i := range 5 {
			changed, want := target.change(original)
			path := file
			if i == 0 {
				path += ".tmp"
			}
			save := time.Now()
			if err := os.WriteFile(path, changed, 0644); err != nil {
				return err
			}
			if path != file {
				if err := os.Rename(path, file); err != nil {
					return err
				}
			}
			written := time.Now()
			if err := s.awaitHeading(ctx, want, false); err != nil {
				return err
			}
			end := time.Now()
			lastHeading = want
			elapsed := end.Sub(save)
			totals = append(totals, elapsed)
			fmt.Printf("  %d: %v\n", i+1, elapsed.Round(time.Millisecond))

			if detail := slowLiveSave(log, save, written, end); detail != "" {
				fmt.Println(detail)
			}

			if c.trace {
				detail, err := traceBuild(dir, save, end)
				if err != nil {
					timing = errors.Join(timing, fmt.Errorf("%s save %d: %w", target.file, i+1, err))
					fmt.Println("    go build timings unavailable:", err)
				} else {
					fmt.Println(detail)
				}
			}

			// The fifth controller save must repair a broken build and
			// serve a new heading within the same budget.
			if target == controllerEdit && i == 3 {
				if err := s.breakBuild(ctx, file, changed, log, want); err != nil {
					return err
				}
			}
		}
		timing = errors.Join(timing, target.report(totals))
		totals = nil
		if target == controllerEdit {
			controllerHeading = lastHeading
			continue
		}

		// A fresh view can still be running with a stale controller.
		body, err := s.page(ctx, "/posts")
		if err != nil {
			return err
		}
		for _, want := range []string{controllerHeading, lastHeading} {
			if !strings.Contains(body, want) {
				return fmt.Errorf("GET /posts after view saves: wanted %q", want)
			}
		}
		if c.checkRename {
			return s.renameView(ctx, file, original, log)
		}
	}
	return nil
}

// Match the one successful reload inside this save, even after a failed
// build. Wall times cross processes only for diagnostics. The gate uses
// the check's monotonic clock and stops before reading the log.
func slowLiveSave(log string, save, written, end time.Time) string {
	elapsed := end.Sub(save)
	if elapsed < time.Second {
		return ""
	}
	write := written.Sub(save).Round(time.Millisecond)
	unavailable := fmt.Sprintf("    tram dev (write including rename %v, reload timings unavailable)", write)
	data, err := os.ReadFile(log)
	if err != nil || (end.Round(0).Sub(save.Round(0))-elapsed).Abs() > time.Millisecond {
		return unavailable
	}
	var detail string
	for line := range bytes.Lines(data) {
		if !bytes.HasPrefix(line, []byte("tram dev: app ready (")) {
			continue
		}
		_, stamps, ok := bytes.Cut(line, []byte(") [start "))
		var start, ready int64
		if !ok {
			continue
		}
		if _, err := fmt.Sscanf(string(stamps), "%d ready %d]", &start, &ready); err != nil || start < save.UnixNano() || start > end.UnixNano() {
			continue
		}
		if detail != "" || ready < start || ready > end.UnixNano() {
			return unavailable
		}
		detail = fmt.Sprintf("    tram dev (save to generation %v including write/rename %v, swap to HTTP %v)",
			time.Duration(start-save.UnixNano()).Round(time.Millisecond), write, time.Duration(end.UnixNano()-ready).Round(time.Millisecond))
	}
	if detail == "" {
		return unavailable
	}
	return detail
}

func (s *server) awaitHeading(ctx context.Context, want string, starting bool) error {
	if !starting {
		return s.awaitText(ctx, "/posts", want)
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	// Opening the announced URL must work on the first request. Only an
	// edit can legitimately serve the previous heading while it rebuilds.
	if err := s.get(ctx, "/posts", want); err != nil {
		return fmt.Errorf("first request to the announced URL: %w", err)
	}
	return nil
}

func (s *server) awaitText(ctx context.Context, path, want string) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	for {
		body, err := s.page(ctx, path)
		if err != nil {
			return err
		}
		if strings.Contains(body, want) {
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("waiting for %q: %w", want, ctx.Err())
		case <-time.After(5 * time.Millisecond):
		}
	}
}

func (s *server) breakBuild(ctx context.Context, file string, src []byte, log, lastGood string) error {
	if err := os.WriteFile(file, append(src, "\nvar _ = missingTramHeading\n"...), 0644); err != nil {
		return err
	}
	return s.expectUndefined(ctx, log, lastGood, "missingTramHeading")
}

// Exercise file removal on the same live server, outside the timed saves.
func (s *server) renameView(ctx context.Context, file string, original []byte, log string) error {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	renamed := filepath.Join(filepath.Dir(file), "collection.html")
	if err := os.Rename(file, renamed); err != nil {
		return err
	}
	save := func() (string, error) {
		changed, want := viewEdit.change(original)
		if err := os.WriteFile(renamed, changed, 0644); err != nil {
			return "", err
		}
		return want, s.awaitHeading(ctx, want, false)
	}
	lastGood, err := save()
	if err != nil {
		return fmt.Errorf("renamed view: %w", err)
	}
	if err := os.Remove(renamed); err != nil {
		return err
	}
	if err := s.expectUndefined(ctx, log, lastGood, "posts.Index"); err != nil {
		return err
	}
	if _, err := save(); err != nil {
		return fmt.Errorf("restored view: %w", err)
	}
	fmt.Println("  Confirmed view rename, deletion and recovery")
	return nil
}

func (s *server) expectUndefined(ctx context.Context, log, lastGood, symbol string) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	for {
		output, err := os.ReadFile(log)
		if err != nil {
			return err
		}
		for line := range bytes.Lines(output) {
			if !bytes.Contains(line, []byte("posts.go:")) || !bytes.Contains(line, []byte("undefined: "+symbol)) {
				continue
			}
			if err := s.get(ctx, "/posts", lastGood); err != nil {
				return fmt.Errorf("last good page during compile error: %w", err)
			}
			fmt.Printf("  Confirmed undefined %s in posts.go and the last good page. Repairing on next save.\n", symbol)
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("waiting for posts.go diagnostic about %s: %w", symbol, ctx.Err())
		case <-time.After(10 * time.Millisecond):
		}
	}
}

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/tramhq/tram/internal/dev"
)

type edit struct {
	file, literal, source, html string
}

var (
	controllerEdit = edit{"app/controllers/posts.go", "Posts", `"Posts"`, "<h1>Posts</h1>"}
	viewEdit       = edit{"app/views/posts/index.html", "New post", "<h2>New post</h2>", "<h2>New post</h2>"}
)

func devloop(ctx context.Context, dir string) error {
	return measure(ctx, dir, controllerEdit)
}

func viewloop(ctx context.Context, dir string) error {
	return measure(ctx, dir, viewEdit)
}

func (target edit) read(file string) ([]byte, error) {
	original, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	if bytes.Count(original, []byte(target.source)) != 1 {
		return nil, fmt.Errorf("expected one %q in %s", target.source, target.file)
	}
	return original, nil
}

func (target edit) change(original []byte) ([]byte, string) {
	title := fmt.Sprintf("%s %d", target.literal, time.Now().UnixNano())
	replacement := strings.Replace(target.source, target.literal, title, 1)
	want := strings.Replace(target.html, target.literal, title, 1)
	changed := bytes.Replace(original, []byte(target.source), []byte(replacement), 1)
	return changed, want
}

// Keep the graph beside its binary so the next build cannot overwrite
// or accidentally reuse these timings.
func buildGraphPath(binary string) string {
	return binary + ".json"
}

func measure(ctx context.Context, dir string, target edit) (err error) {
	file := filepath.Join(dir, target.file)
	original, err := target.read(file)
	if err != nil {
		return err
	}
	var tram string
	if isView(target.file) {
		tram, err = buildTram(ctx, dir)
		if err != nil {
			return err
		}
	}
	var env dev.BuildEnv
	build := func(binary string) error {
		cmd := command(ctx, dir, "go", "build", "-ldflags=-s -w", "-debug-actiongraph="+buildGraphPath(binary), "-o", binary, ".")
		env.Apply(ctx, cmd)
		return cmd.Run()
	}
	binary := filepath.Join(dir, "warm.exe")
	if err := build(binary); err != nil {
		return err
	}
	if err := command(ctx, dir, binary, "migrate").Run(); err != nil {
		return err
	}
	database := filepath.Join(dir, "test.sqlite3")
	current, err := start(ctx, dir, binary, database)
	if err != nil {
		return err
	}
	defer func() {
		if current != nil {
			err = errors.Join(err, current.stop(), current.verifyStopped())
		}
	}()
	if err := current.get(ctx, "/posts", target.html); err != nil {
		return err
	}
	var totals []time.Duration
	defer func() { err = errors.Join(target.report(totals), err) }()
	fmt.Println("Editing", target.file)
	fmt.Println("Save measures the source write. Build excludes link. Restart includes HTTP.")
	fmt.Println("      save    codegen      build       link    restart      total")
	for i := range 5 {
		changed, want := target.change(original)
		binary := filepath.Join(dir, fmt.Sprintf("edit%d.exe", i))
		save := time.Now()
		if err := os.WriteFile(file, changed, 0644); err != nil {
			return err
		}
		var generationStart time.Time
		if tram != "" {
			generationStart = time.Now()
			if err := command(ctx, dir, tram, "generate").Run(); err != nil {
				return err
			}
		}
		buildStart := time.Now()
		if err := build(binary); err != nil {
			return err
		}
		built := time.Now()
		previous := current
		current = nil
		if err := previous.stop(); err != nil {
			return err
		}
		current, err = start(ctx, dir, binary, database)
		if err == nil {
			err = current.get(ctx, "/posts", want)
		}
		end := time.Now()
		if err := errors.Join(err, previous.verifyStopped()); err != nil {
			return err
		}
		actions, err := readBuildTimes(buildGraphPath(binary))
		if err != nil {
			return err
		}
		times := actions.editTimes(save, generationStart, buildStart, built, end)
		totals = append(totals, times.total)
		fmt.Println(times)
		if detail := actions.slowBuild(times.total, buildStart, built); detail != "" {
			fmt.Println(detail)
		}
	}
	return nil
}

type editTimes struct {
	save, codegen, build, link, restart, total time.Duration
}

func (b buildTimes) editTimes(save, generationStart, buildStart, built, end time.Time) editTimes {
	if generationStart.IsZero() {
		// Controller edits go straight from saving the file to go build.
		generationStart = buildStart
	}
	times := editTimes{
		save:    generationStart.Sub(save),
		codegen: buildStart.Sub(generationStart),
		restart: end.Sub(built),
		total:   end.Sub(save),
	}
	if b.within(buildStart, built) {
		times.link = b.linkDone.Sub(b.linkStart)
		times.build = built.Sub(buildStart) - times.link
	}
	return times
}

func (e editTimes) String() string {
	build, link := "n/a", "n/a"
	if e.link > 0 {
		build = e.build.Round(time.Millisecond).String()
		link = e.link.Round(time.Millisecond).String()
	}
	return fmt.Sprintf("%10s %10s %10s %10s %10s %10s",
		e.save.Round(time.Millisecond), e.codegen.Round(time.Millisecond), build, link,
		e.restart.Round(time.Millisecond), e.total.Round(time.Millisecond))
}

func (target edit) report(totals []time.Duration) error {
	if len(totals) == 0 {
		return nil
	}
	ordered := slices.Clone(totals)
	slices.Sort(ordered)
	fmt.Printf("median %v, worst %v\n", ordered[len(ordered)/2].Round(time.Millisecond), ordered[len(ordered)-1].Round(time.Millisecond))
	return target.checkBudget(totals)
}

func (target edit) checkBudget(totals []time.Duration) error {
	// D29 keeps every measurement and HTTP assertion mandatory on every OS.
	if runtime.GOOS != "linux" {
		fmt.Printf("%s timings are informational. The one-second budget applies on Linux.\n", runtime.GOOS)
		return nil
	}
	var missed error
	for i, elapsed := range totals {
		if elapsed >= time.Second {
			missed = errors.Join(missed, fmt.Errorf("%s edit took at least one second (save %d, %v)", target.file, i+1, elapsed))
		}
	}
	return missed
}

// Go's action graph separates the linker from loading, checking the cache,
// compiling changed packages, and writing the executable. Fail if it changes.
type buildTimes struct {
	first, linkStart, linkDone time.Time
	installStart, installDone  time.Time
	multipleLinks              bool
}

func readBuildTimes(path string) (buildTimes, error) {
	var times buildTimes
	data, err := os.ReadFile(path)
	if err != nil {
		return times, errors.New("cannot read go build -debug-actiongraph")
	}
	var actions []struct {
		Mode                string
		TimeStart, TimeDone json.RawMessage
	}
	if err := json.Unmarshal(data, &actions); err != nil {
		return times, errors.New("invalid go build -debug-actiongraph")
	}
	var links, installs int
	for _, action := range actions {
		var start, done time.Time
		valid := (action.TimeStart == nil || start.UnmarshalJSON(action.TimeStart) == nil) &&
			(action.TimeDone == nil || done.UnmarshalJSON(action.TimeDone) == nil)
		if action.Mode == "link-install" {
			// This optional action follows link. Never let bad install data
			// change the first action or invalidate the existing breakdown.
			installs++
			if valid {
				times.installStart, times.installDone = start, done
			}
			continue
		}
		if !valid {
			return times, errors.New("invalid go build -debug-actiongraph")
		}
		if action.Mode == "link" {
			links++
			if !start.IsZero() && done.After(start) && times.linkStart.IsZero() {
				times.linkStart, times.linkDone = start, done
			}
		}
		if !start.IsZero() && (times.first.IsZero() || start.Before(times.first)) {
			times.first = start
		}
	}
	times.multipleLinks = links > 1
	if links != 1 || installs != 1 {
		times.installStart, times.installDone = time.Time{}, time.Time{}
	}
	if times.linkStart.IsZero() {
		return times, errors.New("missing link action in go build -debug-actiongraph")
	}
	return times, nil
}

// Graph timestamps use the wall clock. A clock adjustment must not
// produce negative intervals or change the monotonic save measurement.
func (b buildTimes) within(start, end time.Time) bool {
	return !b.first.Before(start) && !b.linkDone.After(end) && b.linkDone.Sub(b.linkStart) <= end.Sub(start)
}

func (b buildTimes) slowBuild(total time.Duration, start, end time.Time) string {
	if total < time.Second {
		return ""
	}
	if !b.within(start, end) {
		return "    go build timings unavailable (actions outside build interval)"
	}
	return b.buildDetail(start, end)
}

func (b buildTimes) buildDetail(start, end time.Time) string {
	detail := fmt.Sprintf("    go build (before first action %v, first action to link %v, link %v, after link %v)",
		b.first.Sub(start).Round(time.Millisecond), b.linkStart.Sub(b.first).Round(time.Millisecond),
		b.linkDone.Sub(b.linkStart).Round(time.Millisecond), end.Sub(b.linkDone).Round(time.Millisecond))

	// Round(0) strips the monotonic reading. Skip the optional split if
	// wall time and elapsed time differ by more than one displayed millisecond.
	wallTime := end.Round(0).Sub(start.Round(0))
	clockDrift := (wallTime - end.Sub(start)).Abs()
	if !b.installStart.Before(b.linkDone) && b.installDone.After(b.installStart) && !b.installDone.After(end) &&
		clockDrift <= time.Millisecond {
		detail += fmt.Sprintf(" (link to install %v, install %v, after install %v)",
			b.installStart.Sub(b.linkDone).Round(time.Millisecond), b.installDone.Sub(b.installStart).Round(time.Millisecond),
			end.Sub(b.installDone).Round(time.Millisecond))
	}
	return detail
}

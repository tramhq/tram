package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestEditTimes(t *testing.T) {
	const us = time.Microsecond
	start := time.Unix(0, 0)
	saved := start.Add(518_830 * us)
	build := saved.Add(52_960 * us)
	built := build.Add(562_610 * us)
	end := built.Add(11_525 * us)
	actions := buildTimes{first: build, linkStart: build.Add(200_000 * us), linkDone: build.Add(525_840 * us)}

	got := actions.editTimes(start, saved, build, built, end)
	want := editTimes{
		save: 518_830 * us, codegen: 52_960 * us, build: 236_770 * us,
		link: 325_840 * us, restart: 11_525 * us, total: 1_145_925 * us,
	}
	if got != want {
		t.Fatalf("got %#v, want %#v", got, want)
	}
	if row := strings.Join(strings.Fields(got.String()), " "); row != "519ms 53ms 237ms 326ms 12ms 1.146s" {
		t.Errorf("unexpected timing row %q", row)
	}
}

func TestBlockedControllerSaveCountsTowardBudget(t *testing.T) {
	start := time.Unix(0, 0)
	build := start.Add(600 * time.Millisecond)
	built := build.Add(390 * time.Millisecond)
	actions := buildTimes{first: build, linkStart: build.Add(100 * time.Millisecond), linkDone: built}
	for _, elapsed := range []time.Duration{time.Second - time.Nanosecond, time.Second} {
		got := actions.editTimes(start, time.Time{}, build, built, start.Add(elapsed))
		if got.save != 600*time.Millisecond || got.codegen != 0 || got.total != elapsed {
			t.Fatalf("unexpected controller timing %#v", got)
		}
		err := controllerEdit.report([]time.Duration{got.total, 500 * time.Millisecond, 550 * time.Millisecond})
		wantMiss := runtime.GOOS == "linux" && elapsed >= time.Second
		if (err != nil) != wantMiss {
			t.Errorf("elapsed %v, want miss %v, got %v", elapsed, wantMiss, err)
		}
	}
}

func TestSlowBuild(t *testing.T) {
	const graph = `[
        {"Mode":"link-install","TimeStart":"2026-01-01T00:00:00.850Z"},
        {"Mode":"link","TimeStart":"2026-01-01T00:00:00.500Z","TimeDone":"2026-01-01T00:00:00.800Z"},
        {"Mode":"build","TimeStart":"0001-01-01T00:00:00Z"},
        {"Mode":"build","TimeStart":"2026-01-01T00:00:00.400Z"},
        {"Mode":"future","TimeStart":"2026-01-01T00:00:00.125Z","Target":"/private/path"}
    ]`
	path := filepath.Join(t.TempDir(), "graph.json")
	if err := os.WriteFile(path, []byte(graph), 0600); err != nil {
		t.Fatal(err)
	}
	times, err := readBuildTimes(path)
	if err != nil {
		t.Fatal(err)
	}
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	end := start.Add(900 * time.Millisecond)
	if got := times.slowBuild(time.Second-time.Nanosecond, start, end); got != "" {
		t.Errorf("unexpected detail below the limit %q", got)
	}
	const want = "    go build (before first action 125ms, first action to link 375ms, link 300ms, after link 100ms)"
	if got := times.slowBuild(time.Second, start, end); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	early := start.Add(700 * time.Millisecond)
	row := times.editTimes(start.Add(-300*time.Millisecond), time.Time{}, start, early, early)
	if row.total != time.Second || strings.Count(row.String(), "n/a") != 2 {
		t.Errorf("expected unavailable build and link with original total, got %v", row)
	}
	if got := times.slowBuild(time.Second, start, early); !strings.Contains(got, "unavailable") {
		t.Errorf("reported timings outside build interval %q", got)
	}
}

func TestReadBuildTimesRejectsInvalidGraph(t *testing.T) {
	path := filepath.Join(t.TempDir(), "private-graph.json")
	for _, graph := range []string{
		"", // file missing
		"[",
		`[{"Mode":"link","TimeStart":"/private/path"}]`,
		`[{"Mode":"future","TimeStart":"2026-01-01T00:00:00Z","TimeDone":"2026-01-01T00:00:01Z"}]`,
		`[{"Mode":"link","TimeStart":"0001-01-01T00:00:00Z","TimeDone":"2026-01-01T00:00:01Z"}]`,
		`[{"Mode":"link","TimeStart":"2026-01-01T00:00:01Z","TimeDone":"2026-01-01T00:00:00Z"}]`,
	} {
		if graph != "" {
			if err := os.WriteFile(path, []byte(graph), 0600); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := readBuildTimes(path); err == nil || strings.Contains(err.Error(), "private") {
			t.Errorf("want error without paths for %q, got %v", graph, err)
		}
	}
}

func TestBuildGraphIsolation(t *testing.T) {
	dir := t.TempDir()
	const valid = `[{"Mode":"link","TimeStart":"2026-01-01T00:00:00Z","TimeDone":"2026-01-01T00:00:01Z"}]`
	for _, binary := range []string{"warm.exe", "edit0.exe", "edit1.exe"} {
		path := buildGraphPath(filepath.Join(dir, binary))
		if _, err := readBuildTimes(path); err == nil {
			t.Fatalf("%s accepted an earlier build's timings", binary)
		}
		if err := os.WriteFile(path, []byte(valid), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := readBuildTimes(path); err != nil {
			t.Fatal(err)
		}
	}
}

func TestSlowBuildInstall(t *testing.T) {
	const link = `{"Mode":"link","TimeStart":"2026-01-01T00:00:00.500Z","TimeDone":"2026-01-01T00:00:00.800Z"}`
	const install = `{"Mode":"link-install","TimeStart":"2026-01-01T00:00:00.850Z","TimeDone":"2026-01-01T00:00:00.870Z","Target":"/private/path"}`
	const aggregate = "    go build (before first action 500ms, first action to link 0s, link 300ms, after link 100ms)"
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	end := start.Add(900 * time.Millisecond)
	path := filepath.Join(t.TempDir(), "graph.json")
	for _, test := range []struct{ name, actions, want string }{
		{"complete", install, aggregate + " (link to install 50ms, install 20ms, after install 30ms)"},
		{"missing", `{"Mode":"build"}`, aggregate},
		{"duplicate install", install + "," + install, aggregate},
		{"duplicate link", install + "," + link, aggregate},
		{"before link ends", strings.Replace(install, ".850", ".750", 1), aggregate},
		{"reversed", strings.Replace(install, ".870", ".840", 1), aggregate},
		{"outside build", strings.Replace(install, ".870", ".901", 1), aggregate},
		{"malformed", strings.Replace(install, ".870", "/private/path", 1), aggregate},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := os.WriteFile(path, []byte("["+test.actions+","+link+"]"), 0600); err != nil {
				t.Fatal(err)
			}
			times, err := readBuildTimes(path)
			if err != nil {
				t.Fatal(err)
			}
			if got := times.slowBuild(time.Second, start, end); got != test.want {
				t.Errorf("got %q, want %q", got, test.want)
			}
			if got := times.slowBuild(time.Second-time.Nanosecond, start, end); got != "" {
				t.Errorf("unexpected detail below the limit %q", got)
			}
		})
	}
}

func TestReportPreservesEachMiss(t *testing.T) {
	err := controllerEdit.report([]time.Duration{time.Second + 1, time.Second - 1, time.Second})
	if runtime.GOOS != "linux" {
		if err != nil {
			t.Fatal(err)
		}
		return
	}
	if err == nil || !strings.Contains(err.Error(), "save 1, 1.000000001s") ||
		strings.Contains(err.Error(), "save 2") || !strings.Contains(err.Error(), "save 3, 1s") {
		t.Fatalf("expected both misses in save order with original durations, got %v", err)
	}
}

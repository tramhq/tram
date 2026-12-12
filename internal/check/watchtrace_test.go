package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestTraceBuild(t *testing.T) {
	save := time.Unix(1, 0)
	end := save.Add(900 * time.Millisecond)
	const link = `{"Mode":"link","TimeStart":"1970-01-01T00:00:01.400Z","TimeDone":"1970-01-01T00:00:01.700Z","Target":"/private/path"}`
	const graph = "[" + link + "]"
	const good = "1100000000-1800000000-700000000-build-1.json"
	for _, test := range []struct {
		name, file, data string
	}{
		{"success", good, graph},
		{"missing graph after warmup", "", ""},
		{"invalid graph", good, "private"},
		{"missing link", good, "[]"},
		{"duplicate link", good, "[" + link + "," + link + "]"},
		{"two builds", good, graph},
		{"invalid timestamp", "private.json", graph},
		{"clock drift", "1100000000-1800000000-698000000-build-1.json", graph},
		{"stale graph", good, strings.ReplaceAll(graph, "01.", "00.")},
		{"overlapping save", "900000000-1800000000-900000000-build-1.json", graph},
		{"after HTTP", "1100000000-2000000000-900000000-build-1.json", graph},
	} {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			work := filepath.Join(dir, ".tram-watchtrace")
			if err := os.Mkdir(work, 0700); err != nil {
				t.Fatal(err)
			}
			write := func(file, data string) {
				if err := os.WriteFile(filepath.Join(work, file), []byte(data), 0600); err != nil {
					t.Fatal(err)
				}
			}
			write("100000000-800000000-700000000-build-0.json", "unread")
			if test.file != "" {
				write(test.file, test.data)
			}
			if test.name == "two builds" {
				write("1100000000-1800000000-700000000-build-2.json", graph)
			}
			got, err := traceBuild(dir, save, end)
			if test.name == "success" {
				if err != nil || got != "    go build (before first action 300ms, first action to link 0s, link 300ms, after link 100ms)" {
					t.Fatalf("got %q, %v", got, err)
				}
			} else if got != "" || err == nil || strings.Contains(err.Error(), "private") {
				t.Fatalf("want error without paths, got %q, %v", got, err)
			}
		})
	}
}

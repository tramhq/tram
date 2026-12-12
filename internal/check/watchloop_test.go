package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSlowLiveSave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "dev.log")
	save := time.Unix(1, 0)
	written := save.Add(7 * time.Millisecond)
	end := save.Add(time.Second)
	if got := slowLiveSave(path, save, written, end.Add(-time.Nanosecond)); got != "" {
		t.Fatalf("unexpected detail below the limit %q", got)
	}
	const ready = "tram dev: app ready (generate 4ms, build 510ms, startup 7ms, swap 2ms) [start 1400000000 ready 1923000000]\n"
	const want = "    tram dev (save to generation 400ms including write/rename 7ms, swap to HTTP 77ms)"
	for _, test := range []struct{ log, want string }{
		{"tram dev: app ready (...) [start 1 ready 2]\nprivate diagnostic\n" + ready, want},
		{ready + ready, "unavailable"},
		{strings.Replace(ready, "1923000000", "2100000000", 1), "unavailable"},
		{strings.Replace(ready, "1923000000", "1100000000", 1), "unavailable"},
		{"tram dev: app ready (...) [start private", "unavailable"},
	} {
		if err := os.WriteFile(path, []byte(test.log), 0600); err != nil {
			t.Fatal(err)
		}
		got := slowLiveSave(path, save, written, end)
		if !strings.Contains(got, test.want) || strings.Contains(got, "private") {
			t.Errorf("got %q, want %q", got, test.want)
		}
	}
}

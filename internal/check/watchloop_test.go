package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"testing/synctest"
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
	const prefix = "tram dev: app ready (generate 4ms, build 510ms, startup 7ms, swap 2ms) [start 1400000000 ready 1923000000]"
	const ready = prefix + " [before go build 3ms, go build 505ms, after go build 2ms]\n"
	const want = "    tram dev (save to generation 400ms including write/rename 7ms, swap to HTTP 77ms)"
	for _, test := range []struct{ log, want string }{
		{prefix + "\n", want},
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

func TestViewSaveLosesControllerEdit(t *testing.T) {
	dir := t.TempDir()
	for _, target := range []edit{controllerEdit, viewEdit} {
		path := filepath.Join(dir, target.file)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(target.source), 0600); err != nil {
			t.Fatal(err)
		}
	}
	log := filepath.Join(dir, "dev.log")
	if err := os.WriteFile(log, []byte("posts.go:1: undefined: missingTramHeading\n"), 0600); err != nil {
		t.Fatal(err)
	}
	// Serve each edit as saved, but revert the controller when the view changes.
	app := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		controller, err := os.ReadFile(filepath.Join(dir, controllerEdit.file))
		if err != nil {
			t.Error(err)
			return
		}
		view, err := os.ReadFile(filepath.Join(dir, viewEdit.file))
		if err != nil {
			t.Error(err)
			return
		}
		title, _, _ := strings.Cut(string(controller), "\n")
		if string(view) != viewEdit.source {
			title = controllerEdit.source
		}
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte("<h1>" + strings.Trim(title, `"`) + "</h1>" + string(view)))
	}))
	defer app.Close()
	s := &server{url: app.URL, client: app.Client()}
	err := liveCheck{}.checkSaves(t.Context(), dir, s, log)
	if err == nil || !strings.Contains(err.Error(), "<h1>Posts ") {
		t.Fatalf("expected missing edited controller heading, got %v", err)
	}
}

type slowSave struct {
	file     string
	requests int
}

func (s *slowSave) RoundTrip(*http.Request) (*http.Response, error) {
	s.requests++
	switch s.requests {
	case 1: // Initial page.
	case 2:
		time.Sleep(time.Second + time.Nanosecond)
	default:
		return nil, errors.New("next request failed")
	}
	title, err := os.ReadFile(s.file)
	if err != nil {
		return nil, err
	}
	w := httptest.NewRecorder()
	w.Header().Set("Content-Type", "text/html")
	w.WriteString("<h1>" + strings.Trim(string(title), `"`) + "</h1>")
	return w.Result(), nil
}

func TestFailedRequestKeepsEarlierMiss(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, controllerEdit.file)
	if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(controllerEdit.source), 0600); err != nil {
		t.Fatal(err)
	}
	synctest.Test(t, func(t *testing.T) {
		s := &server{url: "http://example.invalid", client: &http.Client{Transport: &slowSave{file: file}}}
		err := liveCheck{}.checkSaves(t.Context(), dir, s, filepath.Join(dir, "dev.log"))
		if err == nil || !strings.Contains(err.Error(), "next request failed") {
			t.Fatalf("wanted HTTP failure, got %v", err)
		}
		if runtime.GOOS == "linux" && strings.Count(err.Error(), "save 1, 1.000000001s") != 1 {
			t.Fatalf("wanted exactly one earlier miss, got %v", err)
		}
	})
}

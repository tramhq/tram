package main

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/chromedp/chromedp"
)

func TestCommentStartupFailure(t *testing.T) {
	// Exercise both entry points without requiring Chrome.
	t.Setenv("CHROME_BIN", filepath.Join(t.TempDir(), "private-executable"))
	for path, page := range map[string]string{
		"/private-post":          "post page",
		"/private-post/comments": "discussion page",
	} {
		err := browserComment(t.Context(), &server{}, path)
		if err == nil {
			t.Fatal("missing Chrome executable should fail")
		}
		duration, ok := strings.CutPrefix(err.Error(), page+": starting Chrome (set CHROME_BIN for a custom executable) after ")
		if _, err := time.ParseDuration(duration); !ok || err != nil {
			t.Errorf("expected only the %s label, startup hint and duration", page)
		}
	}
}

func TestBrowserExpiredStartup(t *testing.T) {
	t.Setenv("CHROME_BIN", filepath.Join(t.TempDir(), "private-executable"))
	ctx, cancel := context.WithDeadline(t.Context(), time.Time{})
	defer cancel()
	err := withBrowser(ctx, func(context.Context) error {
		t.Fatal("unexpected navigation")
		return nil
	})
	if errors.Unwrap(err) != context.DeadlineExceeded {
		t.Fatal("expected only the deadline cause")
	}
	rest, prefix := strings.CutPrefix(err.Error(), "starting Chrome (browser connection not established) after ")
	elapsed, suffix := strings.CutSuffix(rest, ": context deadline exceeded")
	if _, err := time.ParseDuration(elapsed); !prefix || !suffix || err != nil {
		t.Fatal("expected only the startup step, duration and deadline")
	}
}

func TestBrowserStartupDeadline(t *testing.T) {
	err := fmt.Errorf("private browser output: %w", context.DeadlineExceeded)
	c := new(chromedp.Context)
	check := func(want string) {
		t.Helper()
		if got := browserStartupStep(c, err); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}

	check("starting Chrome (browser connection not established)")
	c.Browser = new(chromedp.Browser)
	check("starting Chrome (browser connected, finding or attaching tab)")
	c.Target = new(chromedp.Target)
	check("starting Chrome (tab attached, setting up tab)")
}

func TestBrowserStepFailure(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		time.Sleep(2 * time.Second)
		for _, cause := range []error{nil, context.DeadlineExceeded, chromedp.ErrPollingTimeout} {
			raw := errors.New("private browser output")
			want := "checking the reply after 2s"
			if cause != nil {
				raw = fmt.Errorf("private browser output: %w", cause)
				want += ": " + cause.Error()
			}
			err := browserStepFailure(t.Context(), start, "checking the reply", raw)
			if err.Error() != want || errors.Is(err, raw) || cause != nil && !errors.Is(err, cause) {
				t.Errorf("got %v, want only %q", err, want)
			}
		}
	})
}

func TestPublicationDiagnosticPath(t *testing.T) {
	if !blogPath.MatchString("/publications") || blogPath.MatchString("/publications/private") {
		t.Fatal("expected only the literal publication path in browser diagnostics")
	}
}

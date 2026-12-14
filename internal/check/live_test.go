package main

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/chromedp/cdproto/network"
)

type stalledProbes int

func (p *stalledProbes) RoundTrip(req *http.Request) (*http.Response, error) {
	*p++
	<-req.Context().Done()
	return nil, req.Context().Err()
}

// A plain context makes the DOM unavailable without launching Chrome.
// Advance the clock only while a probe waits for cancellation.
func TestReaderDiagnose(t *testing.T) {
	const history = "last fetch \"POST 303\", 2 snapshots, last had 2 replies, "
	for _, tc := range []struct {
		name     string
		budget   time.Duration
		requests stalledProbes
		want     string
	}{
		{"expired", 0, 0, history + "DOM and HTTP probes skipped (browser context deadline exceeded)"},
		{"canceled", time.Second, 0, history + "DOM and HTTP probes skipped (browser context canceled)"},
		{"expires during asset", 100 * time.Millisecond, 1, "DOM unavailable, " + history + "asset interrupted (browser context deadline exceeded), posts index skipped (browser context deadline exceeded)"},
		{"probe deadlines", time.Second, 2, "DOM unavailable, " + history + "asset context deadline exceeded, posts index context deadline exceeded"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				tab, cancel := context.WithTimeout(t.Context(), tc.budget)
				defer cancel()
				if tc.name == "canceled" {
					cancel()
				}
				var requests stalledProbes
				s := &server{url: "http://example.invalid", client: &http.Client{Transport: &requests}}
				r := reader{tab: tab, server: s, fetch: "POST 303", messages: []string{"", "<p data-tram-item>private draft<p data-tram-item>"}}
				if got := r.diagnose(); got != tc.want || requests != tc.requests {
					t.Errorf("got %q with %d requests, want %q with %d", got, requests, tc.want, tc.requests)
				}
			})
		})
	}
}

func TestFetchFailure(t *testing.T) {
	for _, tc := range []struct {
		reason   string
		canceled bool
		want     string
	}{
		{"net::ERR_INCOMPLETE_CHUNKED_ENCODING", false, " failed after 8ms (net::ERR_INCOMPLETE_CHUNKED_ENCODING, canceled=false)"},
		{"net::ERR_ABORTED", true, " failed after 8ms (net::ERR_ABORTED, canceled=true)"},
		{"net::ERR_ABORTED private draft", true, " failed after 8ms (unknown, canceled=true)"},
	} {
		failure := &network.EventLoadingFailed{ErrorText: tc.reason, Canceled: tc.canceled}
		if got := fetchFailure(failure, 8*time.Millisecond); got != tc.want {
			t.Errorf("got %q, want %q", got, tc.want)
		}
	}
}

func TestChecksIgnoreLiveEnvironment(t *testing.T) {
	t.Setenv("BLOG_LIVE", "database")
	t.Setenv("blog_live", "")
	for _, entry := range checkEnv() {
		key, _, _ := strings.Cut(entry, "=")
		if strings.EqualFold(key, "BLOG_LIVE") {
			t.Fatal("ordinary check inherited a live discussion setting")
		}
	}
}

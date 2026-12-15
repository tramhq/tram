package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestModelGrowthWaitsOnlyOnRejectedInput(t *testing.T) {
	const form = `<form autocomplete="off" method="post" action="/posts">`
	const alert = `<div role="alert">` + shortTitle + `</div>`
	const old = form + `<div role="alert">` + bodyRequired + `</div></form>`
	const stale = form + `<div class="error" role="alert">` + bodyRequired + `</div></form>`
	const changed = form + alert + `</form>`
	for _, tc := range []struct {
		name, body, first string
		status            int
		wantRequests      int32
		wantOK            bool
	}{
		{"rebuilding", "", old, 422, 2, true},
		{"ready", "First walk", changed, 422, 1, true},
		{"formerly valid input", "First walk", old, 422, 1, false},
		{"redirect", "", changed, 303, 1, false},
		{"wrong status", "", changed, 200, 1, false},
		{"echo", "", "<textarea>" + shortTitle + "</textarea>", 422, 1, false},
		{"two alerts", "", old + changed, 422, 1, false},
		{"template", "", "<template>" + changed + "</template>" + stale, 422, 1, false},
		{"hidden parent", "", "<main hidden>" + changed + "</main>" + stale, 422, 1, false},
		{"different form", "", `<form method="post" action="/notes">` + alert + "</form>" + stale, 422, 1, false},
		{"hidden alert", "", form + `<div role="alert" hidden>` + shortTitle + "</div></form>", 422, 1, false},
		{"truncated", "", changed, 422, 1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var requests atomic.Int32
			app := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "POST" || r.URL.Path != "/posts" || r.PostFormValue("title") != "Go" || r.PostFormValue("body") != tc.body {
					t.Error("wrong post request")
				}
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				if requests.Add(1) == 1 {
					if tc.name == "truncated" {
						w.Header().Set("Content-Length", "9999")
					}
					w.WriteHeader(tc.status)
					io.WriteString(w, tc.first)
					return
				}
				w.WriteHeader(422)
				io.WriteString(w, changed)
			}))
			defer app.Close()
			s := &server{url: app.URL, client: direct}
			err := s.checkPostAlert(t.Context(), "/posts", tc.body, shortTitle)
			if err != nil && (!strings.HasPrefix(err.Error(), "POST /posts: ") || strings.Count(err.Error(), "POST /posts") != 1) {
				t.Errorf("expected one request label, got %v", err)
			}
			if (err == nil) != tc.wantOK || requests.Load() != tc.wantRequests {
				t.Fatalf("%d requests, error %v", requests.Load(), err)
			}
		})
	}
}

func TestModelGrowthArticleTime(t *testing.T) {
	const article = "<article><time>Published at noon</time></article>"
	if got, err := postSignal(article, "time", "/posts"); err != nil || got != "Published at noon" {
		t.Fatalf("article time %q, error %v", got, err)
	}
	for _, page := range []string{
		"<aside><time>Published at noon</time></aside>",
		"<template>" + article + "</template>",
		"<div hidden>" + article + "</div>",
		article + `<article><time class="old">yesterday</time></article>`,
	} {
		if _, err := postSignal(page, "time", "/posts"); err == nil {
			t.Errorf("accepted %s", page)
		}
	}
}

func TestModelGrowthBudget(t *testing.T) {
	target := edit{file: "app/models/post.go"}
	err := target.checkBudget([]time.Duration{time.Second + 1, time.Second})
	if runtime.GOOS == "linux" && (err == nil || !strings.Contains(err.Error(), "save 1, 1.000000001s") || !strings.Contains(err.Error(), "save 2, 1s")) {
		t.Fatalf("expected both model saves with original durations, got %v", err)
	}
}

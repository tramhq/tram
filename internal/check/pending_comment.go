package main

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"strings"
	"sync/atomic"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/tramhq/tram/db"
)

// Turbo can finish submitting when the redirected GET starts, before it
// replaces the form. Leave the first byte in Chrome and hold back the rest.
func pendingComment(ctx context.Context, deploy, binary, database string) (err error) {
	s, err := start(ctx, deploy, binary, database)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, s.stop(), s.verifyStopped()) }()

	path, err := publish(ctx, s, url.Values{})
	if err != nil {
		return err
	}
	target, err := url.Parse(s.url)
	if err != nil {
		return err
	}
	app := httputil.NewSingleHostReverseProxy(target)
	pause, release := context.WithCancel(ctx)
	var posts atomic.Int32
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			posts.Add(1)
		}
		if r.Method != "GET" || r.URL.Path != path || posts.Load() != 1 {
			app.ServeHTTP(w, r)
			return
		}
		r.Header.Set("Accept-Encoding", "identity")
		page := httptest.NewRecorder()
		app.ServeHTTP(page, r)
		maps.Copy(w.Header(), page.Header())
		w.WriteHeader(page.Code)
		w.Write(page.Body.Next(1))
		w.(http.Flusher).Flush()
		select {
		case <-pause.Done():
		case <-r.Context().Done():
		}
		page.Body.WriteTo(w)
	}))

	browserErr := withBrowser(ctx, func(tab context.Context) error {
		return tryPendingComment(tab, proxy.URL+path, release)
	})
	release()
	proxy.Close()

	d, err := db.OpenReader(ctx, database)
	if err != nil {
		return errors.Join(browserErr, err)
	}
	defer d.Close()
	var total, first, next int
	if err := d.QueryRowContext(ctx, `SELECT count(*),
		count(*) FILTER (WHERE body='First reply'), count(*) FILTER (WHERE body='Next reply')
		FROM comments WHERE post_id=$1`, strings.TrimPrefix(path, "/posts/")).Scan(&total, &first, &next); err != nil {
		return errors.Join(browserErr, err)
	}
	if browserErr != nil {
		return fmt.Errorf("pending comment (%d POSTs, %d saved): %w", posts.Load(), total, browserErr)
	}
	if posts.Load() != 2 || total != 2 || first != 1 || next != 1 {
		return fmt.Errorf("expected one of each reply in two POSTs, got %d POSTs, %d saved (%d first, %d next)", posts.Load(), total, first, next)
	}
	fmt.Println("Verified the pending form links to the saved reply and resists edits and another click")
	return nil
}

func tryPendingComment(tab context.Context, address string, release func()) error {
	const field = chromedp.CSS("turbo-frame#comments textarea[name=body]")
	const checkbox = chromedp.CSS("turbo-frame#comments form input[type=checkbox]")
	const add = chromedp.CSS("turbo-frame#comments form button")
	if err := chromedp.Do(tab, chromedp.Navigate(address), chromedp.SendKeys(field, "First reply"),
		chromedp.Evaluate[chromedp.Void](`
			window.pending = { frame: document.querySelector("turbo-frame#comments"), field: document.activeElement }
			pending.collection = location.href + "/comments"
			// A maintainer can add a checkbox. It ignores readOnly. Leave it unnamed
			// so the generated controller receives exactly the original fields.
			pending.choice = document.createElement("input")
			pending.choice.type = "checkbox"
			// As with field names, IDs can shadow properties of the form.
			pending.choice.id = "elements"
			pending.field.form.querySelector("button").before(pending.choice)
			pending.choice.addEventListener("input", () => pending.toggled = true)
			pending.field.addEventListener("input", () => pending.edited = true)
			addEventListener("turbo:before-fetch-response", async ({detail: {fetchResponse}}) => {
				const response = fetchResponse.response
				const {value} = await response.clone().body.getReader().read()
				pending.started = response.redirected && response.ok && value.length === 1
			}, {once: true})
		`), chromedp.Click(add)); err != nil {
		return browserFailure(tab, "submitting the first reply")
	}
	if _, err := chromedp.Run(tab, chromedp.Poll[bool]("pending.started && pending.field.isConnected", chromedp.WithPollingTimeout(5*time.Second))); err != nil {
		return browserFailure(tab, "waiting for the first byte of the redirected reply page")
	}
	// Follow the recovery URL without taking focus away from the pending form.
	recovery, err := chromedp.Run(tab, chromedp.Evaluate[bool](`(async () => {
		const link = pending.field.form.querySelector('a[target="_blank"][rel~="noopener"]')
		if (!link?.innerText.trim() || link.href !== pending.collection || link.closest("[inert], [data-turbo-method]") ||
			!link.checkVisibility({opacityProperty: true, visibilityProperty: true}) || getComputedStyle(link).pointerEvents === "none") return false
		const page = await fetch(link.href)
		return page.ok && !page.redirected && (await page.text()).includes("First reply")
	})()`, chromedp.EvalAwaitPromise))
	if err != nil {
		return browserFailure(tab, "checking the pending form's link to the saved comments")
	}
	if err := chromedp.Do(tab, chromedp.Click(checkbox), chromedp.Click(field), chromedp.KeyEvent("!"), chromedp.Click(add)); err != nil {
		return browserFailure(tab, "trying to edit and submit again before the reply appears")
	}
	unchanged, err := chromedp.Run(tab, chromedp.Evaluate[struct{ Text, Checkbox bool }](`({
		Text: !pending.edited && pending.field.value === "First reply" &&
			pending.field.checkVisibility({opacityProperty: true, visibilityProperty: true}),
		Checkbox: !pending.toggled && !pending.choice.checked
	})`))
	release()
	if err != nil {
		return browserFailure(tab, "checking the pending reply")
	}
	if !recovery || !unchanged.Text || !unchanged.Checkbox {
		return fmt.Errorf("before the reply appeared: usable recovery link=%t, text visible and unchanged=%t, checkbox unchanged=%t",
			recovery, unchanged.Text, unchanged.Checkbox)
	}
	shown := func(want string) error {
		_, err := chromedp.Run(tab, chromedp.Poll[bool](`pending.frame === document.querySelector("turbo-frame#comments") &&
			!pending.frame.hasAttribute("busy") && pending.frame.querySelector("textarea").value === "" &&
			Array.from(pending.frame.querySelectorAll("article p"), p => p.innerText).sort().join("|") === "`+want+`"`,
			chromedp.WithPollingTimeout(5*time.Second)))
		if err != nil {
			return browserFailure(tab, "checking the saved replies in the original frame")
		}
		return nil
	}
	if err := shown("First reply"); err != nil {
		return err
	}
	if err := chromedp.Do(tab, chromedp.SendKeys(field, "Next reply"), chromedp.Click(add)); err != nil {
		return browserFailure(tab, "adding another reply after the first appeared")
	}
	return shown("First reply|Next reply")
}

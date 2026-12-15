package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
)

type savedReads struct {
	all, filtered atomic.Int32
}

// Route filtered reads to a second copy without changing the browser origin.
// Hold completed reads from that copy across sign-out and removal.
func savedOnTwoCopies(ctx context.Context, writer *server, binary, database, password, email, next, latest string) (err error) {
	reader, err := start(ctx, filepath.Dir(binary), binary, database, "BLOG_DIGEST_CRON=publication")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, reader.stop(), reader.verifyStopped()) }()

	var pending atomic.Pointer[delayedList]
	hold := func(label string) *delayedList {
		pause, release := context.WithCancel(ctx)
		d := &delayedList{label: label, ready: make(chan []byte, 1), resume: pause.Done(), release: release}
		pending.Store(d)
		return d
	}
	search := url.Values{"q": {searchTerm}, "replies": {"open"}}.Encode()
	var navigations atomic.Int32
	var reads savedReads
	proxy := httptest.NewServer(&httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			target := writer
			if r.In.Method == "GET" && r.In.URL.Path == "/bookmarks" {
				reads.all.Add(1)
				if r.In.URL.RawQuery == search {
					target = reader
					r.Out.Header.Set("Accept-Encoding", "identity")
					if r.In.Header.Get("Sec-Fetch-Dest") == "document" {
						navigations.Add(1)
					} else {
						reads.filtered.Add(1)
					}
				}
			}
			r.Out.URL.Scheme = "http"
			r.Out.URL.Host = strings.TrimPrefix(target.url, "http://")
		},
		ModifyResponse: func(res *http.Response) error {
			if "http://"+res.Request.URL.Host != reader.url || res.StatusCode != http.StatusOK {
				return nil
			}
			delay := pending.Swap(nil)
			if delay == nil {
				return nil
			}
			body, err := io.ReadAll(res.Body)
			res.Body.Close()
			res.Body = io.NopCloser(bytes.NewReader(body))
			if err != nil {
				return err
			}
			res.Header.Set("X-Tram-Check", delay.label)
			delay.ready <- body
			select {
			case <-delay.resume:
			case <-res.Request.Context().Done():
			}
			return nil
		},
	})
	defer proxy.Close()
	if err := withBrowser(ctx, func(tab context.Context) error {
		return savedPosts(tab, &server{url: proxy.URL}, password, email, next, latest, hold, &reads)
	}); err != nil {
		return err
	}
	// Original search, second tab, manual check, then at most one navigation per session change.
	if navigations.Load() > 6 {
		return errors.New("repeated navigation to the filtered saved list after switching accounts")
	}
	return nil
}

type delayedList struct {
	label   string
	ready   chan []byte
	resume  <-chan struct{}
	release context.CancelFunc
}

func (d *delayedList) wait(tab context.Context, email, post string) error {
	select {
	case body := <-d.ready:
		if !bytes.Contains(body, []byte(`href="`+post+`"`)) || !bytes.Contains(body, []byte(email)) {
			return errors.New("expected a saved story and its reader in the delayed response")
		}
		return nil
	case <-time.After(4 * time.Second):
		return errors.New("expected a fresh read of the submitted saved search on the second copy")
	case <-tab.Done():
		return tab.Err()
	}
}

func startSavedSearch(tab context.Context, address string) error {
	const field = chromedp.CSS("input[name=q]")
	if err := chromedp.Do(tab, chromedp.Navigate(address), chromedp.Clear(field), chromedp.SendKeys(field, "unfinished query")); err != nil {
		return browserFailure(tab, "editing the saved search in a second tab")
	}
	ok, err := chromedp.Run(tab, chromedp.Evaluate[bool](`(() => {
		window.savedURL = location.href
		window.editor = document.activeElement
		window.editor.setSelectionRange(2, 8, "backward")
		return document.body.innerText.includes("No matching posts.")
	})()`))
	if err != nil || !ok {
		return browserFailure(tab, "expected an empty filtered list before the other tab saved a post")
	}
	return nil
}

func checkSavedSearch(tab context.Context, email, title string) error {
	_, err := chromedp.Run(tab, chromedp.Poll[bool](fmt.Sprintf(`(() => {
		const titles = document.querySelectorAll("article h2 a")
		const wanted = %q
		return wanted ? titles.length === 1 && titles[0].innerText === wanted :
			!titles.length && document.body.innerText.includes("No matching posts.")
	})()`, title), chromedp.WithPollingTimeout(4*time.Second)))
	if err != nil {
		if title == "" {
			return browserFailure(tab, "removed post remained in the other tab's saved search")
		}
		return browserFailure(tab, "new save did not appear in the other tab's saved search")
	}
	ok, err := chromedp.Run(tab, chromedp.Evaluate[bool](fmt.Sprintf(`(() => {
		const q = document.activeElement
		return location.href === window.savedURL && document.body.innerText.includes("Signed in as " + %q) &&
			document.querySelector('input[name=replies]')?.value === "open" &&
			q === window.editor && q.matches("input[name=q]") && q.value === "unfinished query" &&
			q.selectionStart === 2 && q.selectionEnd === 8 && q.selectionDirection === "backward"
	})()`, email)))
	if err != nil || !ok {
		return browserFailure(tab, "expected a fresh read of the saved URL with account, filters, focused edit and backward selection intact")
	}
	return nil
}

// A separate client can save to this account without sending a browser hint.
// Open a tab in the same window. A new Chrome window can leave both visible.
func returnToSavedSearch(tab context.Context, s *server, email, password, post, title string, hold func(string) *delayedList, reads func() int32) error {
	other, err := login(tab, s, email, password)
	if err != nil {
		return browserFailure(tab, "signing in to save outside the browser")
	}
	path := post + "/saves"
	token, err := other.formToken(tab, path)
	if err != nil {
		return err
	}
	switchTab := func(hidden bool) error {
		wait, cancel := context.WithTimeout(tab, 4*time.Second)
		defer cancel()
		ok, err := chromedp.Run(wait, chromedp.Evaluate[bool](fmt.Sprintf(`new Promise(resolve => {
			const hide = %t
			if (document.hidden === hide) return resolve(false)
			document.addEventListener("visibilitychange", event => {
				resolve(event.isTrusted && document.hidden === hide)
			}, {once: true})
			if (hide) window.away = window.open("about:blank", "_blank")
			else away.close()
		})`, hidden), chromedp.EvalAwaitPromise))
		if err != nil || !ok {
			return browserFailure(tab, fmt.Sprintf("expected the saved search to switch to hidden=%t", hidden))
		}
		return nil
	}
	changeAndReturn := func(saved string) error {
		if _, err := other.post(tab, path, url.Values{"_csrf": {token}, "saved": {saved}}); err != nil {
			return err
		}
		return switchTab(false)
	}
	if n := reads(); n != 2 {
		return fmt.Errorf("expected two filtered reads for the save and removal hints, got %d", n)
	}
	if err := switchTab(true); err != nil {
		return err
	}
	if err := changeAndReturn("true"); err != nil {
		return err
	}
	if err := checkSavedSearch(tab, email, title); err != nil {
		return fmt.Errorf("returning to the saved search after an independent save: %w", err)
	}
	if n := reads(); n != 3 {
		return fmt.Errorf("expected one more filtered read on return, got %d total", n)
	}

	// Simulate a cached history restoration while the tab is still hidden.
	// The visibility transitions are real. Hold the restored list across removal.
	if err := switchTab(true); err != nil {
		return err
	}
	restore := hold("restore")
	defer restore.release()
	const hide = `dispatchEvent(new PageTransitionEvent("pagehide", {persisted: true}))`
	const show = `dispatchEvent(new PageTransitionEvent("pageshow", {persisted: true}))`
	if _, err := chromedp.Run(tab, chromedp.Evaluate[bool](hide+"\n"+show)); err != nil {
		return browserFailure(tab, "simulating a restored saved search")
	}
	if err := restore.wait(tab, email, post); err != nil {
		return err
	}
	if err := changeAndReturn("false"); err != nil {
		return err
	}
	if err := checkSavedRemoval(tab, restore, email, "unfinished query"); err != nil {
		return err
	}
	if n := reads(); n != 5 {
		return fmt.Errorf("expected two more filtered reads for history and return, got %d total", n)
	}

	// On a foreground Back, Chrome makes the tab visible before pageshow.
	// Only pageshow should read. Wait for the results it replaces.
	if _, err := chromedp.Run(tab, chromedp.Evaluate[bool](hide)); err != nil {
		return browserFailure(tab, "hiding the saved page before Back")
	}
	if err := switchTab(true); err != nil {
		return err
	}
	if err := switchTab(false); err != nil {
		return err
	}
	if _, err := chromedp.Run(tab, chromedp.Evaluate[bool](`window.beforeBack = document.getElementById("saved-results")
	`+show)); err != nil {
		return browserFailure(tab, "restoring the visible saved page")
	}
	if _, err := chromedp.Run(tab, chromedp.Poll[bool](`!beforeBack.isConnected`, chromedp.WithPollingTimeout(4*time.Second))); err != nil {
		return browserFailure(tab, "expected the restored page to replace its results")
	}
	if n := reads(); n != 6 {
		return fmt.Errorf("expected just one more filtered read on foreground Back, got %d total", n)
	}
	return nil
}

// Record even a brief return of the other account before the next login
// can replace it. A new document naturally drops the observer.
func checkPreviousReaderGone(tab context.Context, email string) error {
	// A sign-out can navigate the tab. Retry while Chrome switches documents.
	wait, cancel := context.WithTimeout(tab, 4*time.Second)
	defer cancel()
	for {
		ok, err := chromedp.Run(wait, chromedp.Evaluate[bool](fmt.Sprintf(`
			(() => {
				const exposed = () => document.body.innerText.includes(%q) ||
					document.querySelector("input[name=q]")?.value === "unfinished query" ||
					location.pathname === "/bookmarks" && document.body.innerText.includes(%q)
				if (document.readyState !== "complete" || !document.body.innerText.trim() || exposed()) return false
				if (window.sawOldReader) return false
				new MutationObserver(() => { if (exposed()) window.sawOldReader = true })
					.observe(document.body, {subtree: true, childList: true, attributes: true, characterData: true})
				return true
			})()
		`, email, searchTerm+" part 20")))
		if err == nil && ok {
			return nil
		}
		select {
		case <-wait.Done():
			return browserFailure(tab, "previous account, saved title or edit remained or returned after sign-out")
		case <-time.After(25 * time.Millisecond):
		}
	}
}

// The reader removed the only match before an earlier read finished.
// Wait for that response to reach Chrome before checking the title stays gone.
func checkSavedRemoval(tab context.Context, delayed *delayedList, email, query string) error {
	empty := fmt.Sprintf(`location.href === window.savedURL &&
		document.body.innerText.includes("Signed in as " + %q) &&
		document.querySelector("input[name=q]")?.value === %q &&
		!document.querySelector("article") && document.body.innerText.includes("No matching posts.")`, email, query)
	if _, err := chromedp.Run(tab, chromedp.Poll[bool](empty, chromedp.WithPollingTimeout(4*time.Second))); err != nil {
		return browserFailure(tab, "removal did not reach the returning reader while a list response was delayed")
	}
	// A superseded read may discard the body. Watch for its tagged headers.
	pending, received := context.WithCancel(tab)
	defer received()
	if err := chromedp.Listen(pending, func(event any) {
		if e, ok := event.(*network.EventResponseReceived); ok && e.Response.Headers["X-Tram-Check"] == delayed.label {
			received()
		}
	}); err != nil {
		return browserFailure(tab, "watching the delayed list response")
	}
	delayed.release()
	select {
	case <-pending.Done():
	case <-time.After(4 * time.Second):
		return browserFailure(tab, "expected Chrome to receive the delayed list response")
	}
	shown := `new Promise(resolve => requestAnimationFrame(() => resolve(` + empty + `)))`
	if ok, err := chromedp.Run(tab, chromedp.Evaluate[bool](shown, chromedp.EvalAwaitPromise)); err != nil || !ok {
		return browserFailure(tab, "delayed list response replaced the returning reader's empty search")
	}
	return nil
}

// The author edits on the other server while the reader keeps typing.
// Without a channel the reader must still be able to check the submitted URL.
func refreshSavedSearch(tab context.Context, author *server, address, post, title string, hold func(string) *delayedList, reads *savedReads) error {
	path := post + "/corrections"
	token, err := author.formToken(tab, path)
	if err != nil {
		return err
	}
	correct := func(revision, text string) error {
		_, err := author.post(tab, path, url.Values{"_csrf": {token}, "revision": {revision}, "title": {text}})
		return err
	}
	if err := correct("0", "Outside the search"); err != nil {
		return err
	}
	noChannel := page.AddScriptToEvaluateOnNewDocumentParams{Source: "delete window.BroadcastChannel"}
	if _, err := chromedp.Call(tab, page.AddScriptToEvaluateOnNewDocument, noChannel); err != nil {
		return err
	}
	if err := startSavedSearch(tab, address); err != nil {
		return err
	}
	ok, err := chromedp.Run(tab, chromedp.Evaluate[bool](fmt.Sprintf(`(() => {
		const button = document.getElementById("saved-refresh")
		return !document.hidden && !window.BroadcastChannel && button?.getClientRects().length &&
			button.innerText === "Refresh results" && button.parentElement.innerText.includes(%q)
	})()`, searchTerm)))
	if err != nil || !ok {
		return browserFailure(tab, "expected Refresh results beside the submitted search without BroadcastChannel")
	}
	refresh := func() error {
		return chromedp.Do(tab, chromedp.Click(chromedp.CSS("#saved-refresh")))
	}
	// Count even a second request for a different search or a full navigation.
	before, filtered := reads.all.Load(), reads.filtered.Load()
	checkReads := func(want int32) error {
		all, exact := reads.all.Load()-before, reads.filtered.Load()-filtered
		if all != want || exact != want {
			return fmt.Errorf("after refresh %d got %d list GETs, %d for the submitted search", want, all, exact)
		}
		return nil
	}
	if err := correct("1", title); err != nil {
		return err
	}
	if err := refresh(); err != nil {
		return err
	}
	if err := checkSavedSearch(tab, authorEmail, title); err != nil {
		return err
	}
	if err := checkReads(1); err != nil {
		return err
	}
	earlier := hold("refresh")
	defer earlier.release()
	if err := refresh(); err != nil {
		return err
	}
	if err := earlier.wait(tab, authorEmail, post); err != nil {
		return err
	}
	if err := checkSavedSearch(tab, authorEmail, title); err != nil {
		return err
	}
	if err := checkReads(2); err != nil {
		return err
	}
	if err := correct("2", "Outside the search"); err != nil {
		return err
	}
	if err := refresh(); err != nil {
		return err
	}
	if err := checkSavedRemoval(tab, earlier, authorEmail, "unfinished query"); err != nil {
		return err
	}
	if err := checkSavedSearch(tab, authorEmail, ""); err != nil {
		return err
	}
	if err := checkReads(3); err != nil {
		return err
	}
	return correct("3", title)
}

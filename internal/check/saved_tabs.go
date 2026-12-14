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
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"
)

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
	var navigations atomic.Int32
	proxy := httptest.NewServer(&httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			target := writer
			query := r.In.URL.Query()
			if r.In.Method == "GET" && r.In.URL.Path == "/bookmarks" &&
				query.Get("q") == searchTerm && query.Get("replies") == "open" {
				target = reader
				r.Out.Header.Set("Accept-Encoding", "identity")
				if r.In.Header.Get("Sec-Fetch-Dest") == "document" {
					navigations.Add(1)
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
		return savedPosts(tab, &server{url: proxy.URL}, password, email, next, latest, hold)
	}); err != nil {
		return err
	}
	// Original search, second tab, then at most one navigation per session change.
	if navigations.Load() > 5 {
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
		window.savedReads = () => performance.getEntriesByName(savedURL, "resource").length
		window.reads = savedReads()
		document.activeElement.setSelectionRange(2, 8, "backward")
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
		if (location.href !== window.savedURL || savedReads() <= window.reads) return false
		window.reads = savedReads()
		return document.body.innerText.includes("Signed in as " + %q) &&
			document.querySelector('input[name=replies]')?.value === "open" &&
			q.matches("input[name=q]") && q.value === "unfinished query" &&
			q.selectionStart === 2 && q.selectionEnd === 8 && q.selectionDirection === "backward"
	})()`, email)))
	if err != nil || !ok {
		return browserFailure(tab, "expected a fresh read of the saved URL with account, filters, focused edit and backward selection intact")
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

// The returning reader removed the only match before the sign-in read finished.
// Wait for that response to reach Chrome before checking the title stays gone.
func checkRemovalDuringLogin(tab context.Context, login *delayedList) error {
	empty := fmt.Sprintf(`location.href === window.savedURL &&
		document.body.innerText.includes("Signed in as " + %q) &&
		document.querySelector("input[name=q]")?.value === %q &&
		!document.querySelector("article") && document.body.innerText.includes("No matching posts.")`, authorEmail, searchTerm)
	if _, err := chromedp.Run(tab, chromedp.Poll[bool](empty, chromedp.WithPollingTimeout(4*time.Second))); err != nil {
		return browserFailure(tab, "removal did not reach the returning reader while the sign-in response was delayed")
	}
	// A superseded read may discard the body. Watch for its tagged headers.
	pending, received := context.WithCancel(tab)
	defer received()
	if err := chromedp.Listen(pending, func(event any) {
		if e, ok := event.(*network.EventResponseReceived); ok && e.Response.Headers["X-Tram-Check"] == login.label {
			received()
		}
	}); err != nil {
		return browserFailure(tab, "watching the delayed sign-in response")
	}
	login.release()
	select {
	case <-pending.Done():
	case <-time.After(4 * time.Second):
		return browserFailure(tab, "expected Chrome to receive the delayed sign-in response")
	}
	shown := `new Promise(resolve => requestAnimationFrame(() => resolve(` + empty + `)))`
	if ok, err := chromedp.Run(tab, chromedp.Evaluate[bool](shown, chromedp.EvalAwaitPromise)); err != nil || !ok {
		return browserFailure(tab, "delayed sign-in response replaced the returning reader's empty search")
	}
	return nil
}

package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
)

func live(ctx context.Context, dir string) error {
	return liveWithCache(ctx, dir)
}

func liveWithCache(ctx context.Context, dir string, env ...string) error {
	tram, err := buildTram(ctx, dir)
	if err != nil {
		return err
	}
	return withDeployment(ctx, dir, func(binary, database string) error {
		posts, err := deployedDiscussion(ctx, binary, database, env...)
		if err != nil {
			return fmt.Errorf("standalone: %w", err)
		}
		return withDev(ctx, dir, tram, append(env, "DATABASE_URL="+database), func(ctx context.Context, s *server, _ string) error {
			if err := s.awaitHeading(ctx, controllerEdit.html, true); err != nil {
				return err
			}
			return liveReaders(ctx, s, posts[1], posts[2], func(_, _, observer *reader) error {
				return liveReload(s, dir, observer)
			})
		})
	})
}

// Publish one fresh discussion per server and one unrelated post.
func deployedDiscussion(ctx context.Context, binary, database string, env ...string) (posts [3]string, err error) {
	s, err := start(ctx, filepath.Dir(binary), binary, database, env...)
	if err != nil {
		return posts, err
	}
	defer func() { err = errors.Join(err, s.stop(), s.verifyStopped()) }()
	password := rand.Text()
	author, token, err := signIn(ctx, s, binary, database, password)
	if err != nil {
		return posts, err
	}
	for i := range posts {
		posts[i], err = publish(ctx, author, url.Values{"_csrf": {token}})
		if err != nil {
			return posts, err
		}
	}
	err = liveReaders(ctx, s, posts[0], posts[2], func(post, comments, other *reader) error {
		if err := liveReconnect(post); err != nil {
			return fmt.Errorf("stream reconnect: %w", err)
		}
		if err := liveRollover(database, post, comments, other); err != nil {
			return fmt.Errorf("rolling discussion: %w", err)
		}
		if err := liveMaintenance(database, post, comments); err != nil {
			return err
		}
		return liveAuthor(author, token, password, post, comments, other)
	})
	return posts, err
}

// Control time and the network only in a disposable tab. The index loads
// the deployed stream module without opening a discussion of its own.
func liveReconnect(post *reader) error {
	tab, closeTab := chromedp.NewContext(post.tab, chromedp.WithNewBrowserContext())
	defer closeTab()
	index := reader{tab: tab, path: "/posts"}
	if err := chromedp.Do(tab, chromedp.Navigate(post.server.url+index.path)); err != nil {
		return err
	}
	return index.eval(`
		let now = 0, socket, sample;
		performance.now = () => now;
		Math.random = () => sample;
		const timers = new Map();
		let id = 0;
		window.setTimeout = (run, delay) => {
			timers.set(++id, {run, delay});
			return id;
		};
		window.clearTimeout = key => timers.delete(key);
		let connections = 0;
		function expectConnections(want) {
			if (connections !== want) throw Error("expected " + want + " new sockets, got " + connections);
			connections = 0;
		}
		window.WebSocket = class extends EventTarget {
			constructor() { super(); connections++; socket = this }
			close() { this.closed = true }
			fire(event) {
				this.dispatchEvent(event);
				this["on" + event.type]?.(event);
			}
		};

		const stream = document.createElement("tram-stream");
		stream.setAttribute("src", "/posts/1/comments");
		document.body.append(stream);
		// Handshake ms, open ms (null means refused), jitter sample, expected retry ms.
		for (const [handshake, lifetime, random, want] of [
			[0, 300, 0, 250],
			[0, 300, 0.5, 750],
			[9000, null, 0, 1000],
			[9000, 7999, 0.25, 2500],
			[0, 300, 0, 4000],
			[0, 300, 0.75, 7000],
			[0, 300, 0.99999, 7999],
			[0, 8000, 0.5, 375], // Stable even without a snapshot.
			[0, 300, 0, 500],
		]) {
			for (const [key, retry] of [...timers]) {
				timers.delete(key);
				now += retry.delay;
				retry.run();
			}
			expectConnections(1);
			now += handshake;
			if (lifetime !== null) {
				socket.fire(new Event("open"));
				if (lifetime < 8000) socket.fire(new MessageEvent("message", {
					data: '<turbo-stream action="update" target="replies"><template></template></turbo-stream>'
				}));
				now += lifetime;
			}
			sample = random;
			socket.fire(new CloseEvent("close"));
			expectConnections(0);
			const [retry] = timers.values();
			if (timers.size !== 1 || retry.delay !== want)
				throw Error("expected one retry at " + want + "ms, got " + timers.size + " at " + retry?.delay);
		}
		stream.remove();
		expectConnections(0);
		if (timers.size) throw Error("removed stream still retrying");
		document.body.append(stream);
		expectConnections(1);
		const old = socket;
		stream.setAttribute("src", "/posts/2/comments");
		expectConnections(1);
		if (!old.closed || old === socket) throw Error("source change kept the old handshake");
		old.fire(new CloseEvent("close"));
		if (timers.size) throw Error("old socket scheduled a retry");
		socket.fire(new CloseEvent("close"));
		if (timers.size !== 1 || [...timers.values()][0].delay !== 250) throw Error("replacement lost its first retry");
		dispatchEvent(new PageTransitionEvent("pagehide", {persisted: true}));
		expectConnections(0);
		if (timers.size) throw Error("hidden page still retrying");
		dispatchEvent(new PageTransitionEvent("pageshow", {persisted: true}));
		expectConnections(1);
		if (timers.size) throw Error("restored page kept a retry");
		stream.remove();
		expectConnections(0);
		if (!socket.closed) throw Error("removed stream leaked its handshake");
	`)
}

// Watch the wire independently of Turbo. A different page could silently
// discard an update addressed to an element it does not have.
type reader struct {
	tab    context.Context
	path   string
	server *server

	mu           sync.Mutex
	messages     []string
	sockets      int
	closed       int
	pageReads    int
	fetchID      network.RequestID
	fetch        string
	fetchStarted time.Time
}

func (r *reader) open(s *server) error {
	r.server = s
	ready := make(chan struct{})
	if err := chromedp.Listen(r.tab, func(event any) {
		r.mu.Lock()
		defer r.mu.Unlock()
		switch e := event.(type) {
		case *network.EventWebSocketCreated:
			r.sockets++
		case *network.EventWebSocketClosed:
			r.closed++
		case *network.EventWebSocketFrameReceived:
			r.messages = append(r.messages, string(e.Response.PayloadData))
			if len(r.messages) == 1 {
				close(ready)
			}
		case *network.EventRequestWillBeSent:
			switch e.Type {
			case network.ResourceTypeDocument, network.ResourceTypeFetch, network.ResourceTypeXHR:
				r.pageReads++
			}
			if e.Type == network.ResourceTypeFetch {
				if e.RedirectResponse != nil && e.RequestID == r.fetchID {
					r.fetch = fmt.Sprintf("%s %d in %v -> %s", r.fetch, e.RedirectResponse.Status,
						time.Since(r.fetchStarted).Round(time.Millisecond), e.Request.Method)
				} else {
					r.fetch = e.Request.Method
				}
				r.fetchID, r.fetchStarted = e.RequestID, time.Now()
			}
		case *network.EventResponseReceived:
			if e.RequestID == r.fetchID {
				r.fetch = fmt.Sprintf("%s %d", r.fetch, e.Response.Status)
			}
		case *network.EventLoadingFinished:
			if e.RequestID == r.fetchID {
				r.fetch += " in " + time.Since(r.fetchStarted).Round(time.Millisecond).String()
				r.fetchStarted = time.Time{}
			}
		case *network.EventLoadingFailed:
			if e.RequestID == r.fetchID {
				r.fetch += fetchFailure(e, time.Since(r.fetchStarted))
				r.fetchStarted = time.Time{}
			}
		}
	}); err != nil {
		return err
	}
	if err := chromedp.Do(r.tab, chromedp.Navigate(s.url+r.path)); err != nil {
		return err
	}
	if err := r.eval(`
		const frame = document.querySelector("turbo-frame#comments");
		window.discussion = {frame, heading: document.querySelector("h1"), url: location.href};
		if (!frame?.querySelector("textarea")) throw Error("missing reply form");`); err != nil {
		return err
	}
	select {
	case <-ready:
	case <-r.tab.Done():
		return r.tab.Err()
	case <-time.After(4 * time.Second):
		return fmt.Errorf("%s: missing initial WebSocket snapshot", r.path)
	}
	return nil
}

// A 422 is expected on invalid input. Distinguish an incomplete response
// from cancellation without printing arbitrary protocol error text.
func fetchFailure(e *network.EventLoadingFailed, elapsed time.Duration) string {
	reason := "unknown"
	switch e.ErrorText {
	case "net::ERR_ABORTED", "net::ERR_CONNECTION_CLOSED", "net::ERR_CONNECTION_RESET",
		"net::ERR_INCOMPLETE_CHUNKED_ENCODING", "net::ERR_CONTENT_LENGTH_MISMATCH", "net::ERR_TIMED_OUT":
		reason = e.ErrorText
	}
	return fmt.Sprintf(" failed after %v (%s, canceled=%t)", elapsed.Round(time.Millisecond), reason, e.Canceled)
}

func (r *reader) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.messages)
}

func (r *reader) eval(js string) error {
	_, err := chromedp.Run(r.tab, chromedp.Evaluate[bool]("(()=>{"+js+";return true})()"))
	if err != nil {
		return fmt.Errorf("%s: %w", r.path, err)
	}
	return nil
}

func (r *reader) submit(reply string) error {
	body, _ := json.Marshal(reply)
	return r.eval(`
		const field = discussion.frame.querySelector("textarea");
		discussion.submitted = field;
		field.value = ` + string(body) + `;
		field.form.requestSubmit();`)
}

func (r *reader) sees(replies ...string) error {
	return r.seesWithin(5*time.Second, replies...)
}

func (r *reader) seesWithin(timeout time.Duration, replies ...string) error {
	want, _ := json.Marshal(append([]string{}, replies...))
	_, err := chromedp.Run(r.tab, chromedp.Poll[bool](`(()=>{
		const d = window.discussion;
		if (!d || d.frame !== document.querySelector("turbo-frame#comments") ||
		    d.heading !== document.querySelector("h1") || d.url !== location.href)
			throw Error("replaced the page or discussion frame");
		if (window.injected || d.frame.querySelector("img,script")) throw Error("reply interpreted as markup");
		if (d.holding) {
			if (!d.release) return false;
			if (!d.submitted.isConnected) throw Error("live reply replaced an active form");
		} else if (d.frame.hasAttribute("busy") || d.submitted?.isConnected) return false;
		const actual = [...d.frame.querySelectorAll("p > time")].map(t => t.parentElement.textContent.slice(t.textContent.length));
		const want = `+string(want)+`;
		if (actual.length > want.length) throw Error("unexpected or repeated reply");
		return JSON.stringify(actual) === JSON.stringify(want);
	})()`, chromedp.WithPollingInterval(25*time.Millisecond), chromedp.WithPollingTimeout(timeout)))
	if err != nil {
		return fmt.Errorf("%s: expected %d replies: %w (%s)", r.path, len(replies), err, r.diagnose())
	}
	return nil
}

// Collect only counts and transport state. Keep drafts, cookies, response
// bodies and request parameters out of CI logs. Never retry the assertion.
func (r *reader) diagnose() string {
	r.mu.Lock()
	fetch, n := r.fetch, len(r.messages)
	if !r.fetchStarted.IsZero() {
		fetch += " pending for " + time.Since(r.fetchStarted).Round(time.Millisecond).String()
	}
	last := 0
	if n > 0 {
		last = strings.Count(r.messages[n-1], "<p data-tram-item")
	}
	r.mu.Unlock()
	history := fmt.Sprintf("last fetch %q, %d snapshots, last had %d replies", fetch, n, last)
	if err := r.tab.Err(); err != nil {
		return history + ", DOM and HTTP probes skipped (browser " + err.Error() + ")"
	}
	ctx, cancel := context.WithTimeout(r.tab, 500*time.Millisecond)
	defer cancel()
	dom, err := chromedp.Run(ctx, chromedp.Evaluate[string](`(() => {
		const d = window.discussion;
		return JSON.stringify({
			replies: d?.frame.querySelectorAll("p > time").length,
			busy: d?.frame.hasAttribute("busy"),
			submittedFormPresent: !!d?.submitted?.isConnected,
			holding: !!d?.holding,
			redirectHeld: !!d?.release && !!d.holding
		})
	})()`))
	if err != nil {
		dom = "unavailable"
	}
	// The embedded asset can still respond when a database read is stuck.
	// Probe the index so canceled probes and redirects have distinct paths.
	probe := func(path string) string {
		if err := r.tab.Err(); err != nil {
			return "skipped (browser " + err.Error() + ")"
		}
		ctx, cancel := context.WithTimeout(r.tab, 250*time.Millisecond)
		defer cancel()
		if _, err := r.server.expect(ctx, "GET", path, nil, 200); err != nil {
			if err := r.tab.Err(); err != nil {
				return "interrupted (browser " + err.Error() + ")"
			}
			if ctx.Err() != nil {
				return ctx.Err().Error()
			}
			return "failed"
		}
		return "OK"
	}
	return fmt.Sprintf("DOM %s, %s, asset %s, posts index %s",
		dom, history, probe("/_tram/streams.js"), probe("/posts"))
}

func liveReaders(ctx context.Context, s *server, post, other string, after func(*reader, *reader, *reader) error) error {
	return withBrowser(ctx, func(tab context.Context) error {
		// Close one real socket, keeping its retries off the discussion until
		// another reader has saved a reply. The application must reconnect itself.
		_, err := chromedp.Call(tab, page.AddScriptToEvaluateOnNewDocument, page.AddScriptToEvaluateOnNewDocumentParams{Source: `
		window.WebSocket = class extends WebSocket {
			constructor(url, ...args) {
				super(window.offline ? "ws://" + location.host + "/unavailable" : url, ...args);
				window.socket = this;
			}
		};`})
		if err != nil {
			return err
		}
		comments, closeComments := chromedp.NewContext(tab, chromedp.WithNewBrowserContext())
		defer closeComments()
		unrelated, closeOther := chromedp.NewContext(tab, chromedp.WithNewBrowserContext())
		defer closeOther()
		a := &reader{tab: tab, path: post}
		b := &reader{tab: comments, path: post + "/comments"}
		c := &reader{tab: unrelated, path: other}
		for _, r := range []*reader{a, b, c} {
			if err := r.open(s); err != nil {
				return err
			}
		}
		if err := discussionJourney(s, a, b, c); err != nil {
			return err
		}
		return after(a, b, c)
	})
}

func discussionJourney(s *server, a, b, c *reader) error {
	const first = "First <img src=x onerror=window.injected=true> & last"
	const second = "From the discussion"
	const fallback = "Submitted without a socket"
	const missed = "While disconnected"
	if err := b.submit("   "); err != nil {
		return err
	}
	if err := b.sees(); err != nil {
		return err
	}
	if a.count() != 1 {
		return errors.New("invalid reply triggered a broadcast")
	}
	if err := overlappingReplies(a, b, first, second); err != nil {
		return err
	}
	// The submitting page must still use its normal HTTP frame response.
	if err := a.submit(fallback); err != nil {
		return err
	}
	if err := a.sees(first, second, fallback); err != nil {
		return err
	}
	if err := b.sees(first, second, fallback); err != nil {
		return err
	}
	if err := b.submit(missed); err != nil {
		return err
	}
	if err := b.sees(first, second, fallback, missed); err != nil {
		return err
	}
	if err := a.sees(first, second, fallback); err != nil {
		return err
	}
	if err := a.eval("window.offline = false"); err != nil {
		return err
	}
	if err := a.sees(first, second, fallback, missed); err != nil {
		return err
	}
	if err := c.sees(); err != nil {
		return err
	}
	if c.count() != 1 {
		return fmt.Errorf("%s: received %d extra WebSocket messages for another post", c.path, c.count()-1)
	}
	for _, r := range []*reader{a, b, c} {
		if err := r.checkMessages(); err != nil {
			return err
		}
	}
	saved, err := s.page(a.tab, a.path)
	if err != nil {
		return err
	}
	for _, reply := range []string{first, second, fallback, missed} {
		if strings.Count(saved, html.EscapeString(reply)) != 1 {
			return fmt.Errorf("%s: expected one saved copy of %q", a.path, reply)
		}
	}
	fmt.Println("Verified live replies on both pages, preserved draft, validation, reconnect and post isolation")
	return nil
}

func overlappingReplies(a, b *reader, first, second string) error {
	if err := b.eval(`
		const d = discussion;
		d.alert = d.frame.querySelector("[role=alert]");
		if (!d.alert?.innerText) throw Error("missing inline validation");
		d.draft = d.frame.querySelector("textarea");
		d.draft.value = "Unfinished draft";
		d.draft.focus();
		d.draft.setSelectionRange(3, 3);`); err != nil {
		return err
	}
	// Hold the real redirect response until a newer reply has arrived.
	if err := a.eval(`
		discussion.holding = true;
		const fetch = window.fetch;
		window.fetch = async (...args) => {
			window.fetch = fetch;
			const response = await fetch(...args);
			await new Promise(resolve => discussion.release = resolve);
			return response;
		};`); err != nil {
		return err
	}
	if err := a.submit(first); err != nil {
		return err
	}
	if err := a.sees(first); err != nil {
		return err
	}
	if err := a.eval(`
		const field = discussion.submitted;
		field.focus();
		field.value = "Next draft";
		field.dispatchEvent(new Event("input", {bubbles: true}));
		field.setSelectionRange(2, 5);`); err != nil {
		return err
	}
	if err := b.sees(first); err != nil {
		return err
	}
	if err := b.eval(`
		const d = discussion;
		if (!d.alert.isConnected || !d.alert.innerText || document.activeElement !== d.draft ||
		    d.draft.value !== "Unfinished draft" || d.draft.selectionStart !== 3 || d.draft.selectionEnd !== 3)
			throw Error("live reply disturbed the draft, caret, focus or validation");`); err != nil {
		return err
	}
	if err := b.submit(second); err != nil {
		return err
	}
	if err := b.sees(first, second); err != nil {
		return err
	}
	if err := a.sees(first, second); err != nil {
		return err
	}
	// A reconnect must not conceal a rollback to the older HTTP snapshot.
	if err := a.eval(`
		window.offline = true;
		socket.close();
		discussion.holding = false;
		discussion.release();`); err != nil {
		return err
	}
	if err := a.sees(first, second); err != nil {
		return fmt.Errorf("after releasing the older frame response: %w", err)
	}
	return a.eval(`
		const field = discussion.frame.querySelector("textarea");
		if (field.value !== "Next draft" || document.activeElement !== field ||
		    field.selectionStart !== 2 || field.selectionEnd !== 5)
			throw Error("late response lost the next draft, selection or focus");`)
}

func (r *reader) checkMessages(privateTokens ...string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	id := strings.TrimSuffix(strings.TrimPrefix(r.path, "/posts/"), "/comments")
	for _, msg := range r.messages {
		for _, token := range privateTokens {
			if strings.Contains(msg, token) {
				return errors.New("stream included a private form token")
			}
		}
		if !strings.Contains(msg, `<turbo-stream action="update" target="post-`+id+`-replies">`) ||
			strings.Contains(msg, "<form") || strings.Contains(msg, "_csrf") || strings.Contains(msg, "<img") {
			return fmt.Errorf("%s: expected a public, escaped replies snapshot", r.path)
		}
	}
	return nil
}

func liveReload(s *server, dir string, observer *reader) (err error) {
	file := filepath.Join(dir, controllerEdit.file)
	original, err := controllerEdit.read(file)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.WriteFile(file, original, 0644)) }()
	changed, want := controllerEdit.change(original)
	if err := os.WriteFile(file, changed, 0644); err != nil {
		return err
	}
	if err := s.awaitHeading(observer.tab, want, false); err != nil {
		return err
	}
	reply := "After reload " + rand.Text()
	if err := saveReply(observer.tab, s, observer.path, reply); err != nil {
		return err
	}
	// A stream left on the retired worker waits for its five-second drain.
	if err := observer.seesWithin(4*time.Second, reply); err != nil {
		return fmt.Errorf("reconnecting after development edit: %w", err)
	}
	if err := awaitPreview(observer.tab, s, reply); err != nil {
		return err
	}
	fmt.Println("Verified live replies and mail preview after a development edit")
	return nil
}

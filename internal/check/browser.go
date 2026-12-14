package main

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
)

func withBrowser(ctx context.Context, check func(context.Context) error) error {
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.NoInheritEnv, chromedp.Env(checkEnv()...),
		chromedp.Flag("host-resolver-rules", "MAP * ~NOTFOUND, EXCLUDE 127.0.0.1"))
	if bin := os.Getenv("CHROME_BIN"); bin != "" {
		opts = append(opts, chromedp.ExecPath(bin))
	}
	alloc, closeBrowser := chromedp.NewExecAllocator(ctx, opts...)
	defer closeBrowser()
	// Chrome's protocol logs can contain page data and remote identifiers.
	tab, closeTab := chromedp.NewContext(alloc, chromedp.WithLogf(func(string, ...any) {}))
	defer closeTab()
	start := time.Now()
	tab, cancel := context.WithTimeout(tab, 25*time.Second)
	defer cancel()
	// Chrome starts lazily on the first action. Charge startup to the same
	// deadline, but distinguish it from the first navigation.
	if err := chromedp.Do(tab); err != nil {
		step := browserStartupStep(chromedp.FromContext(tab), err)
		return browserStepFailure(tab, start, step, err)
	}
	startup := time.Since(start)
	if err := check(tab); err != nil {
		return fmt.Errorf("browser elapsed %s (startup %s): %w", time.Since(start).Round(time.Millisecond), startup.Round(time.Millisecond), err)
	}
	return nil
}

// Read these milestones only after the first Do returns. chromedp sets
// Browser after connecting and Target before configuring the attached tab.
func browserStartupStep(c *chromedp.Context, err error) string {
	switch {
	case c.Target != nil:
		return "starting Chrome (tab attached, setting up tab)"
	case c.Browser != nil:
		return "starting Chrome (browser connected, finding or attaching tab)"
	case errors.Is(err, context.DeadlineExceeded):
		return "starting Chrome (browser connection not established)"
	default:
		return "starting Chrome (set CHROME_BIN for a custom executable)"
	}
}

// Never print or wrap the original error. Even a timeout can carry a URL,
// a JavaScript exception or browser process output.
func browserStepFailure(tab context.Context, start time.Time, step string, err error) error {
	message := fmt.Sprintf("%s after %s", step, time.Since(start).Round(time.Millisecond))
	for _, cause := range []error{
		context.DeadlineExceeded, context.Canceled, chromedp.ErrPollingTimeout,
		chromedp.ErrStartTimeout, chromedp.ErrTargetDetached, chromedp.ErrPageLoad,
	} {
		if errors.Is(err, cause) {
			return fmt.Errorf("%s: %w", message, cause)
		}
	}
	return browserFailure(tab, message)
}

// These forms navigate the whole page. A visible field can appear before
// navigation finishes. Keep the final document status for failed checks,
// but never print a browser error, form values or an untrusted redirect.
var blogPath = regexp.MustCompile(`^/(sessions|passwords|password_resets|publications|posts(/[1-9][0-9]*(/attachments)?)?)?$`)

func submitForm(tab context.Context, step string, next chromedp.CSS, actions ...chromedp.Action[chromedp.Void]) error {
	start := time.Now()
	res, err := chromedp.RunResponse(tab, actions...)
	if err != nil || res == nil {
		return browserStepFailure(tab, start, step+": form navigation failed", err)
	}
	path := "(unknown path)"
	if u, err := url.Parse(res.URL); err == nil && blogPath.MatchString(u.Path) {
		path = u.Path
	}
	if res.Status != 200 {
		return fmt.Errorf("%s: Chrome reached %s with HTTP %d", step, path, res.Status)
	}
	start = time.Now()
	if err := chromedp.Do(tab, chromedp.WaitVisible(next)); err != nil {
		return browserStepFailure(tab, start, fmt.Sprintf("%s: Chrome reached %s with HTTP %d but the expected control was not visible", step, path, res.Status), err)
	}
	return nil
}

func browserFailure(tab context.Context, step string) error {
	if err := tab.Err(); err != nil {
		return fmt.Errorf("%s: %w", step, err)
	}
	return errors.New(step)
}

// Exercise an actual deployed page. An HTTP client can follow a redirect
// into a matching frame even if the page cannot submit a form at all.
func browserComment(ctx context.Context, s *server, path string) error {
	err := withBrowser(ctx, func(tab context.Context) error {
		start := time.Now()
		if err := chromedp.Do(tab, chromedp.Navigate(s.url+path)); err != nil {
			return browserStepFailure(tab, start, "opening the page", err)
		}
		return checkOpenComment(tab, s, path)
	})
	if err != nil {
		return fmt.Errorf("%s: %w", commentPage(path), err)
	}
	return nil
}

func commentPage(path string) string {
	if strings.HasSuffix(path, "/comments") {
		return "discussion page"
	}
	return "post page"
}

func checkOpenComment(tab context.Context, s *server, path string) error {
	// Preserve object identities, not just the URL or the frame's id. Both
	// a full reload and a Turbo Drive body replacement must fail this check.
	start := time.Now()
	ready, err := chromedp.Run(tab, chromedp.Evaluate[bool](`(() => {
		const frame = document.querySelector('turbo-frame#comments');
		const field = frame?.querySelector('form textarea[name=body]');
		if (!field || !frame.querySelector('form button') ||
		    !customElements.get('turbo-frame') || !document.querySelector('h1')) return false;
		const resources = performance.getEntriesByType('resource');
		if (!resources.some(r => r.name === location.origin + '/_tram/turbo.js') ||
		    resources.some(r => new URL(r.name).origin !== location.origin)) return false;
		const check = window.tramCheck = { frame, heading: document.querySelector('h1'), url: location.href };

		// Begin correcting the rejected reply as soon as its field appears.
		// Turbo may still move focus on the next paint.
		new MutationObserver((_, observer) => {
			const next = frame.querySelector('form textarea[name=body]');
			if (!next || next === field || !frame.querySelector('[role=alert]')) return;
			observer.disconnect();
			check.correction = next;
			next.focus();
		}).observe(frame, { childList: true, subtree: true });
		frame.addEventListener('turbo:frame-render', () => check.rendered = true, { once: true });
		return true;
	})()`))
	if err != nil {
		return browserStepFailure(tab, start, "checking the reply form and local assets", err)
	}
	if !ready {
		return errors.New("expected a usable comment form in a Turbo Frame with local assets")
	}

	const field = chromedp.CSS("turbo-frame#comments form textarea[name=body]")
	const button = chromedp.CSS("turbo-frame#comments form button")
	submit := func(kind string, typeReply chromedp.Action[chromedp.Void], expected string) error {
		start := time.Now()
		if err := chromedp.Do(tab, typeReply, chromedp.Click(button)); err != nil {
			return browserStepFailure(tab, start, "submitting "+kind, err)
		}
		start = time.Now()
		ok, err := chromedp.Run(tab, chromedp.Poll[bool](`(() => {
			const check = window.tramCheck;
			if (!check || check.heading !== document.querySelector('h1') ||
			    check.frame !== document.querySelector('turbo-frame#comments') || check.url !== location.href)
				throw Error("submitting the comment replaced the page or frame");
			return !check.frame.hasAttribute('busy') && (`+expected+`);
		})()`, chromedp.WithPollingTimeout(5*time.Second)))
		if err != nil || !ok {
			return browserStepFailure(tab, start, "checking the inline response to "+kind+" in the original frame", err)
		}
		return nil
	}
	if err := submit("a blank reply", chromedp.SendKeys(field, "   "), `check.rendered && !!check.frame.querySelector('[role=alert]')`); err != nil {
		return err
	}
	focused, err := chromedp.Run(tab, chromedp.Evaluate[bool](`document.activeElement === tramCheck.correction`))
	if err != nil || !focused {
		return browserFailure(tab, "the correction field lost focus while rendering the validation error")
	}
	// Send keys to the focused control without refocusing the textarea.
	text := "Browser reply " + strconv.FormatInt(time.Now().UnixNano(), 10)
	if err := submit("a valid reply", chromedp.KeyEvent(text), `!check.frame.querySelector('[role=alert]') &&
		check.frame.innerText.includes(`+strconv.Quote(text)+`) && check.frame.querySelector("textarea").value === ""`); err != nil {
		return err
	}

	// A fresh HTTP request distinguishes a saved reply from a client-side echo.
	start = time.Now()
	page, err := s.page(tab, path)
	if err != nil {
		return browserStepFailure(tab, start, "fetching the page to verify the saved reply", err)
	}
	if count := strings.Count(page, text); count != 1 {
		return fmt.Errorf("expected one saved reply, got %d", count)
	}
	fmt.Println("Verified inline validation and one saved reply in the original browser frame on the", commentPage(path))
	return nil
}

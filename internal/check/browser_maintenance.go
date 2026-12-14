package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/tramhq/tram/db"
)

// Keep the original document open while two different processes take over
// the same address. Only the final process should have access to the journal.
func browserMaintenance(ctx context.Context, s *server, binary, database, path string) error {
	return withBrowser(ctx, func(tab context.Context) (err error) {
		guest := &reader{tab: tab, path: path}
		if err := guest.open(s); err != nil {
			return err
		}
		if err := guest.eval(`
			discussion.article = document.querySelector("article");
			discussion.field = discussion.frame.querySelector("textarea");
			discussion.field.style.height = "125vh";
			discussion.field.value = "Unfinished guest reply";`); err != nil {
			return err
		}

		if err := stopForMaintenance(s); err != nil {
			return err
		}
		addr := "ADDR=" + strings.TrimPrefix(s.url, "http://")
		dir := filepath.Dir(binary)
		pause, cancel := context.WithCancel(tab)
		cmd := command(pause, dir, binary, "maintenance")
		cmd.Env = []string{addr}
		paused, err := startCommand(cmd, cancel)
		if err != nil {
			return fmt.Errorf("starting blog maintenance: %w", err)
		}
		defer cancel()
		if _, err := paused.expect(tab, http.MethodGet, path, nil, http.StatusServiceUnavailable); err != nil {
			return errors.Join(err, paused.stop())
		}
		for attempt := 1; attempt <= 2; attempt++ {
			if err := tryPausedReply(guest); err != nil {
				return errors.Join(fmt.Errorf("maintenance attempt %d: %w", attempt, err), paused.stop())
			}
		}
		if err := chromedp.Do(tab, chromedp.SendKeys(chromedp.CSS("#comments textarea"), " Updated")); err != nil {
			return errors.Join(browserFailure(tab, "editing after the second warning"), paused.stop())
		}
		if err := stopForMaintenance(paused); err != nil {
			return err
		}

		next, err := start(tab, dir, binary, database, addr)
		if err != nil {
			return err
		}
		defer func() { err = errors.Join(err, next.stop(), next.verifyStopped()) }()
		fresh, closeTab := chromedp.NewContext(tab)
		defer closeTab()
		recovered := &reader{tab: fresh, path: path}
		if err := recovered.open(next); err != nil {
			return err
		}
		if err := recovered.sees(); err != nil {
			return err
		}
		if err := recovered.eval(`
			if (discussion.frame.querySelector("textarea").value ||
			    discussion.heading.textContent !== "Morning edition")
				throw Error("unexpected reply draft or story");`); err != nil {
			return err
		}

		// Copy only after confirming the story. SMTP is unset, so accepted
		// notifications remain in the queue for inspection.
		draft, err := chromedp.Run(tab, chromedp.Evaluate[string](`discussion.field.value`))
		if err != nil || draft != "Unfinished guest reply!! Updated" {
			return errors.New("could not recover the edited reply")
		}
		if err := recovered.submit(draft); err != nil {
			return err
		}
		if err := recovered.sees(draft); err != nil {
			return err
		}
		if err := guest.sees(draft); err != nil {
			return err
		}
		d, err := db.OpenReader(tab, database)
		if err != nil {
			return err
		}
		defer d.Close()
		var replies, notifications int
		if err := d.QueryRowContext(tab, `SELECT
			(SELECT count(*) FROM comments WHERE body LIKE $1),
			(SELECT count(*) FROM _tram_mail WHERE body LIKE $1)`, "%Unfinished guest reply%").Scan(&replies, &notifications); err != nil {
			return err
		}
		if replies != 1 || notifications != 1 {
			return fmt.Errorf("expected one recovered reply and notification, got %d replies and %d notifications", replies, notifications)
		}
		fmt.Println("Verified the maintenance warning on both attempts, preserved edits and one saved reply after restart")
		return nil
	})
}

func stopForMaintenance(s *server) error {
	if err := s.cmd.Process.Signal(syscall.SIGTERM); err != nil {
		return errors.Join(err, s.stop())
	}
	defer s.cancel()
	return errors.Join(s.cmd.Wait(), s.verifyStopped())
}

func tryPausedReply(guest *reader) error {
	// Edit after sending, before Turbo renders. On retry the previous alert
	// is still visible until this response's streams finish rendering.
	if err := guest.eval(`
		const d = discussion;
		d.refused = d.rendering = false;
		addEventListener("turbo:before-fetch-response", ({detail: {fetchResponse}}) => {
			d.field.value += "!";
			d.refused = fetchResponse.statusCode === 503 && !fetchResponse.redirected;
		}, {once: true});
		addEventListener("turbo:before-stream-render", () => d.rendering = true, {once: true});
		const button = d.frame.querySelector("button");
		button.scrollIntoView({block: "center"});
		button.click();`); err != nil {
		return err
	}
	_, err := chromedp.Run(guest.tab, chromedp.Poll[bool](`
		discussion.refused && discussion.rendering &&
		!document.querySelector("turbo-stream") && !discussion.frame.hasAttribute("busy")
	`, chromedp.WithPollingTimeout(4*time.Second)))
	if err != nil {
		return browserFailure(guest.tab, "expected a maintenance warning in a 503 stream without a redirect")
	}
	if err := guest.eval(`
		const d = discussion;
		const warnings = d.frame.querySelectorAll("[role=alert]");
		if (warnings.length !== 1 || !warnings[0].getClientRects().length ||
		    !/this attempt did not save your reply/i.test(warnings[0].innerText) || !/copy/i.test(warnings[0].innerText))
			throw Error("expected one visible warning to copy the unsaved reply");
		const rect = warnings[0].getBoundingClientRect();
		if (Math.max(rect.top, 0) >= Math.min(rect.bottom, innerHeight) ||
		    Math.max(rect.left, 0) >= Math.min(rect.right, innerWidth))
			throw Error("maintenance warning outside the viewport after resizing the reply field");
		if (d.article !== document.querySelector("article") || d.field !== d.frame.querySelector("textarea") ||
		    !d.field.getClientRects().length || d.field.matches(":disabled,[readonly]"))
			throw Error("expected the original article and editable draft");`); err != nil {
		return err
	}
	return guest.sees()
}

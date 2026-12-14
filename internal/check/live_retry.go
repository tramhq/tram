package main

import (
	"encoding/json"
	"fmt"

	"github.com/chromedp/chromedp"
)

// Leave the form in place after a successful POST, as if its response never
// reached Turbo. Retry from that form, then say the same thing on a new one.
func liveRetry(post, comments *reader, replies ...string) error {
	tab, closeTab := chromedp.NewContext(post.tab, chromedp.WithNewBrowserContext())
	defer closeTab()
	guest := &reader{tab: tab, path: post.path}
	if err := guest.open(post.server); err != nil {
		return err
	}
	const body = "I agree"
	if err := guest.postWithoutNavigation(body); err != nil {
		return err
	}
	replies = append(replies, body)
	if err := comments.sees(replies...); err != nil {
		return err
	}
	for i, step := range []string{"retry", "fresh form"} {
		if i == 1 {
			replies = append(replies, body)
		}
		if err := guest.submit(body); err != nil {
			return err
		}
		// Count after the HTTP frame replacement. The live list may already
		// look right before the retry is processed.
		n, err := chromedp.Run(tab, chromedp.Poll[int](`
			discussion.submitted.isConnected ? 0 :
			discussion.frame.querySelectorAll("[data-tram-item]").length`))
		if err != nil {
			return fmt.Errorf("%s: waiting for frame replacement: %w", step, err)
		}
		if n != len(replies) {
			return fmt.Errorf("%s: expected %d replies after frame replacement, got %d", step, len(replies), n)
		}
		if err := guest.eval(`if (discussion.frame.querySelector("[role=alert]") || discussion.frame.querySelector("textarea").value)
			throw Error("expected an empty form after saving")`); err != nil {
			return err
		}
		for _, r := range []*reader{guest, comments} {
			if err := r.sees(replies...); err != nil {
				return fmt.Errorf("%s: %w", step, err)
			}
		}
	}
	// If a retry changes the words, keep both the rejected submission
	// and the next edit made while the conflict response is in flight.
	const saved, rejected, edit = "One more", "A correction", "Still editing"
	if err := guest.postWithoutNavigation(saved); err != nil {
		return err
	}
	if err := guest.rejectWhileEditing(comments.path, rejected, edit); err != nil {
		return err
	}
	for _, r := range []*reader{guest, comments} {
		if err := r.sees(append(replies, saved)...); err != nil {
			return err
		}
	}
	if err := guest.seesDrafts([]string{rejected, edit}); err != nil {
		return fmt.Errorf("edited retry: %w", err)
	}
	fmt.Println("Verified one reply on retry, a second from a fresh form and both drafts after a conflict")
	return nil
}

func (r *reader) postWithoutNavigation(body string) error {
	value, _ := json.Marshal(body)
	ok, err := chromedp.Run(r.tab, chromedp.Evaluate[bool](`(async () => {
		const field = discussion.frame.querySelector("textarea");
		field.value = `+string(value)+`;
		const form = field.form;
		const response = await fetch(form.action, {
			method: form.method, body: new URLSearchParams(new FormData(form))
		});
		return response.redirected && response.ok && response.url === location.href;
	})()`, chromedp.EvalAwaitPromise))
	if err != nil || !ok {
		return browserFailure(r.tab, "expected a redirect before retrying the reply")
	}
	return nil
}

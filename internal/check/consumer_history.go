package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"slices"

	"github.com/chromedp/chromedp"
)

// These public forms stay available after installing auth. An unfinished
// post or reply must not follow a reader across a change of account.
func journalHistory(ctx context.Context, s *server, binary, database, post, password string) error {
	const second = "second@example.test"
	next := rand.Text()
	if _, err := addAndSignIn(ctx, s, binary, database, "account:add", second, next); err != nil {
		return err
	}
	err := withBrowser(ctx, func(tab context.Context) error {
		// Only /sessions identifies the current reader in the scaffolded journal.
		signIn := func(email, secret string) error {
			if err := chromedp.Do(tab, chromedp.Navigate(s.url+"/sessions")); err != nil {
				return browserFailure(tab, "opening journal sign-in")
			}
			return submitForm(tab, "signing in to the journal", "input[name=title]",
				chromedp.SendKeys(chromedp.CSS("input[name=email]"), email),
				chromedp.SendKeys(chromedp.CSS("input[name=password]"), secret),
				chromedp.Click(chromedp.CSS(`form[action="/sessions"] button`)))
		}
		signedIn := func(email string) error {
			if err := chromedp.Do(tab, chromedp.Navigate(s.url+"/sessions")); err != nil {
				return browserFailure(tab, "opening journal sign-out")
			}
			ok, err := chromedp.Run(tab, chromedp.Evaluate[bool](fmt.Sprintf(`document.body.innerText.includes("Signed in as " + %q)`, email)))
			if err != nil || !ok {
				return browserFailure(tab, "wrong signed-in journal reader")
			}
			return nil
		}
		if err := signIn(authorEmail, password); err != nil {
			return err
		}
		const body = chromedp.CSS("textarea[name=body]")
		if err := chromedp.Do(tab,
			chromedp.SendKeys(chromedp.CSS("input[name=title]"), "Unsent title"),
			chromedp.SendKeys(body, "Unsent post"),
			chromedp.Navigate(s.url+post),
			chromedp.SendKeys(body, "Unsent reply"),
			chromedp.Navigate(s.url+post+"/comments"),
			chromedp.SendKeys(body, "Unsent discussion reply"),
		); err != nil {
			return browserFailure(tab, "typing in the three journal forms")
		}
		paths := []string{"/posts", post, post + "/comments"}
		history, err := navigationHistory(tab)
		end := int(history.CurrentIndex) + 1
		if err != nil || end < len(paths) {
			return browserFailure(tab, "missing journal forms in browser history")
		}
		forms := history.Entries[end-len(paths) : end]
		if err := signedIn(authorEmail); err != nil {
			return err
		}
		if err := submitForm(tab, "signing out of the journal", "input[name=title]",
			chromedp.Click(chromedp.CSS(`form[action="/sign_outs"] button`))); err != nil {
			return err
		}
		if err := signIn(second, next); err != nil {
			return err
		}
		if err := signedIn(second); err != nil {
			return err
		}
		var drafts error
		for i, path := range slices.Backward(paths) {
			entry := forms[i]
			if entry.URL != s.url+path {
				return browserFailure(tab, "missing saved entry for "+path)
			}
			if err := visitHistory(tab, entry); err != nil {
				return err
			}
			clean, err := chromedp.Run(tab, chromedp.Evaluate[bool](`document.querySelector("textarea[name=body]")?.value === "" &&
				(location.pathname !== "/posts" || document.querySelector("input[name=title]")?.value === "")`))
			if err != nil || !clean {
				drafts = errors.Join(drafts, browserFailure(tab, "expected blank fields after switching journal readers and going Back to "+path))
			}
		}
		return errors.Join(drafts, signedIn(second))
	})
	if err != nil {
		return err
	}
	return verifyJournal(ctx, s, post)
}

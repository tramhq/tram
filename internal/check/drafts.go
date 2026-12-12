package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"path/filepath"

	"github.com/chromedp/chromedp"
)

const draftWriter = "writer@example.test"

type draftText struct {
	title, body string
	revision    int
}

var (
	firstDraft   = draftText{"First", "\nFirst line\n<b>Tea & cake</b>", 1}
	revisedDraft = draftText{"Second", "\nSecond line\n</textarea><em>More tea</em>", 2}
	otherDraft   = draftText{"Elsewhere", "Another writer's notes", 1}
)

// Exit the standalone process and close Chrome before checking the saved work.
func saveDrafts(ctx context.Context, binary, database, password string) (err error) {
	s, err := start(ctx, filepath.Dir(binary), binary, database)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, s.stop(), s.verifyStopped()) }()
	if _, err := s.expect(ctx, "GET", "/drafts", nil, http.StatusUnauthorized); err != nil {
		return fmt.Errorf("guest draft access: %w", err)
	}
	form := url.Values{"title": {"Guest draft"}, "revision": {"0"}}
	if _, err := s.expect(ctx, "POST", "/drafts", form, http.StatusUnauthorized); err != nil {
		return fmt.Errorf("guest draft save: %w", err)
	}
	for _, email := range []string{authorEmail, draftWriter} {
		if _, err := addAndSignIn(ctx, s, binary, database, "author:add", email, password); err != nil {
			return err
		}
	}
	return withBrowser(ctx, func(first context.Context) error {
		if err := loginInChrome(first, s, password); err != nil {
			return browserFailure(first, "signing in to draft")
		}
		second, closeTab := chromedp.NewContext(first)
		defer closeTab()
		if err := chromedp.Do(second, chromedp.Navigate(s.url+"/posts")); err != nil {
			return browserFailure(second, "opening posts in a second tab")
		}
		// Prepare both forms before either save, including the first insert.
		for _, tab := range []context.Context{first, second} {
			if err := openDraft(tab, draftText{}); err != nil {
				return err
			}
		}
		if err := typeDraft(first, firstDraft); err != nil {
			return err
		}
		if err := typeDraft(second, revisedDraft); err != nil {
			return err
		}
		if err := saveDraft(first, "saving a draft", firstDraft, http.StatusOK); err != nil {
			return err
		}
		attempt := revisedDraft
		attempt.revision = firstDraft.revision
		if err := saveDraft(second, "saving from a stale tab", attempt, http.StatusConflict); err != nil {
			return err
		}
		compared, err := chromedp.Run(second, chromedp.Evaluate[bool](fmt.Sprintf(`
			!!document.querySelector("[role=alert]")?.getClientRects().length &&
			!!document.querySelector("[role=alert]")?.innerText.trim() &&
			document.querySelector("h2 + p")?.innerText === %q &&
			document.querySelector("h2 + p + p")?.innerText === %q`, firstDraft.title, firstDraft.body)))
		if err != nil || !compared {
			return browserFailure(second, "expected a warning and the saved text alongside the attempted edit")
		}
		// A warning alone doesn't prove the stale save preserved the first edit.
		if err := chromedp.Do(first, chromedp.Navigate(s.url+"/drafts")); err != nil {
			return browserFailure(first, "reopening the saved draft")
		}
		if err := checkDraft(first, "after a conflicting save", firstDraft, false); err != nil {
			return err
		}
		if err := saveDraft(second, "saving again after comparison", revisedDraft, http.StatusOK); err != nil {
			return err
		}
		// Chrome can restore unfinished text into a freshly served form.
		if err := typeDraft(second, draftText{title: " unfinished", body: " unfinished"}); err != nil {
			return err
		}
		if err := switchAndReturn(second, draftWriter, password, `main a[href="/posts"]`); err != nil {
			return err
		}
		if err := checkDraft(second, "Back after switching authors", draftText{}, false); err != nil {
			return err
		}
		if err := typeDraft(second, otherDraft); err != nil {
			return err
		}
		return saveDraft(second, "saving another author's draft", otherDraft, http.StatusOK)
	})
}

func resumeDrafts(ctx context.Context, s *server, password string) error {
	for _, writer := range []struct {
		email string
		want  draftText
	}{{authorEmail, revisedDraft}, {draftWriter, otherDraft}} {
		if err := withBrowser(ctx, func(tab context.Context) error {
			if err := chromedp.Do(tab, chromedp.Navigate(s.url+"/posts")); err != nil {
				return browserFailure(tab, "opening posts after restart")
			}
			if err := loginFromPosts(tab, writer.email, password); err != nil {
				return browserFailure(tab, "signing in after restart")
			}
			return openDraft(tab, writer.want)
		}); err != nil {
			return err
		}
	}
	if err := s.get(ctx, "/posts", "No posts yet."); err != nil {
		return fmt.Errorf("saving drafts must leave the public list empty: %w", err)
	}
	if _, err := s.expect(ctx, "GET", "/posts/1", nil, http.StatusNotFound); err != nil {
		return err
	}
	fmt.Println("Verified private drafts in two tabs, Back after switching authors and both saved drafts after restart")
	return nil
}

func openDraft(tab context.Context, want draftText) error {
	if err := submitForm(tab, "opening My draft", "textarea", chromedp.Click(chromedp.CSS(`a[href="/drafts"]`))); err != nil {
		return err
	}
	return checkDraft(tab, "opening My draft", want, false)
}

func typeDraft(tab context.Context, text draftText) error {
	if err := chromedp.Do(tab,
		chromedp.SendKeys(chromedp.CSS("input[name=title]"), text.title),
		chromedp.SendKeys(chromedp.CSS("textarea[name=body]"), text.body)); err != nil {
		return browserFailure(tab, "typing a private draft")
	}
	return nil
}

func saveDraft(tab context.Context, step string, want draftText, status int64) error {
	res, err := chromedp.RunResponse(tab, chromedp.Click(chromedp.CSS(`form[action="/drafts"] button`)))
	if err != nil || res == nil {
		return browserFailure(tab, step+": form navigation failed")
	}
	if res.Status != status {
		return fmt.Errorf("%s: expected HTTP %d, got HTTP %d", step, status, res.Status)
	}
	return checkDraft(tab, step, want, status == http.StatusConflict)
}

func checkDraft(tab context.Context, step string, want draftText, conflict bool) error {
	ok, err := chromedp.Run(tab, chromedp.Evaluate[bool](fmt.Sprintf(`(() => {
		const fields = document.querySelector('form[action="/drafts"]')?.elements
		return location.pathname === "/drafts" && document.querySelector("h1")?.innerText === "My draft" &&
			!!fields?.title?.getClientRects().length && !!fields.body?.getClientRects().length &&
			fields.title.value === %q && fields.body.value === %q && fields.revision.value === "%d" &&
			!!document.querySelector("h2, [role=alert]") === %t
	})()`, want.title, want.body, want.revision, conflict)))
	if err != nil || !ok {
		return browserFailure(tab, step+": unexpected private draft or revision")
	}
	return nil
}

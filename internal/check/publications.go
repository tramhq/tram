package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/chromedp/cdproto/target"
	"github.com/chromedp/chromedp"
)

const publishSaved = chromedp.CSS(`form[action="/publications"] button`)

func reviewDraft(editor context.Context, s *server, saved draftText) (context.Context, context.CancelFunc, error) {
	opened := chromedp.WaitNewTarget(editor, func(info *target.Info) bool { return info.URL == s.url+"/publications" })
	if err := chromedp.Do(editor, chromedp.Click(chromedp.CSS(`a[href="/publications"]`))); err != nil {
		return nil, nil, browserFailure(editor, "opening the saved draft for review")
	}
	var id target.ID
	select {
	case <-editor.Done():
		return nil, nil, browserFailure(editor, "expected a separate review tab")
	case id = <-opened:
		if id == "" {
			return nil, nil, browserFailure(editor, "missing review tab")
		}
	}
	review, closeTab := chromedp.NewContext(editor, chromedp.WithTargetID(id))
	if err := chromedp.Do(review, chromedp.WaitVisible(publishSaved)); err != nil {
		closeTab()
		return nil, nil, browserFailure(editor, "waiting for the review button")
	}
	ok, err := chromedp.Run(review, chromedp.Evaluate[bool](fmt.Sprintf(`
		document.querySelector("article h2")?.innerText === %q &&
		document.querySelector("article p")?.innerText === %q &&
		document.querySelector("input[name=revision]")?.value === "%d" &&
		document.querySelector('form button')?.innerText === "Publish saved draft"`, saved.title, saved.body, saved.revision)))
	if err != nil || !ok {
		closeTab()
		return nil, nil, browserFailure(editor, "expected the exact saved text and revision in the review tab")
	}
	return review, closeTab, nil
}

func replaceDraft(tab context.Context, next draftText) error {
	if err := chromedp.Do(tab,
		chromedp.Clear(chromedp.CSS("input[name=title]")),
		chromedp.Clear(chromedp.CSS("textarea[name=body]"))); err != nil {
		return browserFailure(tab, "starting another edit")
	}
	return typeDraft(tab, next)
}

func rejectReview(tab context.Context, step string) error {
	res, err := chromedp.RunResponse(tab, chromedp.Click(publishSaved))
	if err != nil || res == nil || res.Status != http.StatusConflict {
		return browserFailure(tab, step+": expected a conflict")
	}
	ok, err := chromedp.Run(tab, chromedp.Evaluate[bool](`
		document.querySelector('[role=alert]')?.innerText.includes("changed or was already published") &&
		document.body.innerText.includes("return to the original tab") &&
		document.querySelector('a[href="/drafts"]')?.innerText === "Open editor in this tab" &&
		!!document.querySelector('a[href="/drafts"]')?.getClientRects().length &&
		!document.querySelector('form[action="/publications"]')`))
	if err != nil || !ok {
		return browserFailure(tab, step+": expected a warning and a link back to the draft without a publish form")
	}
	return nil
}

func publishDraft(editor context.Context, s *server, password string) error {
	if err := loginInChrome(editor, s, password); err != nil {
		return browserFailure(editor, "signing in to publish a draft")
	}
	if err := openDraft(editor, revisedDraft); err != nil {
		return err
	}
	linked, err := chromedp.Run(editor, chromedp.Evaluate[bool](`document.querySelector('a[href="/publications"]')?.innerText === "Review saved draft"`))
	if err != nil || !linked {
		return browserFailure(editor, "missing Review saved draft link")
	}
	before, err := s.page(editor, "/posts")
	if err != nil {
		return err
	}
	// A review opened before the latest save cannot publish either version.
	stale, closeStale, err := reviewDraft(editor, s, revisedDraft)
	if err != nil {
		return err
	}
	defer closeStale()
	saved := draftText{"Reviewed copy", "\nThird line\n**Café** & <tea>", revisedDraft.revision + 1}
	if err := replaceDraft(editor, saved); err != nil {
		return err
	}
	if err := saveDraft(editor, "updating a draft under review", saved, http.StatusOK); err != nil {
		return err
	}
	if err := rejectReview(stale, "publishing an older revision"); err != nil {
		return err
	}

	// Leave unfinished changes in the editor while two reviews compete.
	later := draftText{"Unsent title", "\nUnsent line\n<private>", saved.revision}
	if err := replaceDraft(editor, later); err != nil {
		return err
	}
	review, closeReview, err := reviewDraft(editor, s, saved)
	if err != nil {
		return err
	}
	defer closeReview()
	duplicate, closeDuplicate, err := reviewDraft(editor, s, saved)
	if err != nil {
		return err
	}
	defer closeDuplicate()
	posts, err := s.page(editor, "/posts")
	if err != nil {
		return err
	}
	if posts != before {
		return errors.New("review exposed the draft on the public index")
	}
	if err := submitForm(review, "publishing the saved draft", "article h1", chromedp.Click(publishSaved)); err != nil {
		return err
	}
	// The DOM uses LF. Chrome serializes textarea line breaks as CRLF
	// when saving. The public file must preserve those exact bytes.
	posted := strings.ReplaceAll(saved.body, "\n", "\r\n")
	ok, err := chromedp.Run(review, chromedp.Evaluate[bool](fmt.Sprintf(`(async () => {
		const link = document.querySelector("article a[download]")
		const file = await fetch(link.href, {credentials: "omit", redirect: "error"})
		const bytes = new Uint8Array(await file.arrayBuffer())
		const want = new TextEncoder().encode(%q)
		return file.ok && bytes.length === want.length && bytes.every((b, i) => b === want[i]) &&
			document.querySelector("article h1")?.innerText === %q &&
			document.querySelector("article p")?.innerText === %q &&
			document.querySelector('article a[href$="/corrections"]')?.innerText === "Correct title"
	})()`, posted, saved.title, saved.body), chromedp.EvalAwaitPromise))
	if err != nil || !ok {
		return browserFailure(review, "expected the reviewed post, owner controls and identical public Markdown")
	}
	if err := rejectReview(duplicate, "publishing the same review twice"); err != nil {
		return err
	}
	posts, err = s.page(editor, "/posts")
	if err != nil {
		return err
	}
	if strings.Count(posts, "<article>") != strings.Count(before, "<article>")+1 ||
		strings.Count(posts, ">"+saved.title+"</a>") != 1 || strings.Contains(posts, later.title) {
		return errors.New("expected only one copy of the reviewed title on the public index")
	}
	if err := checkDraft(editor, "unsaved edits after publication", later, false); err != nil {
		return err
	}
	later.revision++
	if err := saveDraft(editor, "saving edits after publication", later, http.StatusConflict); err != nil {
		return err
	}
	recoverable, err := chromedp.Run(editor, chromedp.Evaluate[bool](`
		document.querySelector('[role=alert]')?.innerText.includes("Your edits weren’t saved") &&
		document.querySelector('[role=alert]')?.innerText.includes("Save again to keep them as a new private draft") &&
		!document.querySelector('h2, a[href="/publications"]')`))
	if err != nil || !recoverable {
		return browserFailure(editor, "expected instructions to save late edits as a new private draft")
	}
	later.revision++
	if err := saveDraft(editor, "keeping the edits as a new private draft", later, http.StatusOK); err != nil {
		return err
	}
	after, err := s.page(editor, "/posts")
	if err != nil {
		return err
	}
	if after != posts {
		return errors.New("keeping late edits changed the public index")
	}
	fmt.Println("Verified a rejected stale review, one publication from two reviews, exact public Markdown and recovery of unsaved edits")
	return nil
}

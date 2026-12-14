package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/fetch"
	"github.com/chromedp/chromedp"
)

// Keep both guest forms open while the author changes the post.
func liveReplySettings(owner, post, comments *reader) error {
	settings := owner.path + "/reply_settings"
	change := func(value string) error {
		link := chromedp.CSS(`a[href="` + settings + `"]`)
		choice := chromedp.CSS(`form[action="` + settings + `"]:has(input[name=closed][value="` + value + `"]) button`)
		if err := submitForm(owner.tab, "managing replies", choice, chromedp.Click(link)); err != nil {
			return err
		}
		return submitForm(owner.tab, "changing reply settings", link, chromedp.Click(choice))
	}
	// Keep separate open forms for a later edit, a cleared field and no edit.
	extra := []*reader{{path: post.path}, {path: comments.path}}
	for _, r := range extra {
		tab, closeTab := chromedp.NewContext(post.tab)
		defer closeTab()
		r.tab = tab
		if err := r.open(post.server); err != nil {
			return err
		}
	}
	// Pause the redirected GET, leaving a real submission in flight. The
	// other reader sees the accepted reply before the author closes.
	const previous = "After maintenance"
	const accepted = "Just before closing"
	if _, err := chromedp.Call(post.tab, fetch.Enable, fetch.EnableParams{
		Patterns: []*fetch.RequestPattern{{URLPattern: post.server.url + post.path}},
	}); err != nil {
		return err
	}
	if err := post.submit(accepted); err != nil {
		return err
	}
	if err := comments.sees(previous, accepted); err != nil {
		return err
	}
	const next = "Typing the next reply"
	if err := post.eval(fmt.Sprintf(`discussion.submitted.value = %q`, next)); err != nil {
		return err
	}
	if err := change("true"); err != nil {
		return err
	}
	if err := owner.eval(`const frame = document.querySelector("turbo-frame#comments");
		if (frame.querySelector("form, textarea:not([readonly])") ||
			[...frame.querySelectorAll("textarea")].some(field => field.getClientRects().length))
			throw Error("closed page offered a reply form or empty draft")`); err != nil {
		return err
	}
	if _, err := chromedp.Call(post.tab, fetch.Disable, cdp.Empty{}); err != nil {
		return err
	}
	const draft = "\nLate </textarea><img src=x onerror=window.injected=true> & more\n "
	const edit = "Different text while waiting"
	cases := []struct {
		r      *reader
		latest string
		want   []string
	}{
		{post, next, []string{next}},
		{comments, edit, []string{draft, edit}},
		{extra[0], "", []string{draft}},
		{extra[1], draft, []string{draft}},
	}
	for _, c := range cases {
		if c.r != post {
			if err := c.r.rejectWhileEditing(comments.path, draft, c.latest); err != nil {
				return err
			}
		}
		if err := c.r.sees(previous, accepted); err != nil {
			return err
		}
		if err := c.r.seesClosedDrafts(c.want); err != nil {
			return err
		}
	}
	if err := change("false"); err != nil {
		return err
	}
	const reply = "After reopening"
	if err := saveReply(post.tab, post.server, post.path, reply); err != nil {
		return err
	}
	for _, c := range cases {
		if err := c.r.sees(previous, accepted, reply); err != nil {
			return err
		}
		if err := c.r.seesClosedDrafts(c.want); err != nil {
			return err
		}
		if err := c.r.checkMessages(); err != nil {
			return err
		}
	}
	fmt.Println("Verified closed replies, preserved drafts on both pages and live replies after reopening")
	return liveRetry(post, comments, previous, accepted, reply)
}

// Pause the real conflict response while the reader keeps typing.
func (r *reader) rejectWhileEditing(path, original, latest string) error {
	if _, err := chromedp.Call(r.tab, fetch.Enable, fetch.EnableParams{
		Patterns: []*fetch.RequestPattern{{URLPattern: r.server.url + path, RequestStage: fetch.RequestStageResponse}},
	}); err != nil {
		return err
	}
	submit := chromedp.Func(func(context.Context, *chromedp.Target) error { return r.submit(original) })
	response, err := chromedp.Run(r.tab, chromedp.WaitEvent(fetch.RequestPaused, nil, submit))
	if err != nil || response.ResponseStatusCode != http.StatusConflict {
		return browserFailure(r.tab, "expected a rejected reply with HTTP 409")
	}
	value, _ := json.Marshal(latest)
	if err := r.eval(`discussion.submitted.value = ` + string(value)); err != nil {
		return err
	}
	_, err = chromedp.Call(r.tab, fetch.Disable, cdp.Empty{})
	return err
}

func (r *reader) seesClosedDrafts(drafts []string) error {
	if err := r.eval(`if (!discussion.frame.innerText.includes("Replies are closed."))
		throw Error("expected a closed discussion")`); err != nil {
		return err
	}
	return r.seesDrafts(drafts)
}

func (r *reader) seesDrafts(drafts []string) error {
	want, _ := json.Marshal(drafts)
	return r.eval(`
		const frame = discussion.frame;
		if (document.querySelector('a[href$="/reply_settings"],input[name=_csrf]'))
			throw Error("guest received private controls");
		if (frame.querySelector("form")) throw Error("unexpected reply form");
		const fields = [...frame.querySelectorAll("textarea")];
		if (fields.some(field => !field.readOnly || field.form))
			throw Error("expected a read-only draft outside a form");
		const visible = fields.filter(field => field.getClientRects().length);
		const want = ` + string(want) + `;
		if (visible.length !== want.length || visible.some((field,i) => field.value !== want[i]))
			throw Error("expected " + want.length + " unsent drafts ready to copy");`)
}

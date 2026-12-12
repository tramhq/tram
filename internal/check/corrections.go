package main

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/chromedp/chromedp"
)

func correctTitle(first context.Context, guest *server, path, password string) error {
	if err := loginInChrome(first, guest, password); err != nil {
		return browserFailure(first, "signing in to correct a title")
	}
	second, closeTab := chromedp.NewContext(first)
	defer closeTab()

	// Prepare both edits before either tab saves. They share a session.
	post := guest.url + path
	corrections := path + "/corrections"
	link := `a[href="` + corrections + `"]`
	form := `form[action="` + corrections + `"]`
	field := chromedp.CSS(form + " input[name=title]")
	const saved, attempted = "News from June", "News from July"
	prepare := func(tab context.Context, title string) error {
		if err := chromedp.Do(tab, chromedp.Navigate(post)); err != nil {
			return browserFailure(tab, "opening a post to correct its title")
		}
		linked, err := chromedp.Run(tab, chromedp.Evaluate[bool](fmt.Sprintf(
			`!!document.querySelector(%q)?.getClientRects().length && !document.querySelector(%q)`, link, form)))
		if err != nil || !linked {
			return browserFailure(tab, "expected a link to a separate correction form on the author's post")
		}
		res, err := chromedp.RunResponse(tab, chromedp.Click(chromedp.CSS(link)))
		if err != nil || res == nil || res.Status != http.StatusOK || res.URL != guest.url+corrections {
			return browserFailure(tab, "opening the title correction form")
		}
		ready, err := chromedp.Run(tab, chromedp.Evaluate[bool](fmt.Sprintf(`(() => {
			const form = document.querySelector(%q)
			return document.querySelector("h1")?.innerText === %q &&
				form?.method === "post" && form.elements.title?.value === %q &&
				!!form.elements.revision?.value && !!form.elements._csrf?.value &&
				form.querySelector("button")?.innerText === "Save title"
		})()`, form, postTitle, postTitle)))
		if err != nil || !ready {
			return browserFailure(tab, "expected a prefilled title correction form and current heading")
		}
		if err := chromedp.Do(tab, chromedp.Clear(field), chromedp.SendKeys(field, title)); err != nil {
			return browserFailure(tab, "editing the title")
		}
		return nil
	}
	if err := prepare(first, saved); err != nil {
		return err
	}
	if err := prepare(second, attempted); err != nil {
		return err
	}

	clickSave := chromedp.Click(chromedp.CSS(form + " button"))
	save := func(tab context.Context, step, heading string, status int64, click chromedp.Action[chromedp.Void]) error {
		res, err := chromedp.RunResponse(tab, click)
		if err != nil || res == nil {
			return browserFailure(tab, step+": form navigation failed")
		}
		want, selector := post, "article h1"
		if status == http.StatusConflict {
			want, selector = guest.url+corrections, "h1"
		}
		if res.URL != want || res.Status != status {
			return fmt.Errorf("%s: expected HTTP %d at the intended address, got HTTP %d", step, status, res.Status)
		}
		current, err := chromedp.Run(tab, chromedp.Evaluate[bool](fmt.Sprintf(`document.querySelector(%q)?.innerText === %q`, selector, heading)))
		if err != nil || !current {
			return browserFailure(tab, step+": expected the current title as the heading")
		}
		page, err := guest.page(tab, path)
		if err != nil {
			return err
		}
		if !strings.Contains(page, "<h1>"+heading+"</h1>") || !strings.Contains(page, "First edition") ||
			strings.Count(page, "A guest reply") != 1 || strings.Contains(page, "/corrections") || strings.Contains(page, `name="title"`) {
			return fmt.Errorf("%s: expected the public post and reply at the original link without editing controls", step)
		}
		return nil
	}
	checkConflict := func(tab context.Context, draft, revision string) error {
		kept, err := chromedp.Run(tab, chromedp.Evaluate[bool](fmt.Sprintf(`
			!!document.querySelector("[role=alert]")?.getClientRects().length &&
			!!document.querySelector("[role=alert]")?.innerText.trim() &&
			document.querySelector(%q)?.value === %q &&
			document.querySelector(%q)?.elements.revision?.value === %q`, field, draft, form, revision)))
		if err != nil || !kept {
			return browserFailure(tab, "expected a conflict alert and the attempted title ready to resubmit")
		}
		return nil
	}
	if err := save(first, "saving the first correction", saved, http.StatusOK, clickSave); err != nil {
		return err
	}
	if err := save(second, "submitting a stale correction", saved, http.StatusConflict, clickSave); err != nil {
		return err
	}
	if err := checkConflict(second, attempted, "1"); err != nil {
		return err
	}
	// Leave an unfinished edit in the first tab while the second saves
	// a replacement. Chrome can pair restored input with a fresh revision.
	if err := submitForm(first, "opening another correction", field, chromedp.Click(chromedp.CSS(link))); err != nil {
		return err
	}
	const earlier = "Earlier unsubmitted plan"
	if err := submitForm(first, "leaving an unsaved correction", `form[method=post][action="/posts"]`,
		chromedp.Clear(field), chromedp.SendKeys(field, earlier),
		chromedp.Evaluate[chromedp.Void](`void (window.correctionPage = document)`),
		chromedp.Click(chromedp.CSS(`header a[href="/posts"]`))); err != nil {
		return err
	}
	if err := save(second, "resubmitting after comparison", attempted, http.StatusOK, clickSave); err != nil {
		return err
	}
	closeTab() // Bring the first tab to the foreground for Back.
	if err := goBack(first); err != nil {
		return err
	}
	// A restored document still carries its old revision. Try the save
	// and check that the newer title survives. A new document must never
	// pair the old input with the latest revision.
	restored, err := chromedp.Run(first, chromedp.Evaluate[bool](`window.correctionPage === document`))
	if err != nil {
		return browserFailure(first, "checking the correction document after Back")
	}
	if restored {
		original, err := chromedp.Run(first, chromedp.Evaluate[bool](fmt.Sprintf(`
			document.querySelector("h1")?.innerText === %q &&
			document.querySelector(%q)?.elements.revision?.value === "1" &&
			document.querySelector(%q)?.value === %q`, saved, form, field, earlier)))
		if err != nil || !original {
			return browserFailure(first, "expected the original heading, revision and unfinished title in the restored document")
		}
		// Chrome can restore a document without refreshing chromedp's DOM
		// handles. Click the live button in that document.
		click := chromedp.Evaluate[chromedp.Void](fmt.Sprintf(`document.querySelector(%q).click()`, form+" button"))
		if err := save(first, "submitting the restored correction", attempted, http.StatusConflict, click); err != nil {
			return err
		}
		return checkConflict(first, earlier, "2")
	}
	fresh, err := chromedp.Run(first, chromedp.Evaluate[bool](fmt.Sprintf(`
		document.querySelector("h1")?.innerText === %q &&
		document.querySelector(%q)?.elements.revision?.value === "2"`, attempted, form)))
	if err != nil || !fresh {
		return browserFailure(first, "Back after another tab saved: expected the latest heading and revision")
	}
	title, err := chromedp.Run(first, chromedp.Value(field))
	if err != nil || title != attempted {
		return browserFailure(first, "Back after another tab saved: the input disagrees with the latest heading and revision")
	}
	return nil
}

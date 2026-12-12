package main

import (
	"context"
	"crypto/rand"
	"fmt"
	"strings"

	"github.com/chromedp/chromedp"
)

// Chrome can restore unsent values into a freshly served form. Check the
// live controls in the same tab, then publish from that exact history entry.
func postHistory(ctx context.Context, s *server, binary, database, password string) error {
	const email = "second@example.test"
	const title = "After switching authors"
	next := rand.Text()
	author, err := addAndSignIn(ctx, s, binary, database, "author:add", email, next)
	if err != nil {
		return err
	}
	err = withBrowser(ctx, func(tab context.Context) error {
		if err := loginInChrome(tab, s, password); err != nil {
			return browserFailure(tab, "signing in before switching authors")
		}
		if err := chromedp.Do(tab,
			chromedp.SendKeys(chromedp.CSS("input[name=title]"), "Unsent title"),
			chromedp.SendKeys(chromedp.CSS("input[name=byline]"), "Unsent byline"),
			chromedp.SendKeys(chromedp.CSS("input[name=reading_minutes]"), "19"),
			chromedp.SendKeys(chromedp.CSS("textarea[name=body]"), "Unsent body"),
		); err != nil {
			return browserFailure(tab, "writing an unpublished post")
		}
		if err := switchAndReturn(tab, email, next, ""); err != nil {
			return err
		}
		clean, err := chromedp.Run(tab, chromedp.Evaluate[bool](fmt.Sprintf(`(() => {
			const form = document.querySelector('form[action="/posts"]')
			return location.pathname === "/posts" &&
				document.querySelector('.account span')?.innerText === "Signed in as " + %q &&
				["title", "byline", "reading_minutes", "body"].every(name => form?.elements[name]?.value === "")
		})()`, email)))
		if err != nil || !clean {
			return browserFailure(tab, "expected a blank New post for the second author after going Back")
		}
		if err := submitPost(tab, title); err != nil {
			return err
		}
		page, err := author.page(tab, "/my_posts")
		if err != nil || !strings.Contains(page, title) {
			return browserFailure(tab, "missing the second author's publication in My posts")
		}
		if _, err := chromedp.RunResponse(tab, chromedp.Click(chromedp.CSS(`header a[href="/posts"]`))); err != nil {
			return browserFailure(tab, "returning to write another post")
		}
		return retryPost(tab)
	})
	if err != nil {
		return err
	}
	return withBrowser(ctx, func(tab context.Context) error {
		if err := loginInChrome(tab, s, password); err != nil {
			return browserFailure(tab, "signing in to write a reply")
		}
		// Wait for each navigation. The same field is present on both pages.
		for _, link := range []chromedp.CSS{"article h2 a", `h2 a[href$="/comments"]`} {
			if _, err := chromedp.RunResponse(tab, chromedp.Click(link)); err != nil {
				return browserFailure(tab, "opening a reply form")
			}
			if err := chromedp.Do(tab, chromedp.SendKeys(chromedp.CSS("turbo-frame#comments textarea[name=body]"), "Unsent reply")); err != nil {
				return browserFailure(tab, "starting a reply")
			}
		}
		path, err := chromedp.Run(tab, chromedp.Evaluate[string](`location.pathname`))
		post, ok := strings.CutSuffix(path, "/comments")
		if err != nil || !ok || !blogPath.MatchString(post) {
			return browserFailure(tab, "expected the separate discussion")
		}
		if err := switchAndReturn(tab, email, next, `header a[href="/posts"]`); err != nil {
			return err
		}
		for _, want := range []string{path, post} {
			if want == post {
				if err := goBack(tab); err != nil {
					return err
				}
			}
			clean, err := chromedp.Run(tab, chromedp.Evaluate[bool](fmt.Sprintf(`location.pathname === %q &&
				document.querySelector('turbo-frame#comments textarea[name=body]')?.value === ""`, want)))
			if err != nil || !clean {
				return browserFailure(tab, "expected a blank reply for the second author after going Back to "+want)
			}
		}
		return checkOpenComment(tab, s, post)
	})
}

func switchAndReturn(tab context.Context, email, password string, postsLink chromedp.CSS) error {
	entry, err := navigationHistory(tab)
	if err != nil {
		return browserFailure(tab, "remembering the original form")
	}
	if postsLink != "" {
		if _, err := chromedp.RunResponse(tab, chromedp.Click(postsLink)); err != nil {
			return browserFailure(tab, "leaving an unfinished reply")
		}
	}
	if err := submitForm(tab, "signing out with unsent text", `a[href="/sessions"]`,
		chromedp.Click(chromedp.CSS(`form[action="/sign_outs"] button`))); err != nil {
		return err
	}
	if err := loginFromPosts(tab, email, password); err != nil {
		return browserFailure(tab, "switching authors")
	}
	signedIn, err := chromedp.Run(tab, chromedp.Evaluate[bool](fmt.Sprintf(`document.querySelector('.account span')?.innerText === "Signed in as " + %q`, email)))
	if err != nil || !signedIn {
		return browserFailure(tab, "expected the second author before going Back")
	}
	current, err := navigationHistory(tab)
	if err != nil || current.CurrentIndex <= entry.CurrentIndex || current.Entries[entry.CurrentIndex].ID != entry.Entries[entry.CurrentIndex].ID {
		return browserFailure(tab, "missing the original form history entry")
	}
	for i := current.CurrentIndex; i > entry.CurrentIndex; i-- {
		if err := goBack(tab); err != nil {
			return err
		}
		// Check intermediate pages too, including a second visit to /posts.
		clean, err := chromedp.Run(tab, chromedp.Evaluate[bool](fmt.Sprintf(`!document.body.innerText.includes(%q) &&
			document.querySelector('input[name=email]')?.value !== %q &&
			!Array.from(document.querySelectorAll('form[action="/posts"] input:not([type=hidden]), form[action="/posts"] textarea')).some(field => field.value)`, authorEmail, authorEmail)))
		if err != nil || !clean {
			return browserFailure(tab, fmt.Sprintf("expected no text from the previous author after Back step %d", current.CurrentIndex-i+1))
		}
	}
	return nil
}

// A validation failure must be correctable without using browser history.
func retryPost(tab context.Context) error {
	const title = chromedp.CSS("input[name=title]")
	const publish = chromedp.CSS(`form[action="/posts"] button`)
	res, err := chromedp.RunResponse(tab,
		chromedp.SendKeys(title, "   "),
		chromedp.SendKeys(chromedp.CSS("input[name=byline]"), "A & B"),
		chromedp.SendKeys(chromedp.CSS("input[name=reading_minutes]"), "+007"),
		chromedp.SendKeys(chromedp.CSS("textarea[name=body]"), "\nA chapter worth keeping"),
		chromedp.Click(publish),
	)
	if err != nil || res == nil || res.Status != 422 {
		return browserFailure(tab, "expected a server validation error for a blank title")
	}
	kept, err := chromedp.Run(tab, chromedp.Evaluate[bool](`(() => {
		const fields = document.querySelector('form[action="/posts"]')?.elements
		return document.querySelector('[role=alert]')?.innerText.includes("A title and body are required.") &&
			fields?.title.value === "   " && fields.byline.value === "A & B" &&
			fields.reading_minutes.value === "+007" && fields.body.value === "\nA chapter worth keeping"
	})()`))
	if err != nil || !kept {
		return browserFailure(tab, "expected the validation message and the complete editable post")
	}
	return submitForm(tab, "publishing after correcting only the title", "article h1",
		chromedp.Clear(title), chromedp.SendKeys(title, "A corrected title"), chromedp.Click(publish))
}

package main

import (
	"context"
	"crypto/rand"
	"fmt"
	"net/url"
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
	// The second author fills more than one page before publishing two
	// unrelated titles. The first author can find the series only in All posts.
	token, err := author.formToken(ctx, "/posts")
	if err != nil {
		return err
	}
	for i := range 21 {
		form := url.Values{"_csrf": {token}, "title": {fmt.Sprintf("%s part %d", searchTerm, i)}, "body": {"Story"}}
		if _, err := author.post(ctx, "/posts", form); err != nil {
			return err
		}
	}
	if err := withBrowser(ctx, func(tab context.Context) error {
		return savedPosts(tab, s, password, email, next)
	}); err != nil {
		return err
	}
	err = withBrowser(ctx, func(tab context.Context) error {
		if err := loginInChrome(tab, s, password); err != nil {
			return browserFailure(tab, "signing in before switching authors")
		}
		visible, err := chromedp.Run(tab, chromedp.Evaluate[bool](`!!document.querySelector('input[name=q]')?.getClientRects().length`))
		if err != nil || !visible {
			return browserFailure(tab, "missing title search on the posts page")
		}
		if err := chromedp.Do(tab,
			chromedp.SendKeys(chromedp.CSS("input[name=title]"), "Unsent title"),
			chromedp.SendKeys(chromedp.CSS("input[name=q]"), "Unsent search"),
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
			const form = document.querySelector('form[method=post][action="/posts"]')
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
		if err := searchTitles(tab); err != nil {
			return err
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
		if err := checkOpenComment(tab, s, post); err != nil {
			return err
		}
		// The reply stayed in its frame. Back reaches the cleared list,
		// then the two search results from the previous author's session.
		for i := range 3 {
			if err := backAfterSwitch(tab); err != nil {
				return fmt.Errorf("Back step %d after the reply: %w", i+1, err)
			}
		}
		mine, err := chromedp.Run(tab, chromedp.Evaluate[bool](fmt.Sprintf(`
			location.pathname === "/my_posts" && new URLSearchParams(location.search).get("q") === %q &&
			document.querySelector(".account span")?.innerText === "Signed in as " + %q &&
			document.querySelectorAll("article h2 a").length === 20 &&
			document.querySelector("article h2 a")?.innerText === %q`, searchTerm, email, searchTerm+" part 20")))
		if err != nil || !mine {
			return browserFailure(tab, "expected the saved search to show the second author's posts after Back")
		}
		return nil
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
		if err := backAfterSwitch(tab); err != nil {
			return fmt.Errorf("Back step %d: %w", current.CurrentIndex-i+1, err)
		}
	}
	return nil
}

// A submitted search belongs to the saved URL. Unsent edits must not
// follow the next author, including on intermediate visits to either list.
func backAfterSwitch(tab context.Context) error {
	if err := goBack(tab); err != nil {
		return err
	}
	clean, err := chromedp.Run(tab, chromedp.Evaluate[bool](fmt.Sprintf(`(() => {
		const fields = document.querySelectorAll('form[method=post][action="/posts"] :is(input:not([type=hidden]), textarea)')
		const list = ["/posts", "/my_posts", "/bookmarks"].includes(location.pathname)
		const term = new URLSearchParams(location.search).get("q") ?? ""
		return !document.body.innerText.includes(%q) && document.querySelector('input[name=email]')?.value !== %q &&
			!Array.from(fields).some(field => field.value) &&
			(!list || document.querySelector("input[name=q]")?.value === term)
	})()`, authorEmail, authorEmail)))
	if err != nil || !clean {
		return browserFailure(tab, "expected no unsent text from the previous author")
	}
	return nil
}

// A validation failure must be correctable without using browser history.
func retryPost(tab context.Context) error {
	const title = chromedp.CSS("input[name=title]")
	res, err := chromedp.RunResponse(tab,
		chromedp.SendKeys(title, "   "),
		chromedp.SendKeys(chromedp.CSS("input[name=byline]"), "A & B"),
		chromedp.SendKeys(chromedp.CSS("input[name=reading_minutes]"), "+007"),
		chromedp.SendKeys(chromedp.CSS("textarea[name=body]"), "\nA chapter worth keeping"),
		chromedp.Click(publishPost),
	)
	if err != nil || res == nil || res.Status != 422 {
		return browserFailure(tab, "expected a server validation error for a blank title")
	}
	kept, err := chromedp.Run(tab, chromedp.Evaluate[bool](`(() => {
		const fields = document.querySelector('form[method=post][action="/posts"]')?.elements
		return document.querySelector('[role=alert]')?.innerText.includes("A title and body are required.") &&
			fields?.title.value === "   " && fields.byline.value === "A & B" &&
			fields.reading_minutes.value === "+007" && fields.body.value === "\nA chapter worth keeping"
	})()`))
	if err != nil || !kept {
		return browserFailure(tab, "expected the validation message and the complete editable post")
	}
	return submitForm(tab, "publishing after correcting only the title", "article h1",
		chromedp.Clear(title), chromedp.SendKeys(title, "A corrected title"), chromedp.Click(publishPost))
}

const searchTerm = "a+b & 50%"

func searchTitles(tab context.Context) error {
	if err := chromedp.Do(tab, chromedp.SendKeys(chromedp.CSS("input[name=q]"), searchTerm)); err != nil {
		return browserFailure(tab, "typing a title search")
	}
	for _, step := range []struct {
		label, path, query, first string
		count                     int
	}{
		{"Search", "/posts", searchTerm, searchTerm + " part 20", 20},
		{"Older posts", "/posts", searchTerm, searchTerm + " part 0", 1},
		{"My posts", "/my_posts", searchTerm, "", 0},
		{"All posts", "/posts", searchTerm, searchTerm + " part 20", 20},
		{"Clear search", "/posts", "", "A corrected title", 20},
	} {
		click := chromedp.Click(fmt.Sprintf(`//a[text()=%q] | //button[text()=%q]`, step.label, step.label))
		if err := submitForm(tab, step.label, "input[name=q]", click); err != nil {
			return err
		}
		ok, err := chromedp.Run(tab, chromedp.Evaluate[bool](fmt.Sprintf(`(() => {
			const query = new URLSearchParams(location.search)
			const titles = document.querySelectorAll("article h2 a")
			const term = %q
			return location.pathname === %q && (query.get("q") ?? "") === term &&
				query.has("before") === %t && !query.has("_csrf") &&
				document.querySelector("input[name=q]").value === term &&
				titles.length === %d && (titles[0]?.innerText ?? "") === %q
		})()`, step.query, step.path, step.label == "Older posts", step.count, step.first)))
		if err != nil || !ok {
			return browserFailure(tab, "unexpected title search or results after "+step.label)
		}
		if step.label == "My posts" {
			if err := chromedp.Do(tab, chromedp.SendKeys(chromedp.CSS("input[name=q]"), " unfinished")); err != nil {
				return browserFailure(tab, "editing the search before leaving My posts")
			}
		}
	}
	return nil
}

package main

import (
	"context"
	"fmt"
	"regexp"

	"github.com/chromedp/chromedp"
)

// Both readers save the same post. Removing it from the second reader's
// list must leave it in the first reader's list.
func savedPosts(tab context.Context, s *server, password, email, next, latest string, hold func(string) *delayedList, reads *savedReads) error {
	const title = searchTerm + " part 0"
	if err := loginInChrome(tab, s, password); err != nil {
		return browserFailure(tab, "signing in to save a post")
	}
	if err := submitForm(tab, "finding an older post", "article h2 a",
		chromedp.SendKeys(chromedp.CSS("input[name=q]"), title),
		chromedp.Click(chromedp.CSS("form[role=search] button"))); err != nil {
		return err
	}
	if err := submitForm(tab, "opening the older post", "article h1", chromedp.Click(chromedp.CSS("article h2 a"))); err != nil {
		return err
	}
	post, err := chromedp.Run(tab, chromedp.Evaluate[string](`location.pathname`))
	if err != nil || !regexp.MustCompile(`^/posts/[1-9][0-9]*$`).MatchString(post) {
		return browserFailure(tab, "expected a public post URL")
	}
	list := func(email string, count int, post, title string) error {
		ok, err := chromedp.Run(tab, chromedp.Evaluate[bool](fmt.Sprintf(`(() => {
			const links = document.querySelectorAll("article h2 a")
			const title = %q
			return location.pathname === "/bookmarks" && !location.search &&
				document.body.innerText.includes("Signed in as " + %q) &&
				links.length === %d && (links.length ? links[0].getAttribute("href") === %q &&
					links[0].innerText === title : !document.body.innerText.includes(title))
		})()`, title, email, count, post)))
		if err != nil || !ok {
			return browserFailure(tab, fmt.Sprintf("expected %d saved posts for the current reader", count))
		}
		return nil
	}
	change := func(label, reader string, count int, post, title string) error {
		link := chromedp.CSS(`a[href="` + post + `/saves"]`)
		visible, err := chromedp.Run(tab, chromedp.Evaluate[bool](fmt.Sprintf(`!!document.querySelector(%q)?.getClientRects().length`, link)))
		if err != nil || !visible {
			return browserFailure(tab, "missing reading list link for the signed-in reader")
		}
		button := chromedp.CSS(`form[method=post][action="` + post + `/saves"] button`)
		if err := submitForm(tab, "opening the reading list form", button, chromedp.Click(link)); err != nil {
			return err
		}
		if text, err := chromedp.Run(tab, chromedp.Text(button)); err != nil || text != label {
			return browserFailure(tab, "expected "+label+" on the reading list form")
		}
		if err := submitForm(tab, label, "input[name=q]", chromedp.Click(button)); err != nil {
			return err
		}
		return list(reader, count, post, title)
	}
	if err := change("Save for later", authorEmail, 1, post, title); err != nil {
		return err
	}
	follow := func(label, href string) error {
		link := chromedp.CSS(`a[href="` + href + `"]`)
		visible, err := chromedp.Run(tab, chromedp.Evaluate[bool](fmt.Sprintf(`(() => {
			const link = document.querySelector(%q)
			return !!link?.getClientRects().length && link.innerText === %q
		})()`, link, label)))
		if err != nil || !visible {
			return browserFailure(tab, "missing saved posts link: "+label)
		}
		return submitForm(tab, label, "input[name=q]", chromedp.Click(link))
	}
	const open = "/bookmarks?replies=open"
	if err := follow("Show only posts open for replies", open); err != nil {
		return err
	}
	if err := submitForm(tab, "searching saved posts open for replies", "input[name=q]",
		chromedp.SendKeys(chromedp.CSS("input[name=q]"), searchTerm),
		chromedp.Click(chromedp.CSS("form[role=search] button"))); err != nil {
		return err
	}
	filtered, err := chromedp.Run(tab, chromedp.Evaluate[bool](fmt.Sprintf(`(() => {
		const query = new URLSearchParams(location.search)
		return location.pathname === "/bookmarks" && query.get("replies") === "open" &&
			query.get("q") === %q && document.querySelector("article h2 a")?.innerText === %q
	})()`, searchTerm, title)))
	if err != nil || !filtered {
		return browserFailure(tab, "expected the saved title and open replies filter after searching")
	}
	address, err := chromedp.Run(tab, chromedp.Evaluate[string](`location.href`))
	if err != nil {
		return browserFailure(tab, "remembering the submitted search")
	}
	if err := follow("Clear search", open); err != nil {
		return err
	}
	if err := follow("Show all saved posts", "/bookmarks"); err != nil {
		return err
	}
	if err := list(authorEmail, 1, post, title); err != nil {
		return err
	}
	if err := chromedp.Do(tab, chromedp.SendKeys(chromedp.CSS("input[name=q]"), "unfinished")); err != nil {
		return browserFailure(tab, "starting a private search")
	}
	if err := switchAndReturn(tab, email, next, ""); err != nil {
		return err
	}
	if err := list(email, 0, post, title); err != nil {
		return err
	}
	reader, closeReader := chromedp.NewContext(tab)
	defer closeReader()
	if err := startSavedSearch(reader, address); err != nil {
		return err
	}
	if err := chromedp.Do(tab, chromedp.Navigate(s.url+post)); err != nil {
		return browserFailure(tab, "opening the same public post as another reader")
	}
	if err := change("Save for later", email, 1, post, title); err != nil {
		return err
	}
	if err := checkSavedSearch(reader, email, title); err != nil {
		return err
	}
	if err := change("Remove from saved posts", email, 0, post, title); err != nil {
		return err
	}
	if err := checkSavedSearch(reader, email, ""); err != nil {
		return err
	}

	if err := returnToSavedSearch(reader, s, email, next, post, title, hold, reads.filtered.Load); err != nil {
		return err
	}

	// The late response contains a different title, saved only by this reader.
	if err := chromedp.Do(tab, chromedp.Navigate(s.url+latest)); err != nil {
		return browserFailure(tab, "opening the latest post")
	}
	delay := hold("save")
	defer delay.release()
	if err := change("Save for later", email, 1, latest, searchTerm+" part 20"); err != nil {
		return err
	}
	if err := delay.wait(tab, email, latest); err != nil {
		return err
	}
	signOut := func() error {
		return submitForm(tab, "signing out after viewing saved posts", `a[href="/sessions"]`,
			chromedp.Click(chromedp.CSS(`form[action="/sign_outs"] button`)))
	}
	if err := signOut(); err != nil {
		return err
	}
	if err := checkPreviousReaderGone(reader, email); err != nil {
		return err
	}
	delay.release()

	loginRead := hold("login")
	defer loginRead.release()
	if err := loginFromPosts(tab, authorEmail, password); err != nil {
		return browserFailure(tab, "returning as the first reader")
	}
	if err := submitForm(tab, "reopening saved posts", "input[name=q]", chromedp.Click(chromedp.CSS(`a[href="/bookmarks"]`))); err != nil {
		return err
	}
	if err := list(authorEmail, 1, post, title); err != nil {
		return err
	}
	if err := checkPreviousReaderGone(reader, email); err != nil {
		return fmt.Errorf("after releasing the previous reader's response: %w", err)
	}
	if err := loginRead.wait(tab, authorEmail, post); err != nil {
		return err
	}
	if err := change("Remove from saved posts", authorEmail, 0, post, title); err != nil {
		return err
	}
	if err := checkSavedRemoval(reader, loginRead, authorEmail, searchTerm); err != nil {
		return err
	}
	// Leave a saved title in the history entry visited by Back.
	if err := chromedp.Do(tab, chromedp.Navigate(s.url+post)); err != nil {
		return browserFailure(tab, "reopening the post before signing out")
	}
	if err := change("Save for later", authorEmail, 1, post, title); err != nil {
		return err
	}
	if err := signOut(); err != nil {
		return err
	}
	if err := goBack(tab); err != nil {
		return err
	}
	guest, err := chromedp.Run(tab, chromedp.Evaluate[bool](fmt.Sprintf(`location.pathname === "/bookmarks" &&
		!document.body.innerText.includes(%q) && !document.body.innerText.includes(%q) &&
		!document.querySelector("article, input[name=q]")`, authorEmail, title)))
	if err != nil || !guest {
		return browserFailure(tab, "expected no saved posts after signing out and going Back")
	}
	closeReader()
	if err := loginInChrome(tab, s, password); err != nil {
		return browserFailure(tab, "reopening the saved search without a channel")
	}
	author, err := login(tab, s, email, next)
	if err != nil {
		return err
	}
	return refreshSavedSearch(tab, author, address, post, title, hold, reads)
}

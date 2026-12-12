package main

import (
	"context"
	"fmt"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
)

func navigationHistory(tab context.Context) (page.GetNavigationHistoryResult, error) {
	history, err := chromedp.Run(tab, chromedp.NavigationEntries())
	if err != nil || history.CurrentIndex < 0 || history.CurrentIndex >= int64(len(history.Entries)) {
		return history, browserFailure(tab, "missing current history entry")
	}
	for _, entry := range history.Entries {
		if entry == nil {
			return history, browserFailure(tab, "missing history entry")
		}
	}
	return history, nil
}

// Chrome restores a frozen page without the load event NavigateBack waits
// for. Follow exactly one entry, then inspect the document Chrome shows.
// Two consecutive entries can have the same URL.
func goBack(tab context.Context) error {
	before, err := navigationHistory(tab)
	if err != nil || before.CurrentIndex <= 0 {
		return browserFailure(tab, "missing previous history entry")
	}
	return visitHistory(tab, before.Entries[before.CurrentIndex-1])
}

func visitHistory(tab context.Context, want *page.NavigationEntry) error {
	back := chromedp.Func(func(ctx context.Context, t *chromedp.Target) error {
		_, err := cdp.Call(ctx, t, page.NavigateToHistoryEntry, page.NavigateToHistoryEntryParams{EntryID: want.ID})
		return err
	})
	mainFrame := func(e page.EventFrameNavigated) bool { return e.Frame.ParentID == "" }
	if _, err := chromedp.Run(tab, chromedp.WaitEvent(page.FrameNavigated, mainFrame, back)); err != nil {
		return browserFailure(tab, "navigating to a saved history entry")
	}
	shown, err := chromedp.Run(tab, chromedp.Evaluate[bool](fmt.Sprintf(`new Promise(resolve => {
		const shown = () => requestAnimationFrame(() => resolve(location.href === %q))
		if (document.readyState === "complete") shown()
		else addEventListener("pageshow", shown, {once: true})
	})`, want.URL), chromedp.EvalAwaitPromise))
	if err != nil || !shown {
		return browserFailure(tab, "expected the saved document to appear")
	}
	after, err := navigationHistory(tab)
	if err != nil || after.Entries[after.CurrentIndex].ID != want.ID {
		return browserFailure(tab, "expected Chrome to reach the saved history entry")
	}
	return nil
}

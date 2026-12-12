package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	cdpbrowser "github.com/chromedp/cdproto/browser"
	"github.com/chromedp/chromedp"
)

// Count every download, including duplicates outside the expected elements.
// The date is the publication date on the page, even across a month boundary.
func checkPostDownloads(tab context.Context, path string, attached bool) error {
	_, err := chromedp.Run(tab, chromedp.Evaluate[bool](fmt.Sprintf(`(() => {
		const path = %q, attached = %t;
		const id = path.split("/").pop();
		const date = document.querySelector("article .publication time")?.dateTime;
		if (location.pathname !== path || !/^\d{4}-\d\d-\d\d$/.test(date))
			throw Error("missing dated post");
		const source = document.querySelector('article a[download="post-' + id + '.md"]');
		const href = "/" + date.slice(0, 7).replace("-", "/") + path + ".md";
		if (!source?.getClientRects().length || source.innerText !== "Download Markdown" ||
		    source.getAttribute("href") !== href || source.href !== location.origin + href)
			throw Error("missing Markdown download for " + href);
		const slots = document.querySelectorAll("#post-" + id + "-attachment");
		if (slots.length !== 1 || !slots[0].closest("article") || slots[0].contains(source) ||
		    document.querySelectorAll("a[download]").length !== (attached ? 2 : 1))
			throw Error("unexpected attachment slot or download count");
		const link = slots[0].querySelector("a[download]");
		if (!attached) return true;
		if (!link?.getClientRects().length || link.getAttribute("href") !== path + "/attachments" ||
		    link.href !== location.href + "/attachments" || link.innerText !== "Download notes.txt" ||
		    link.textContent.trim() !== "Download notes.txt" ||
		    document.querySelector("input[type=file],input[name=attachment],input[name=_csrf]"))
			throw Error("expected public notes.txt download without upload controls");
		return true;
	})()`, path, attached)))
	return err
}

// A plain HTTP read cannot tell whether Turbo intercepts the click or
// Chrome saves the right filename. Check the headers and the actual file.
func downloadMarkdown(tab context.Context, path, body string) error {
	filename := "post-" + strings.TrimPrefix(path, "/posts/") + ".md"
	link := chromedp.CSS(`article a[download="` + filename + `"]`)
	ok, err := chromedp.Run(tab, chromedp.Evaluate[bool](fmt.Sprintf(`(async () => {
		const res = await fetch(document.querySelector(%q).href, {redirect:"error"});
		return res.status === 200 && res.headers.get("Content-Type") === "text/markdown; charset=utf-8" &&
			res.headers.get("X-Content-Type-Options") === "nosniff";
	})()`, link), chromedp.EvalAwaitPromise))
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("expected a nosniff UTF-8 Markdown response")
	}

	dir, err := os.MkdirTemp("", "tram-markdown-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	progress := chromedp.Events(tab, cdpbrowser.DownloadProgress)
	if _, err := chromedp.Call(tab, cdpbrowser.SetDownloadBehavior, cdpbrowser.SetDownloadBehaviorParams{
		Behavior: cdpbrowser.SetDownloadBehaviorBehaviorAllow, DownloadPath: dir, EventsEnabled: new(true),
	}); err != nil {
		return err
	}
	if err := chromedp.Do(tab, chromedp.Click(link)); err != nil {
		return err
	}
	for event, err := range progress {
		if err != nil {
			return err
		}
		switch event.State {
		case cdpbrowser.DownloadProgressStateCanceled:
			return errors.New("Chrome canceled the Markdown download")
		case cdpbrowser.DownloadProgressStateCompleted:
			got, err := os.ReadFile(filepath.Join(dir, filename))
			if err != nil {
				return err
			}
			if string(got) != body {
				return errors.New("downloaded Markdown differs from the published post body")
			}
			fmt.Println("Verified the Markdown filename and original post bytes downloaded in Chrome")
			return nil
		}
	}
	return errors.New("Chrome did not finish downloading Markdown")
}

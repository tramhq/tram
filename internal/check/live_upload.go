package main

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/chromedp/chromedp"
)

// Upload from another session. Neither the owner nor the guest should
// need to leave a draft to discover the public download.
func liveAuthor(author *server, token, password string, guest, comments, other *reader) error {
	tab, closeTab := chromedp.NewContext(guest.tab, chromedp.WithNewBrowserContext())
	defer closeTab()
	if err := loginInChrome(tab, guest.server, password); err != nil {
		return err
	}
	owner := &reader{tab: tab, path: guest.path}
	if err := owner.open(guest.server); err != nil {
		return err
	}
	ownerToken, err := chromedp.Run(tab, chromedp.Evaluate[string](`document.querySelector("article form input[name=_csrf]")?.value || ""`))
	if err != nil || ownerToken == "" {
		return errors.New("missing owner's upload form token before live upload")
	}
	if err := guest.eval(`if (document.querySelector("input[name=attachment],input[name=_csrf]")) throw Error("guest received private controls")`); err != nil {
		return err
	}
	for _, r := range []*reader{owner, guest} {
		if err := checkPostDownloads(r.tab, r.path, false); err != nil {
			return fmt.Errorf("downloads before live upload: %w", err)
		}
		if err := r.eval(`
			discussion.draft = discussion.frame.querySelector("textarea");
			discussion.draft.value = "Unsent while attaching";`); err != nil {
			return err
		}
	}
	endpoint := guest.path + "/attachments"
	const contents = "Attached while reading"
	if err := uploadFile(tab, author, endpoint, token, "notes.txt", contents, http.StatusSeeOther); err != nil {
		return err
	}
	for _, r := range []*reader{owner, guest} {
		if err := r.waitForDownload(); err != nil {
			return fmt.Errorf("expected live download in place of upload controls: %w", err)
		}
		if err := checkPostDownloads(r.tab, r.path, true); err != nil {
			return fmt.Errorf("downloads after live upload: %w", err)
		}
		if err := r.eval(`
			if (!discussion.draft.isConnected || discussion.draft.value !== "Unsent while attaching")
				throw Error("upload disturbed a draft");`); err != nil {
			return err
		}
		if err := r.checkMessages(token, ownerToken); err != nil {
			return err
		}
	}
	if other.count() != 1 {
		return errors.New("unrelated post received an upload snapshot")
	}
	if err := checkNotes(tab, guest.server, endpoint, []byte(contents)); err != nil {
		return err
	}
	fmt.Println("Verified live public download without private controls")
	return liveReplySettings(owner, guest, comments)
}

func (r *reader) waitForDownload() error {
	_, err := chromedp.Run(r.tab, chromedp.Poll[bool](
		`!!document.querySelector('article a[download][href="' + location.pathname + '/attachments"]')`,
		chromedp.WithPollingTimeout(5*time.Second)))
	return err
}

package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/tramhq/tram/db"
)

// Keep the original page open across a shorter, newer snapshot. A cold
// navigation would miss a browser discarding updates by list length.
func liveMaintenance(database string, post, comments *reader) error {
	if err := post.eval(`
		window.offline = true;
		socket.addEventListener("close", () => discussion.closed = true, {once:true});
		socket.close();`); err != nil {
		return err
	}
	if _, err := chromedp.Run(post.tab, chromedp.Poll[bool]("!!discussion.closed", chromedp.WithPollingTimeout(4*time.Second))); err != nil {
		return fmt.Errorf("disconnecting before maintenance: %w", err)
	}
	d, err := db.Open(post.tab, database)
	if err != nil {
		return err
	}
	defer d.Close()
	result, err := d.ExecContext(post.tab, "DELETE FROM comments WHERE post_id = $1", strings.TrimPrefix(post.path, "/posts/"))
	if err != nil {
		return err
	}
	if n, err := result.RowsAffected(); err != nil || n < 2 {
		return fmt.Errorf("maintenance expected multiple replies to remove, got %d (%v)", n, err)
	}
	if err := post.eval("window.offline = false"); err != nil {
		return err
	}
	// sees rejects *any* extra item immediately. Wait for the reconnect
	// to replace the old list before asserting the exact new contents.
	if _, err := chromedp.Run(post.tab, chromedp.Poll[bool](`
		discussion.frame.textContent.includes("No comments yet.")`, chromedp.WithPollingTimeout(5*time.Second))); err != nil {
		return fmt.Errorf("waiting for shorter discussion on reconnect: %w (%s)", err, post.diagnose())
	}
	if err := post.sees(); err != nil {
		return fmt.Errorf("deleted replies still visible on reconnect: %w", err)
	}
	const reply = "After maintenance"
	if err := saveReply(post.tab, post.server, post.path, reply); err != nil {
		return err
	}
	// The continuously connected reader still had the longer list.
	if _, err := chromedp.Run(comments.tab, chromedp.Poll[bool](`
		discussion.frame.textContent.includes("After maintenance")`, chromedp.WithPollingTimeout(5*time.Second))); err != nil {
		return fmt.Errorf("waiting for first reply after maintenance: %w (%s)", err, comments.diagnose())
	}
	for _, r := range []*reader{post, comments} {
		if err := r.sees(reply); err != nil {
			return fmt.Errorf("first reply after maintenance: %w", err)
		}
	}
	fmt.Println("Verified a shorter discussion on reconnect and the first reply after maintenance")
	return nil
}

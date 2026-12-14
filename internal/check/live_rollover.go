package main

import (
	"errors"
	"fmt"
	"html"
	"strings"

	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
	"github.com/tramhq/tram/db"
)

// Keep the post on its original socket while the comments form submits
// twice. A third writer then posts while both readers are busy.
func liveRollover(database string, post, comments, other *reader) error {
	ids, replies, err := seedDiscussion(database, post)
	if err != nil {
		return err
	}
	snapshots := post.count()
	for n := 25; n <= 27; n++ {
		body := fmt.Sprint("Reply ", n)
		replies = append(replies, body)
		if n < 27 {
			if err := comments.submit(body); err != nil {
				return err
			}
		} else if err := saveReply(post.tab, post.server, post.path, body); err != nil {
			return err
		}
		want := replies[n-25:]
		href := ""
		if n > 25 {
			href = comments.path + "?before=" + ids[n-25]
		}
		for _, r := range []*reader{post, comments} {
			if err := r.sees(want...); err != nil {
				return fmt.Errorf("reply %d: %w", n, err)
			}
			if err := r.eval(fmt.Sprintf(`
				const links = discussion.frame.querySelectorAll("a#earlier-comments");
				const href = %q;
				if (links.length !== (href ? 1 : 0) ||
					(href && (links[0].getAttribute("href") !== href || links[0].target !== "_blank")))
					throw Error("unexpected Earlier comments link");
				const counts = [...discussion.frame.querySelectorAll("p:not([data-tram-item])")]
					.filter(p => p.textContent.trim().startsWith("Showing the latest"));
				if (counts.length !== (href ? 1 : 0) ||
					(href && (counts[0].innerText !== "Showing the latest 25 comments." ||
						!counts[0].checkVisibility({opacityProperty: true, visibilityProperty: true}))))
					throw Error("unexpected latest comment count");`, href)); err != nil {
				return err
			}
		}
		snapshots++
		if err := post.checkWindow(snapshots, want, href); err != nil {
			return fmt.Errorf("reply %d: %w", n, err)
		}
		if n == 26 {
			if err := chromedp.Do(post.tab,
				chromedp.Focus(chromedp.CSS("#comments textarea")),
				chromedp.KeyEvent(kb.Tab, chromedp.KeyModifiers(chromedp.ModifierShift)),
			); err != nil {
				return err
			}
			if err := post.eval(`if (document.activeElement.id !== "earlier-comments") throw Error("could not tab to earlier comments")`); err != nil {
				return err
			}
			if err := comments.eval(`
				const field = discussion.draft = discussion.frame.querySelector("textarea");
				field.focus();
				field.value = "Still writing";
				field.setSelectionRange(3, 5);`); err != nil {
				return err
			}
		}
	}
	if err := post.eval(`if (document.activeElement.id !== "earlier-comments") throw Error("live reply lost focus on earlier comments")`); err != nil {
		return err
	}
	if err := comments.eval(`
		const field = discussion.draft;
		if (document.activeElement !== field || field.value !== "Still writing" || field.selectionStart !== 3 || field.selectionEnd !== 5)
			throw Error("live reply disturbed draft or selection");`); err != nil {
		return err
	}
	if other.count() != 1 {
		return errors.New("unrelated post received a discussion snapshot")
	}
	if err := other.sees(); err != nil {
		return err
	}
	fmt.Println("Verified 25 live replies through two rollovers with focus, draft and other post intact")
	return nil
}

// Advance the four-reply discussion without twenty form submissions.
// Read the actual IDs rather than assuming an uninterrupted sequence.
func seedDiscussion(database string, post *reader) (ids, replies []string, err error) {
	d, err := db.Open(post.tab, database)
	if err != nil {
		return nil, nil, err
	}
	defer d.Close()
	id := strings.TrimPrefix(post.path, "/posts/")
	tx, err := d.BeginTx(post.tab, nil)
	if err != nil {
		return nil, nil, err
	}
	defer tx.Rollback()
	for n := 5; n <= 24; n++ {
		if _, err := tx.ExecContext(post.tab, "INSERT INTO comments (post_id, body) VALUES ($1, $2)", id, fmt.Sprint("Reply ", n)); err != nil {
			return nil, nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, nil, err
	}
	rows, err := d.QueryContext(post.tab, "SELECT id, body FROM comments WHERE post_id = $1 ORDER BY id", id)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id, body string
		if err := rows.Scan(&id, &body); err != nil {
			return nil, nil, err
		}
		ids, replies = append(ids, id), append(replies, body)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	if len(replies) != 24 {
		return nil, nil, fmt.Errorf("expected 24 saved replies before rollover, got %d", len(replies))
	}
	return ids, replies, nil
}

// Inspect the post tab's actual stream independently of the rendered page.
func (r *reader) checkWindow(snapshots int, want []string, href string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.messages) != snapshots {
		return fmt.Errorf("received %d snapshots, want %d", len(r.messages), snapshots)
	}
	msg := r.messages[snapshots-1]
	if n := strings.Count(msg, "data-tram-item"); n != len(want) {
		return fmt.Errorf("received %d replies on the wire, want %d", n, len(want))
	}
	if (href == "" && strings.Contains(msg, "?before=")) || (href != "" && strings.Count(msg, `href="`+href+`"`) != 1) {
		return errors.New("wrong earlier link on the wire")
	}
	for _, body := range want {
		_, rest, ok := strings.Cut(msg, "</time>"+html.EscapeString(body)+"</p>")
		if !ok {
			return errors.New("missing or misordered reply on the wire")
		}
		msg = rest
	}
	return nil
}

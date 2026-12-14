package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/tramhq/tram/db"
)

func discussionAcrossCopies(ctx context.Context, binary, database, mode string, d *db.Database) (err error) {
	dir := filepath.Dir(binary)
	root, err := os.MkdirTemp(dir, "objects-*")
	if err != nil {
		return err
	}
	serve := func(env ...string) (*server, error) {
		cwd, err := os.MkdirTemp(dir, "run-*")
		if err != nil {
			return nil, err
		}
		env = append(env, "BLOG_STORAGE_ROOT="+root, "BLOG_CACHE="+mode)
		return start(ctx, cwd, binary, database, env...)
	}
	// During rollout only the reading copy opts in to watching for changes.
	writer, err := serve()
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, writer.stop(), writer.verifyStopped()) }()
	peer, err := serve("BLOG_LIVE=database")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, peer.stop(), peer.verifyStopped()) }()
	owner, err := addAndSignIn(ctx, writer, binary, database, "author:add", "writer-"+mode+"@example.test", rand.Text())
	if err != nil {
		return err
	}
	token, err := owner.formToken(ctx, "/posts")
	if err != nil {
		return err
	}
	path, err := publish(ctx, owner, url.Values{"_csrf": {token}})
	if err != nil {
		return err
	}
	const first = "Before the reader joined"
	if err := saveReply(ctx, writer, path, first); err != nil {
		return err
	}
	return withBrowser(ctx, func(tab context.Context) error {
		guest := &reader{tab: tab, path: path}
		if err := guest.open(peer); err != nil {
			return err
		}
		if err := guest.sees(first); err != nil {
			return fmt.Errorf("opening discussion: %w", err)
		}
		if err := guest.eval(`
			const field = discussion.draft = discussion.frame.querySelector("textarea");
			field.value = "Still typing";
			field.focus();
			field.setSelectionRange(2, 7);`); err != nil {
			return err
		}
		if err := checkPostDownloads(tab, path, false); err != nil {
			return err
		}

		// Do not follow the redirect. A fresh read or a later write could
		// otherwise hide a missed notification to the existing reader.
		const reply = "From the other copy"
		started := time.Now()
		if _, err := writer.post(tab, path+"/comments", url.Values{"body": {reply}}); err != nil {
			return err
		}
		if err := guest.checkDelivery(token, first, reply, false); err != nil {
			return fmt.Errorf("reply on original page: %w", err)
		}
		fmt.Println(mode, "cache: guest POST to visible reply", time.Since(started).Round(time.Millisecond))

		// Leave a full polling interval both while the new reply is
		// uncommitted and after rollback. Neither should send a snapshot.
		waitForPoll := func() error {
			select {
			case <-tab.Done():
				return tab.Err()
			case <-time.After(1200 * time.Millisecond):
				return guest.originalStream(2)
			}
		}
		tx, err := d.BeginTx(tab, nil)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(tab, "INSERT INTO comments (post_id, body) VALUES ($1, 'Rolled back')", strings.TrimPrefix(path, "/posts/"))
		if err == nil {
			err = waitForPoll()
		}
		if err := errors.Join(err, tx.Rollback()); err != nil {
			return fmt.Errorf("uncommitted reply: %w", err)
		}
		if err := waitForPoll(); err != nil {
			return fmt.Errorf("after rollback: %w", err)
		}

		const notes = "Shared attachment"
		endpoint := path + "/attachments"
		started = time.Now()
		if err := uploadFile(tab, owner, endpoint, token, "notes.txt", notes, http.StatusSeeOther); err != nil {
			return err
		}
		if err := guest.checkDelivery(token, first, reply, true); err != nil {
			return fmt.Errorf("first attachment on original page: %w", err)
		}
		fmt.Println(mode, "cache: first upload to visible link", time.Since(started).Round(time.Millisecond))
		if err := checkNotes(tab, peer, endpoint, []byte(notes)); err != nil {
			return err
		}
		fmt.Println("Verified", mode, "cache across copies: live reply, rollback, first download and uninterrupted draft")
		return nil
	})
}

func (r *reader) checkDelivery(token, first, reply string, attached bool) error {
	deadline := time.Now().Add(5 * time.Second)
	want := 2 // opening snapshot and the committed reply
	if attached {
		want++
		if err := r.waitForDownload(); err != nil {
			return errors.Join(fmt.Errorf("waiting for live download: %w (%s)", err, r.diagnose()), r.originalStream(want))
		}
	}
	if err := r.seesWithin(max(time.Millisecond, time.Until(deadline)), first, reply); err != nil {
		return errors.Join(err, r.originalStream(want))
	}
	if err := r.eval(fmt.Sprintf(`
		const field = discussion.draft;
		if (!field.isConnected || document.activeElement !== field || field.value !== "Still typing" ||
		    field.selectionStart !== 2 || field.selectionEnd !== 7)
			throw Error("lost the draft, focus or selection");
		const items = discussion.frame.querySelectorAll("p[data-tram-item]");
		for (const [i, body] of [%q, %q].entries()) {
			if (!items[i]?.getClientRects().length || !items[i].innerText.endsWith(body))
				throw Error("saved reply is not visible");
		}`, first, reply)); err != nil {
		return err
	}
	if err := checkPostDownloads(r.tab, r.path, attached); err != nil {
		return err
	}
	if err := r.checkMessages(token); err != nil {
		return err
	}
	return r.originalStream(want)
}

func (r *reader) originalStream(want int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.sockets != 1 || r.closed != 0 || r.pageReads != 1 || len(r.messages) != want {
		return fmt.Errorf("expected %d snapshots on one connection without rereading (snapshots=%d, sockets=%d, closed=%d, page requests=%d)",
			want, len(r.messages), r.sockets, r.closed, r.pageReads)
	}
	return nil
}

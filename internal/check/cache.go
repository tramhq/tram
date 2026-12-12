package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	"github.com/coder/websocket"
	"github.com/tramhq/tram/db"
)

func checkCache(ctx context.Context, dir string) error {
	return withDeployment(ctx, dir, func(binary, database string) error {
		d, err := db.Open(ctx, database)
		if err != nil {
			return err
		}
		defer d.Close()
		for _, mode := range []string{"memory", "database"} {
			if err := cacheJourney(ctx, binary, database, mode, d); err != nil {
				return fmt.Errorf("%s cache: %w", mode, err)
			}
			fmt.Println("Verified", mode, "cache hits, private forms, fresh replies, downloads and restart")
		}
		return nil
	})
}

type cachePost struct {
	path, cold, item, token string
}

const (
	nextReply   = "Next <reply>"
	commentDate = "2 Jan 2006, 15:04 UTC"
)

func cacheJourney(ctx context.Context, binary, database, mode string, d *db.Database) error {
	fmt.Println(mode, "cache: expect missing comments table errors for cold reads only")
	var post cachePost
	first := mode + " <script> & hello"
	run := func(check func(*server) error) (err error) {
		guest, err := start(ctx, filepath.Dir(binary), binary, database, "BLOG_CACHE="+mode)
		if err != nil {
			return err
		}
		defer func() { err = errors.Join(err, guest.stop(), guest.verifyStopped()) }()
		return check(guest)
	}
	if err := run(func(guest *server) error {
		owner, err := addAndSignIn(ctx, guest, binary, database, "author:add", mode+"@example.test", rand.Text())
		if err != nil {
			return err
		}
		other, err := addAndSignIn(ctx, guest, binary, database, "author:add", "reader-"+mode+"@example.test", rand.Text())
		if err != nil {
			return err
		}
		token, err := owner.formToken(ctx, "/posts")
		if err != nil {
			return err
		}
		// publish reads the empty discussion. Only warm the first post again
		// after committing a reply. Leave the second as a cold control.
		var paths [2]string
		for i, body := range []string{first, "Unrelated discussion"} {
			paths[i], err = publish(ctx, owner, url.Values{"_csrf": {token}})
			if err != nil {
				return err
			}
			if _, err := guest.post(ctx, paths[i]+"/comments", url.Values{"body": {body}}); err != nil {
				return err
			}
		}
		post.path, post.cold = paths[0], paths[1]
		page, err := owner.page(ctx, post.path)
		if err != nil {
			return err
		}
		post.token, err = tokenFromForm(page, post.path)
		if err != nil || !strings.Contains(page, `name="attachment"`) {
			return errors.New("owner missing upload form or token")
		}
		var created time.Time
		if err := d.QueryRowContext(ctx, "SELECT created_at FROM comments WHERE body = $1", first).Scan(&created); err != nil {
			return err
		}
		post.item = "<time>" + created.UTC().Format(commentDate) + "</time>" + html.EscapeString(first)
		if !strings.Contains(page, post.item) {
			return errors.New("first owner read missed the saved reply or its date")
		}

		// A rolled-back edit must leave the warm entry usable.
		tx, err := d.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		_, editErr := tx.ExecContext(ctx, "UPDATE comments SET body = 'Rolled back' WHERE body = $1", first)
		if err := errors.Join(editErr, tx.Rollback()); err != nil {
			return err
		}
		return post.warmReads(ctx, d, guest, owner, other)
	}); err != nil {
		return err
	}
	if err := storedReplies(ctx, d, mode, first, post.token); err != nil {
		return err
	}
	return run(func(guest *server) error {
		if err := withoutComments(ctx, d, func() error {
			if mode == "memory" {
				_, err := guest.expect(ctx, "GET", post.path, nil, http.StatusInternalServerError)
				return err
			}
			page, err := guest.page(ctx, post.path)
			if err != nil {
				return err
			}
			return publicReplies(page, post.token, post.item, html.EscapeString(nextReply))
		}); err != nil {
			return fmt.Errorf("after restart: %w", err)
		}
		if err := guest.get(ctx, post.cold, "Unrelated discussion"); err != nil {
			return err
		}
		page, err := guest.page(ctx, post.path)
		if err != nil {
			return err
		}
		return publicReplies(page, post.token, post.item, html.EscapeString(nextReply))
	})
}

// Check what actually reached disk, including older revisions. A private
// field could be stored even if today's template never renders it.
func storedReplies(ctx context.Context, d *db.Database, mode, first, token string) error {
	rows, err := d.QueryContext(ctx, "SELECT cache_key, payload FROM _tram_cache_entries")
	if err != nil {
		return err
	}
	defer rows.Close()
	found := false
	for rows.Next() {
		if mode == "memory" {
			return errors.New("memory mode wrote a cache entry to SQL")
		}
		var key, payload string
		if err := rows.Scan(&key, &payload); err != nil {
			return err
		}
		var replies []map[string]string
		if strings.Contains(key+payload, token) || strings.Contains(key+payload, "@example.test") ||
			json.Unmarshal([]byte(payload), &replies) != nil {
			return errors.New("unexpected or private SQL cache data")
		}
		for _, reply := range replies {
			_, err := time.Parse(commentDate, reply["Published"])
			if err != nil || len(reply) != 2 || (reply["Body"] != first && reply["Body"] != nextReply) {
				return errors.New("expected only public reply text and display date in SQL")
			}
		}
		found = found || len(replies) == 2 && replies[0]["Body"] == first && replies[1]["Body"] == nextReply
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if mode == "database" && !found {
		return errors.New("missing latest discussion in SQL cache")
	}
	return nil
}

func (post cachePost) warmReads(ctx context.Context, d *db.Database, guest, owner, other *server) error {
	var stream *websocket.Conn
	defer func() {
		if stream != nil {
			stream.CloseNow()
		}
	}()
	if err := withoutComments(ctx, d, func() error {
		if _, err := guest.expect(ctx, "GET", post.cold, nil, http.StatusInternalServerError); err != nil {
			return fmt.Errorf("cold control: %w", err)
		}
		for _, read := range []struct {
			client *server
			path   string
		}{{guest, post.path}, {other, post.path}, {guest, post.path + "/comments"}} {
			page, err := read.client.page(ctx, read.path)
			if err != nil {
				return fmt.Errorf("warm read: %w", err)
			}
			if err := publicReplies(page, post.token, post.item); err != nil {
				return fmt.Errorf("GET %s: %w", read.path, err)
			}
		}
		var err error
		stream, _, err = websocket.Dial(ctx, guest.url+post.path+"/comments", &websocket.DialOptions{
			HTTPHeader: http.Header{"Origin": {guest.url}},
		})
		if err != nil {
			return err
		}
		return post.readSnapshot(ctx, stream, "", post.item)
	}); err != nil {
		return err
	}

	endpoint := post.path + "/attachments"
	if err := rejectUpload(ctx, guest, endpoint, "", http.StatusUnauthorized); err != nil {
		return err
	}
	otherToken, err := other.formToken(ctx, "/posts")
	if err != nil {
		return err
	}
	if err := rejectUpload(ctx, other, endpoint, otherToken, http.StatusForbidden); err != nil {
		return err
	}
	const filename = "notes & dates.txt"
	const notes = "Attached to a warm discussion"
	if err := uploadFile(ctx, owner, endpoint, post.token, filename, notes, http.StatusSeeOther); err != nil {
		return err
	}
	if err := post.readSnapshot(ctx, stream, filename, post.item); err != nil {
		return fmt.Errorf("upload on a warm discussion: %w", err)
	}
	for _, reader := range []*server{owner, guest} {
		page, err := reader.page(ctx, post.path)
		if err != nil {
			return err
		}
		if !strings.Contains(page, "Download "+html.EscapeString(filename)) {
			return errors.New("missing new attachment on warm post")
		}
		if err := publicReplies(page, post.token, post.item); err != nil {
			return err
		}
	}
	if err := checkDownload(ctx, guest, endpoint, filename, []byte(notes)); err != nil {
		return err
	}
	if err := saveReply(ctx, guest, post.path, nextReply); err != nil {
		return err
	}
	return post.readSnapshot(ctx, stream, filename, post.item, html.EscapeString(nextReply))
}

// Only in the disposable deployment. Keep revision reads available while
// making a direct load fail, even on SQLite with quoted identifiers.
func withoutComments(ctx context.Context, d *db.Database, probe func() error) (err error) {
	if _, err := d.ExecContext(ctx, "ALTER TABLE comments RENAME TO offline_comments"); err != nil {
		return err
	}
	defer func() {
		_, restore := d.ExecContext(ctx, "ALTER TABLE offline_comments RENAME TO comments")
		err = errors.Join(err, restore)
	}()
	return probe()
}

func (post cachePost) readSnapshot(ctx context.Context, stream *websocket.Conn, filename string, items ...string) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	_, data, err := stream.Read(ctx)
	if err != nil {
		return fmt.Errorf("stream: %w", err)
	}
	if strings.Contains(string(data), "<form") {
		return errors.New("stream included form controls")
	}
	message := string(data)
	target := "post-" + strings.TrimPrefix(post.path, "/posts/")
	if strings.Count(message, `target="`+target+`-replies"`) != 1 {
		return errors.New("expected a single update to this discussion")
	}
	if filename != "" {
		if strings.Count(message, `target="`+target+`-attachment"`) != 1 ||
			strings.Count(message, `href="`+post.path+`/attachments"`) != 1 ||
			strings.Count(message, "Download "+html.EscapeString(filename)) != 1 {
			return errors.New("expected one public attachment update with the escaped filename and correct link")
		}
	}
	return publicReplies(message, post.token, items...)
}

func publicReplies(page, token string, items ...string) error {
	for _, private := range []string{token, "_csrf", `name="attachment"`, "multipart/form-data"} {
		if strings.Contains(page, private) {
			return errors.New("owner control or form token leaked")
		}
	}
	if strings.Count(page, "data-tram-item") != len(items) || strings.Contains(page, "<script> & hello") || strings.Contains(page, nextReply) {
		return errors.New("unexpected reply count or unescaped reply")
	}
	for _, item := range items {
		if strings.Count(page, item) != 1 {
			return errors.New("expected each escaped reply exactly once")
		}
	}
	return nil
}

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
		modes := []string{"memory", "database"}
		for _, mode := range modes {
			if err := cacheJourney(ctx, binary, database, mode, d); err != nil {
				return fmt.Errorf("%s cache: %w", mode, err)
			}
			fmt.Println("Verified", mode, "cache hits, private forms, fresh replies, downloads, restart and earlier pages")
		}
		// The checks above inspect every stored cache entry. Only now add
		// fresh discussions for the two running copies.
		for _, mode := range modes {
			if err := discussionAcrossCopies(ctx, binary, database, mode, d); err != nil {
				return fmt.Errorf("%s cache across copies: %w", mode, err)
			}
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
	if err := post.storedReplies(ctx, d, mode, first, nil); err != nil {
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
		page, err := guest.page(ctx, post.path)
		if err != nil {
			return err
		}
		if err := publicReplies(page, post.token, post.item, html.EscapeString(nextReply)); err != nil {
			return err
		}
		if err := post.readHistory(ctx, d, guest, mode, first); err != nil {
			return fmt.Errorf("reading earlier pages: %w", err)
		}
		return guest.get(ctx, post.cold, "Unrelated discussion")
	})
}

type cachedReply struct{ Body, Published string }

type cachedPage struct {
	Items      []cachedReply
	NextBefore string
}

// Add a full page in one commit. Both original replies now belong to
// history. Each cursor must return its own page without filling a cache slot.
func (post cachePost) readHistory(ctx context.Context, d *db.Database, guest *server, mode, first string) error {
	tx, err := d.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var page cachedPage
	var cursors [2]string
	for i := range 25 {
		body := fmt.Sprintf("Comment [%d]", i)
		var id string
		var created time.Time
		if err := tx.QueryRowContext(ctx, "INSERT INTO comments (post_id, body) VALUES ($1, $2) RETURNING id, created_at",
			strings.TrimPrefix(post.path, "/posts/"), body).Scan(&id, &created); err != nil {
			return err
		}
		if i < len(cursors) {
			cursors[i] = id
		}
		page.Items = append(page.Items, cachedReply{body, created.UTC().Format(commentDate)})
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	page.NextBefore = cursors[0]
	before := post.path + "/comments?before="
	if err := guest.get(ctx, post.path, `href="`+before+page.NextBefore+`"`); err != nil {
		return err
	}
	want := []string{post.item, html.EscapeString(nextReply)}
	for i, cursor := range cursors {
		body, err := guest.page(ctx, before+cursor)
		if err != nil {
			return err
		}
		if err := publicReplies(body, post.token, want...); err != nil {
			return err
		}
		want = append(want, page.Items[i].Body)
	}
	return post.storedReplies(ctx, d, mode, first, &page)
}

// Check what actually reached disk, including older revisions. A private
// field could be stored even if today's template never renders it.
func (post cachePost) storedReplies(ctx context.Context, d *db.Database, mode, first string, full *cachedPage) error {
	// The only committed changes here are inserts. Match each revision to
	// its exact public JSON, including the empty page and display dates.
	key := func(path string, revision int) string {
		return fmt.Sprintf(`verified/"comments"/"post_id"/%s/"public-replies-v2"/%d`, strings.TrimPrefix(path, "/posts/"), revision)
	}
	const empty = `{"Items":[],"NextBefore":""}`
	want := map[string]string{key(post.path, 0): empty, key(post.cold, 0): empty}
	var page cachedPage
	for i, body := range []string{first, nextReply} {
		var created time.Time
		if err := d.QueryRowContext(ctx, "SELECT created_at FROM comments WHERE post_id = $1 AND body = $2", strings.TrimPrefix(post.path, "/posts/"), body).Scan(&created); err != nil {
			return err
		}
		page.Items = append(page.Items, cachedReply{body, created.UTC().Format(commentDate)})
		payload, err := json.Marshal(page)
		if err != nil {
			return err
		}
		want[key(post.path, i+1)] = string(payload)
	}
	latest := key(post.path, len(page.Items))
	if full != nil {
		latest = key(post.path, len(page.Items)+len(full.Items))
		payload, err := json.Marshal(full)
		if err != nil {
			return err
		}
		want[latest] = string(payload)
	}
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
		expected, ok := want[key]
		if !ok || payload != expected || strings.Contains(key+payload, post.token) || strings.Contains(key+payload, "@example.test") {
			return errors.New("unexpected or private SQL cache data")
		}
		delete(want, key)
		found = found || key == latest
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

package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/internal/testdb"
	"github.com/tramhq/tram/internal/testsmtp"
)

func init() {
	flag.String("previous-blog", "", "absolute path to the trusted blog executable before drafts")
	flag.String("draft-blog", "", "absolute path to the trusted blog executable with drafts")
}

func TestDraftHandoff(t *testing.T) {
	runHandoff(t, "previous-blog", "draft-blog", draftHandoff)
}

func runHandoff(t *testing.T, before, after string, trial func(*testing.T, journal, journal, string)) {
	t.Helper()
	requested := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == before || f.Name == after {
			requested = true
		}
	})
	if !requested {
		t.Skipf("supply -%s and -%s to test switching binaries", before, after)
	}
	load := func(name string) journal {
		path := flag.Lookup(name).Value.String()
		if !filepath.IsAbs(path) {
			t.Fatalf("both -%s and -%s must be absolute paths", before, after)
		}
		image, err := os.ReadFile(path)
		if err != nil || len(image) == 0 {
			t.Fatal("cannot read blog executable")
		}
		return journal{binary: path, hash: sha256.Sum256(image)}
	}
	old, next := load(before), load(after)
	if old.hash == next.hash {
		t.Fatal("the two blog executables are identical")
	}
	if os.Getenv("TRAM_TEST_POSTGRES_URL") == "" {
		t.Fatal("handoff needs TRAM_TEST_POSTGRES_URL")
	}
	postgres := testdb.URL(t)
	t.Run("SQLite", func(t *testing.T) { trial(t, old, next, filepath.Join(t.TempDir(), "blog.sqlite3")) })
	t.Run("PostgreSQL", func(t *testing.T) { trial(t, old, next, postgres) })
}

func (j journal) migrate(t *testing.T) {
	t.Helper()
	cmd := command(t.Context(), j.cwd, j.binary, "migrate")
	cmd.Env = append(cmd.Env, "DATABASE_URL="+j.database)
	cmd.Stdout, cmd.Stderr = nil, nil
	if err := cmd.Run(); err != nil {
		t.Fatal("migrate:", err)
	}
}

func draftHandoff(t *testing.T, old, next journal, database string) {
	ctx, dir := t.Context(), t.TempDir()
	old.cwd, next.cwd = dir, dir
	old.database, next.database = database, database
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must := func(s string, err error) string {
		t.Helper()
		check(err)
		return s
	}
	match := func(pattern, page string) string {
		t.Helper()
		m := regexp.MustCompile(pattern).FindStringSubmatch(page)
		if m == nil {
			t.Fatal("missing link or form field", pattern)
		}
		return m[1]
	}

	first, second := rand.Text(), rand.Text()
	const other = "second@example.test"
	const contents = "Original upload"
	var post, archive, markdown string
	t.Log("Publish and attach a file before the upgrade")
	old.migrate(t)
	check(old.run(ctx, pending, func(s *server, _ *testsmtp.Recorder) error {
		author, token, err := signIn(ctx, s, old.binary, database, first)
		check(err)
		_, err = addAndSignIn(ctx, s, old.binary, database, "author:add", other, second)
		check(err)
		must(author.expect(ctx, "GET", "/drafts", nil, 404))
		post = must(publish(ctx, author, url.Values{"_csrf": {token}}))
		check(uploadFile(ctx, author, post+"/attachments", must(author.formToken(ctx, post)), "notes.txt", contents, 303))
		archive = match(`href="(/archive/[0-9]+/[0-9]+)"`, must(s.page(ctx, "/posts")))
		markdown = match(`href="(/[^"]+\.md)"`, must(s.page(ctx, post)))
		return checkNotes(ctx, s, post+"/attachments", []byte(contents))
	}))

	// Read the owner between processes, without competing with the SQLite worker.
	conn, err := db.Open(ctx, database)
	if err != nil {
		t.Fatal("cannot open isolated test database")
	}
	var id string
	err = conn.QueryRowContext(ctx, "SELECT author_id FROM posts WHERE id = 1").Scan(&id)
	check(conn.Close())
	check(err)
	if id == "" {
		t.Fatal("missing original author")
	}

	title, body, unsent, foreign := rand.Text(), rand.Text(), rand.Text(), rand.Text()
	const published = "Published during rollback"
	const reply = "Reader reply"
	late := rand.Text()
	clean := func(page string) {
		t.Helper()
		for _, private := range []string{title, body, unsent, foreign, late} {
			if strings.Contains(page, private) {
				t.Fatal("disclosed private draft text")
			}
		}
	}
	public := func(reader *server, after bool) {
		t.Helper()
		for _, path := range []string{"/posts", archive, post, post + "/comments"} {
			page := must(reader.page(ctx, path))
			clean(page)
			if path == "/posts" || path == archive {
				// The second post may fall in the next month.
				if !strings.Contains(page, "Tram &lt;news&gt;") || (path == "/posts" && strings.Contains(page, published) != after) {
					t.Fatal("wrong public posts at", path)
				}
			}
		}
		check(reader.get(ctx, post, "First edition"))
		check(checkNotes(ctx, reader, post+"/attachments", []byte(contents)))
		req, err := http.NewRequestWithContext(ctx, "GET", reader.url+markdown, nil)
		check(err)
		res, err := reader.client.Do(req)
		check(err)
		defer res.Body.Close()
		text, err := io.ReadAll(res.Body)
		check(err)
		if res.StatusCode != 200 || string(text) != "First edition" {
			t.Fatal("original Markdown changed")
		}
		if after {
			check(reader.get(ctx, "/posts/2", "Second edition"))
			check(reader.get(ctx, post, reply))
			return
		}
		for _, path := range []string{"/posts/2", "/posts/2/comments", strings.Replace(markdown, "/1.md", "/2.md", 1)} {
			must(reader.expect(ctx, "GET", path, nil, 404))
		}
		must(reader.expect(ctx, "POST", "/posts/2/comments", url.Values{"body": {reply}}, 404))
	}
	// A digest already queued before the switch can arrive on the next boot.
	// Require the new totals and reply, and check every earlier delivery too.
	activity := func(inbox *testsmtp.Recorder, stage string, after bool) error {
		deadline, cancel := context.WithTimeout(ctx, 15*time.Second)
		defer cancel()
		gotReply, gotDigest := false, false
		for !gotDigest || (after && !gotReply) {
			d, err := inbox.Next(deadline)
			if err != nil {
				if !after {
					return fmt.Errorf("%s waiting for first scheduled digest: %w", stage, err)
				}
				return fmt.Errorf("%s received updated scheduled digest=%t, reader notification=%t: %w", stage, gotDigest, gotReply, err)
			}
			subject, text, err := readMessage(d, notifyEditor)
			if err != nil {
				t.Fatal("could not read editor mail")
			}
			text = strings.TrimSuffix(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
			switch {
			case subject == "Tram Journal activity" && text == "Posts: 1\nReplies: 0\n\nLatest post: "+postTitle:
				if after {
					t.Log("received an earlier one-post digest after restart")
				} else {
					gotDigest = true
				}
			case after && subject == "Tram Journal activity" && text == "Posts: 2\nReplies: 1\n\nLatest post: "+published:
				gotDigest = true
			case after && !gotReply && subject == notifySubject && checkReply(text, reply) == nil:
				gotReply = true
			default:
				t.Fatal("unexpected editor mail during handoff")
			}
		}
		return nil
	}
	owner := func(s *server) *server {
		who, err := login(ctx, s, authorEmail, first)
		check(err)
		check(who.get(ctx, "/posts", `href="/drafts"`))
		return who
	}
	draft := func(who *server, revision, heading, text string) url.Values {
		page := must(who.page(ctx, "/drafts"))
		if revision == "0" {
			clean(page)
		}
		form := match(`(?s)(<form[^>]*action="/drafts"[^>]*>.*?</form>)`, page)
		for _, field := range []string{`method="post"`, `name="title"`, `name="body"`, `name="revision" value="` + revision + `"`} {
			if !strings.Contains(form, field) {
				t.Fatal("missing draft control", field)
			}
		}
		if revision == "1" && (!strings.Contains(form, title) || !strings.Contains(form, body) ||
			strings.Contains(form, unsent) || strings.Contains(form, foreign)) {
			t.Fatal("saved draft changed")
		}
		return url.Values{"_csrf": {must(tokenFromForm(form, "/drafts"))}, "title": {heading}, "body": {text}, "revision": {revision}}
	}
	checkOther := func(b *server) {
		page := must(b.page(ctx, "/drafts"))
		if !strings.Contains(page, foreign) || strings.Contains(page, title) || strings.Contains(page, body) || strings.Contains(page, unsent) {
			t.Fatal("second account should see only its own draft")
		}
	}
	const schedule = "BLOG_DIGEST_CRON=@every 2s"
	var author *server
	var open url.Values
	t.Log("Upgrade in place, save, sign out and check both accounts")
	next.migrate(t)
	check(next.run(ctx, delivery, func(s *server, inbox *testsmtp.Recorder) error {
		a := owner(s)
		values := draft(a, "0", title, body)
		if must(a.post(ctx, "/drafts", values)) != "/drafts" {
			t.Fatal("wrong save redirect")
		}
		must(a.post(ctx, "/sign_outs", url.Values{"_csrf": {must(a.formToken(ctx, "/posts"))}}))
		must(a.expect(ctx, "GET", "/drafts", nil, 401))
		must(a.expect(ctx, "POST", "/drafts", values, 401))
		must(s.expect(ctx, "GET", "/drafts", nil, 401))
		b, err := login(ctx, s, other, second)
		check(err)
		// Try to select the first author's workspace from the second account.
		clean(must(b.page(ctx, "/drafts?author_id="+url.QueryEscape(id))))
		own := draft(b, "0", foreign, foreign)
		own.Set("author_id", id)
		must(b.post(ctx, "/drafts", own))
		checkOther(b)
		public(b, false)
		public(s, false)
		author = owner(s)
		clean(must(author.page(ctx, "/my_posts")))
		open = draft(author, "1", unsent, unsent)
		return activity(inbox, "new server after upgrade", false)
	}, schedule))

	t.Log("Roll back just the binary and submit the still-open form once")
	check(old.run(ctx, delivery, func(s *server, inbox *testsmtp.Recorder) error {
		author.url = s.url
		check(author.get(ctx, "/posts", authorEmail))
		must(author.expect(ctx, "POST", "/drafts", open, 404))
		public(s, false)
		return activity(inbox, "old server during rollback", false)
	}, schedule))
	check(old.run(ctx, pending, func(s *server, _ *testsmtp.Recorder) error {
		author.url = s.url
		// Control: the old publishing route ignores an extra draft intent.
		values := url.Values{"_csrf": {must(author.formToken(ctx, "/posts"))}, "title": {published}, "body": {"Second edition"}, "intent": {"draft"}}
		if must(author.post(ctx, "/posts", values)) != "/posts/2" {
			t.Fatal("old app did not publish the second post")
		}
		check(saveReply(ctx, s, post, reply))
		public(s, true)
		return nil
	}))
	check(checkOwner(ctx, database))

	t.Log("Switch forward and reopen the saved revision, posts, reply and attachment")
	check(next.run(ctx, delivery, func(s *server, inbox *testsmtp.Recorder) error {
		check(activity(inbox, "new server after switching forward", true))
		public(s, true)
		a := owner(s)
		draft(a, "1", unsent, unsent)
		b, err := login(ctx, s, other, second)
		check(err)
		checkOther(b)
		public(b, true)
		check(s.get(ctx, post, `action="`+post+`/comments"`))
		settings := post + "/reply_settings"
		form := url.Values{"_csrf": {must(a.formToken(ctx, settings))}, "closed": {"true"}}
		if must(a.post(ctx, settings, form)) != post {
			t.Fatal("wrong redirect after closing replies")
		}
		return s.get(ctx, post, "Replies are closed.")
	}, schedule))

	t.Log("Roll back with replies closed, sending only reads to the older blog")
	check(old.run(ctx, pending, func(s *server, _ *testsmtp.Recorder) error {
		public(s, true)
		return nil
	}))

	t.Log("Submit the reader’s open form only after switching forward")
	check(next.run(ctx, pending, func(s *server, _ *testsmtp.Recorder) error {
		res, err := s.client.PostForm(s.url+post+"/comments", url.Values{"body": {late}})
		check(err)
		defer res.Body.Close()
		page, err := io.ReadAll(res.Body)
		check(err)
		if res.StatusCode != http.StatusConflict || !strings.Contains(string(page), late+"</textarea>") {
			t.Fatal("expected a conflict with the reader's unsent reply ready to copy")
		}
		public(s, true)
		return s.get(ctx, post, "Replies are closed.")
	}))
}

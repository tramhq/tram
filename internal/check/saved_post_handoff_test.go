package main

import (
	"context"
	"crypto/rand"
	"errors"
	"flag"
	"html"
	"net"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/internal/testdb"
	"github.com/tramhq/tram/internal/testsmtp"
)

const notifySender = "journal@example.test"

func init() {
	flag.String("before-saves-blog", "", "absolute path to the trusted blog executable before saved posts")
	flag.String("saves-blog", "", "absolute path to the trusted blog executable with saved posts")
}

func TestSavedPostHandoff(t *testing.T) {
	runHandoff(t, "before-saves-blog", "saves-blog", savedPostHandoff)
}

func savedPostHandoff(t *testing.T, old, next journal, database string) {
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

	const readerEmail = "reader@example.test"
	const list = "/bookmarks"
	replies := []string{"Before upgrade", "After saving", "During rollback", "After delivery"}
	var author, reader *server
	var post, token string
	t.Log("Publish on the old server and leave the first notification pending")
	old.migrate(t)
	check(old.run(ctx, pending, func(s *server, _ *testsmtp.Recorder) error {
		var err error
		author, token, err = signIn(ctx, s, old.binary, database, rand.Text())
		check(err)
		reader, err = addAndSignIn(ctx, s, old.binary, database, "author:add", readerEmail, rand.Text())
		check(err)
		post = must(publish(ctx, author, url.Values{"_csrf": {token}}))
		return saveReply(ctx, s, post, replies[0])
	}))
	checkPendingReplies(t, database, replies[:1])

	save := post + "/saves"
	resume := func(s *server, accepted []string) {
		author.url, reader.url = s.url, s.url
		check(publicReplies(must(s.page(ctx, post)), token, accepted...))
		check(author.get(ctx, "/posts", authorEmail))
		check(reader.get(ctx, "/posts", readerEmail))
		check(author.get(ctx, post+"/reply_settings", html.EscapeString(postTitle)))
		must(reader.expect(ctx, "GET", post+"/reply_settings", nil, 403))
	}
	privateSave := func(s *server) {
		link := `href="` + post + `"`
		saved := must(reader.page(ctx, list))
		if strings.Count(saved, link) != 1 || !strings.Contains(saved, html.EscapeString(postTitle)) {
			t.Fatal("reader should see the saved post once")
		}
		empty := must(author.page(ctx, list))
		if !strings.Contains(empty, "No saved posts yet.") || strings.Contains(empty, link) || strings.Contains(empty, html.EscapeString(postTitle)) {
			t.Fatal("author should have an empty reading list")
		}
		check(reader.get(ctx, save, `name="saved" value="false"`))
		check(author.get(ctx, save, `name="saved" value="true"`))
		must(s.expect(ctx, "GET", list, nil, 401))
		must(s.expect(ctx, "GET", save, nil, 401))
	}

	t.Log("Upgrade, save as the reader and add a second reply")
	next.migrate(t)
	checkPendingReplies(t, database, replies[:1])
	check(next.run(ctx, pending, func(s *server, _ *testsmtp.Recorder) error {
		resume(s, replies[:1])
		check(reader.get(ctx, list, "No saved posts yet."))
		values := url.Values{"_csrf": {must(reader.formToken(ctx, save))}, "saved": {"true"}}
		if must(reader.post(ctx, save, values)) != list {
			t.Fatal("saving should redirect to the reading list")
		}
		privateSave(s)
		return saveReply(ctx, s, post, replies[1])
	}))
	checkPendingReplies(t, database, replies[:2])

	t.Log("Switch back without migrating and reply on the old server")
	check(old.run(ctx, pending, func(s *server, _ *testsmtp.Recorder) error {
		resume(s, replies[:2])
		must(reader.expect(ctx, "GET", list, nil, 404))
		must(reader.expect(ctx, "GET", save, nil, 404))
		return saveReply(ctx, s, post, replies[2])
	}))
	checkPendingReplies(t, database, replies[:3])

	// No worker is interrupted between SMTP acceptance and acknowledgement.
	// A crash there can still cause redelivery.
	deliver := func(fresh bool) {
		var inbox *testsmtp.Recorder
		check(next.run(ctx, delivery, func(s *server, recorder *testsmtp.Recorder) error {
			inbox = recorder
			resume(s, replies[:3])
			privateSave(s)
			want := replies[:3]
			if fresh {
				check(saveReply(ctx, s, post, replies[3]))
				check(publicReplies(must(s.page(ctx, post)), token, replies...))
				want = replies[3:]
			}
			receiveReplies(t, inbox, want)
			return noMoreMail(ctx, inbox)
		}))
		// journal.run has now stopped the worker and closed the recorder.
		if _, err := inbox.Next(ctx); !errors.Is(err, net.ErrClosed) {
			t.Fatal("unexpected buffered delivery after shutdown")
		}
		checkPendingReplies(t, database, nil)
	}
	t.Log("Return to the upgraded server and deliver all three notifications")
	next.migrate(t)
	checkPendingReplies(t, database, replies[:3])
	deliver(false)
	t.Log("Restart and expect only the fourth notification")
	deliver(true)
}

func checkPendingReplies(t *testing.T, database string, replies []string) {
	t.Helper()
	conn, err := db.OpenReader(t.Context(), database)
	if err != nil {
		t.Fatal(testdb.Diagnostic("cannot open handoff database", err))
	}
	defer func() {
		if err := conn.Close(); err != nil {
			t.Error(testdb.Diagnostic("cannot close handoff database", err))
		}
	}()
	count := func(query string, args ...any) int {
		t.Helper()
		var n int
		if err := conn.QueryRowContext(t.Context(), query, args...).Scan(&n); err != nil {
			t.Fatal(testdb.Diagnostic("cannot count pending notifications", err))
		}
		return n
	}
	if total := count("SELECT count(*) FROM _tram_mail"); total != len(replies) {
		t.Fatalf("got %d pending messages, want %d", total, len(replies))
	}
	for _, reply := range replies {
		n := count(`SELECT count(*) FROM _tram_mail WHERE queue = 'smtp' AND attempts = 0
			AND sender = $1 AND recipient = $2 AND subject = $3 AND body = $4`,
			notifySender, notifyEditor, notifySubject, postTitle+"\n\n"+reply)
		if n != 1 {
			t.Fatalf("got %d matching pending notifications for %q, want one", n, reply)
		}
	}
}

func receiveReplies(t *testing.T, inbox *testsmtp.Recorder, replies []string) {
	t.Helper()
	wait, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	missing := slices.Clone(replies)
	for len(missing) > 0 {
		d, err := inbox.Next(wait)
		if err != nil {
			t.Fatalf("waiting for %q: %v", missing, err)
		}
		subject, body, err := readMessage(d, notifyEditor)
		if err != nil || d.From != notifySender || subject != notifySubject {
			t.Fatal("expected a comment notification from the journal to the editor")
		}
		i := slices.IndexFunc(missing, func(reply string) bool { return checkReply(body, reply) == nil })
		if i < 0 {
			t.Fatalf("duplicate or incorrect notification, still waiting for %q", missing)
		}
		missing = slices.Delete(missing, i, i+1)
	}
}

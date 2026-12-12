package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"html"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	"github.com/tramhq/tram/internal/testsmtp"
)

// Give the digest different totals and a latest title distinct from the post
// that received the reply. Only the first process receives HTTP requests.
func scheduled(ctx context.Context, dir string) error {
	return withDeployment(ctx, dir, func(binary, database string) (err error) {
		reply, title := "Reply "+rand.Text(), "Second edition & "+rand.Text()
		if err := publishActivity(ctx, binary, database, reply, title); err != nil {
			return fmt.Errorf("publishing before restart: %w", err)
		}

		inbox, err := testsmtp.Listen()
		if err != nil {
			return err
		}
		defer func() { err = errors.Join(err, inbox.Close()) }()
		s, err := start(ctx, filepath.Dir(binary), binary, database,
			"TRAM_SMTP_ADDR="+inbox.Addr(), "BLOG_DIGEST_CRON=@every 2s")
		if err != nil {
			return err
		}
		defer func() { err = errors.Join(err, s.stop(), s.verifyStopped()) }()
		return receiveActivity(ctx, inbox, reply, title)
	})
}

func publishActivity(ctx context.Context, binary, database, reply, title string) (err error) {
	s, err := start(ctx, filepath.Dir(binary), binary, database)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, s.stop(), s.verifyStopped()) }()
	author, token, err := signIn(ctx, s, binary, database, rand.Text())
	if err != nil {
		return err
	}
	path, err := publish(ctx, author, url.Values{"_csrf": {token}})
	if err != nil {
		return err
	}
	if err := saveReply(ctx, s, path, reply); err != nil {
		return err
	}
	path, err = author.post(ctx, "/posts", url.Values{"_csrf": {token}, "title": {title}, "body": {"Latest edition"}})
	if err != nil {
		return err
	}
	return s.get(ctx, path, html.EscapeString(title))
}

func receiveActivity(ctx context.Context, inbox *testsmtp.Recorder, reply, title string) error {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	// The queued reply and scheduled mail may arrive in either order.
	var replies, digests int
	var first time.Time
	for replies == 0 || digests < 2 {
		d, err := inbox.Next(ctx)
		if err != nil {
			return fmt.Errorf("waiting for one reply and two scheduled digests (reply notifications: %d, spaced digests: %d): %w", replies, digests, err)
		}
		subject, text, err := readMessage(d, notifyEditor)
		if err != nil {
			return err
		}
		switch subject {
		case notifySubject:
			if err := checkReply(text, reply); err != nil {
				return err
			}
			replies++
			if replies > 1 {
				return errors.New("duplicate reply notification")
			}
		case "Tram Journal activity":
			want := "Posts: 2\nReplies: 1\n\nLatest post: " + title
			text = strings.TrimSuffix(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
			if text != want {
				return fmt.Errorf("digest body: wanted %q, got %q", want, text)
			}
			// A burst on startup alone does not establish recurrence.
			// Allow delayed deliveries to arrive together and keep waiting.
			if first.IsZero() {
				first = time.Now()
				digests++
			} else if time.Since(first) >= time.Second {
				digests++
			}
		default:
			return fmt.Errorf("unexpected message subject %q", subject)
		}
	}
	fmt.Println("Verified recurring activity digests without HTTP requests after restart")
	return nil
}

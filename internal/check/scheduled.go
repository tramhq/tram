package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"html"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/internal/testdb"
	"github.com/tramhq/tram/internal/testsmtp"
)

// Give the digest different totals and a latest title distinct from the post
// that received the reply. Only the first process receives HTTP requests.
func scheduled(ctx context.Context, dir string) error {
	if err := withDeployment(ctx, dir, func(binary, database string) (err error) {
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
	}); err != nil {
		return err
	}

	// A final tick may already be in flight. Give the same binary a fresh
	// database so a late delivery cannot stand in for a drained job.
	binary := deployedBinary(dir)
	image, err := os.ReadFile(binary)
	if err != nil {
		return err
	}
	return databases(ctx, filepath.Dir(binary), func(database string) error {
		j := journal{binary, database, filepath.Dir(binary), sha256.Sum256(image)}
		cmd := command(ctx, j.cwd, binary, "migrate")
		cmd.Env = append(cmd.Env, "DATABASE_URL="+database)
		if err := cmd.Run(); err != nil {
			return err
		}
		return j.drainDigest(ctx)
	})
}

func (j journal) drainDigest(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	reply := "Before retirement " + rand.Text()
	if _, err := queueReply(ctx, j.binary, j.database, reply); err != nil {
		return err
	}
	d, err := db.Open(ctx, j.database)
	if err != nil {
		return err
	}
	defer d.Close()
	// Simulate an accepted PerformLater and a scheduled run in backoff.
	if _, err := d.ExecContext(ctx, `INSERT INTO _tram_jobs (queue, name, scheduled, attempts, available_at) VALUES
		('smtp', 'editor_digest', false, 0, 0), ('smtp', 'editor_digest', true, 1, $1)`, time.Now().Add(time.Hour).Unix()); err != nil {
		return err
	}
	const drain = "BLOG_DIGEST_CRON=drain"
	const wantDigest = "Posts: 1\nReplies: 1\n\nLatest post: " + postTitle
	remaining := func(want int) error {
		cmd := command(ctx, j.cwd, j.binary, "digest:remaining")
		cmd.Env = append(cmd.Env, "DATABASE_URL="+j.database, drain, "ADDR=invalid")
		var out strings.Builder
		cmd.Stdout = &out
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("digest:remaining: %w", err)
		}
		if out.String() != fmt.Sprintf("editor_digest deployment jobs remaining: %d\n", want) {
			return fmt.Errorf("digest:remaining: expected %d pending jobs", want)
		}
		return nil
	}
	if err := j.run(ctx, delivery, func(_ *server, inbox *testsmtp.Recorder) error {
		if err := receiveDigest(ctx, inbox, reply, wantDigest); err != nil {
			return err
		}
		return remaining(1)
	}, drain); err != nil {
		return fmt.Errorf("draining independent digest: %w", err)
	}

	// Make the retry due while stopped. It must still count before restart.
	if _, err := d.ExecContext(ctx, "UPDATE _tram_jobs SET available_at = 0 WHERE scheduled"); err != nil {
		return err
	}
	if err := remaining(1); err != nil {
		return err
	}
	if err := j.run(ctx, delivery, func(_ *server, inbox *testsmtp.Recorder) error {
		if err := receiveDigest(ctx, inbox, "", wantDigest); err != nil {
			return err
		}
		// An outstanding scheduled job could hide a stray tick by coalescing.
		// Force the deadline only after the retry has delivered. Allow a poll
		// each for the scheduler, job worker and SMTP worker.
		if _, err := d.ExecContext(ctx, "UPDATE _tram_schedules SET next_at = 0"); err != nil {
			return err
		}
		for range 3 {
			if err := noMoreMail(ctx, inbox); err != nil {
				return err
			}
		}
		return remaining(0)
	}, drain); err != nil {
		return fmt.Errorf("draining scheduled retry: %w", err)
	}
	fmt.Println("Verified queued reply, independent digest and scheduled retry across drain restarts")

	// Clear the check harness's 24-hour override. Bound the next deadline
	// by database time on either side of a restart that may cross 08:00 UTC.
	now := "unixepoch()"
	if d.IsPostgres() {
		now = "CAST(FLOOR(EXTRACT(EPOCH FROM statement_timestamp())) AS BIGINT)"
	}
	var before int64
	if err := d.QueryRowContext(ctx, "SELECT "+now).Scan(&before); err != nil {
		return errors.New(testdb.Diagnostic("cannot read database time before digest restart", err))
	}
	return j.run(ctx, delivery, func(_ *server, _ *testsmtp.Recorder) error {
		var ok bool
		if err := d.QueryRowContext(ctx, `SELECT EXISTS (
			SELECT 1 FROM _tram_schedules WHERE queue = 'smtp' AND name = 'editor_digest'
			AND expression = '0 8 * * *' AND next_at % 86400 = 8 * 3600
			AND next_at > $1 AND next_at <= `+now+` + 86400
		)`, before).Scan(&ok); err != nil {
			return errors.New(testdb.Diagnostic("cannot check daily digest after drain", err))
		}
		if !ok {
			return errors.New("expected the daily 08:00 UTC digest to resume after drain")
		}
		return nil
	}, "BLOG_DIGEST_CRON=")
}

func publicationDigest(ctx context.Context, database string, inbox *testsmtp.Recorder, reply string) error {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	const want = "Posts: 3\nReplies: 1\n\nLatest post: Reviewed copy"
	if err := receiveDigest(ctx, inbox, reply, want); err != nil {
		return err
	}

	// Cron accepts explicit runs too. A single delivery cannot rule out
	// tomorrow's clock or a duplicate waiting for a retry.
	d, err := db.OpenReader(ctx, database)
	if err != nil {
		return errors.New(testdb.Diagnostic("cannot read digest registration", err))
	}
	defer d.Close()
	var ok bool
	if err := d.QueryRowContext(ctx, `SELECT EXISTS (
		SELECT 1 FROM _tram_schedules WHERE queue = 'smtp' AND name = 'editor_digest'
		AND expression = 'on_demand' AND next_at = 0
	) AND NOT EXISTS (SELECT 1 FROM _tram_jobs WHERE queue = 'smtp' AND name = 'editor_digest')
	  AND NOT EXISTS (SELECT 1 FROM _tram_mail WHERE queue = 'smtp')`).Scan(&ok); err != nil {
		return errors.New(testdb.Diagnostic("cannot check digest registration and pending work", err))
	}
	if !ok {
		return errors.New("expected on-demand registration, no deadline and no pending digest or mail")
	}
	fmt.Println("Verified one activity digest for the reviewed post and no recurring schedule")
	return nil
}

func receiveDigest(ctx context.Context, inbox *testsmtp.Recorder, reply, want string) error {
	gotReply, gotDigest := reply == "", false
	for !gotReply || !gotDigest {
		msg, err := inbox.Next(ctx)
		if err != nil {
			return fmt.Errorf("waiting for mail (reply satisfied: %t, digest received: %t): %w", gotReply, gotDigest, err)
		}
		subject, body, err := readMessage(msg, notifyEditor)
		if err != nil {
			return errors.New("expected a readable message addressed to the editor")
		}
		switch {
		case subject == notifySubject && !gotReply:
			if err := checkReply(body, reply); err != nil {
				return err
			}
			gotReply = true
		case subject == "Tram Journal activity" && !gotDigest:
			if strings.TrimSuffix(body, "\n") != want {
				return errors.New("expected digest of the saved posts and reply")
			}
			gotDigest = true
		default:
			return errors.New("unexpected or duplicate mail while checking the digest")
		}
	}
	return noMoreMail(ctx, inbox)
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
			return errors.New("expected a readable message addressed to the editor")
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
				return errors.New("scheduled digest did not match the saved posts and reply")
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
			return errors.New("unexpected message subject while waiting for scheduled digests")
		}
	}
	fmt.Println("Verified recurring activity digests without HTTP requests after restart")
	return nil
}

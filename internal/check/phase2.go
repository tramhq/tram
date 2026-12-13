package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/tramhq/tram/internal/serve"
	"github.com/tramhq/tram/internal/testsmtp"
)

func phase2(ctx context.Context, dir string) error {
	if err := checkFakes(ctx, dir); err != nil {
		return fmt.Errorf("app tests: %w", err)
	}
	notes := filepath.Join(dir, notesFile)
	want, err := os.ReadFile(notes)
	if err != nil {
		return err
	}
	return withDeployment(ctx, dir, func(binary, database string) error {
		cwd, err := os.MkdirTemp(dir, "journal-*")
		if err != nil {
			return err
		}
		image, err := os.ReadFile(binary)
		if err != nil {
			return err
		}
		j := journal{binary, database, cwd, sha256.Sum256(image)}
		title := "After reset " + rand.Text()
		var path string
		if err := j.run(ctx, delivery, func(s *server, inbox *testsmtp.Recorder) error {
			path, err = j.publishAndRecover(ctx, s, inbox, title, notes)
			return err
		}); err != nil {
			return fmt.Errorf("publishing, recovering access and attaching notes: %w", err)
		}
		if err := checkOwner(ctx, database); err != nil {
			return err
		}

		reply := "Saved before restart & delivered " + rand.Text()
		if err := j.run(ctx, pending, func(s *server, _ *testsmtp.Recorder) error {
			if _, err := s.expect(ctx, "GET", previewPath, nil, http.StatusNotFound); err != nil {
				return err
			}
			return saveReply(ctx, s, path, reply)
		}); err != nil {
			return fmt.Errorf("replying with SMTP unset: %w", err)
		}
		if err := j.run(ctx, delivery, func(s *server, inbox *testsmtp.Recorder) error {
			// Let the worker deliver before any HTTP request can wake it.
			if err := receiveActivity(ctx, inbox, reply, title); err != nil {
				return err
			}
			if err := s.get(ctx, path, html.EscapeString(reply)); err != nil {
				return err
			}
			return downloadNotes(ctx, s, path, "First edition", want)
		}, "BLOG_DIGEST_CRON=@every 2s"); err != nil {
			return fmt.Errorf("delivery and public download after restart: %w", err)
		}
		if err := j.run(ctx, preview, func(s *server, inbox *testsmtp.Recorder) error {
			if err := previewReply(ctx, s, path); err != nil {
				return err
			}
			return noMoreMail(ctx, inbox)
		}); err != nil {
			return fmt.Errorf("development preview: %w", err)
		}
		fmt.Println("Verified recovery, publishing, attachment, queued reply, digests and preview with the same binary")
		return nil
	})
}

type journal struct {
	binary, database, cwd string
	hash                  [sha256.Size]byte
}

func (j journal) publishAndRecover(ctx context.Context, s *server, inbox *testsmtp.Recorder, title, notes string) (string, error) {
	author, token, err := signIn(ctx, s, j.binary, j.database, rand.Text())
	if err != nil {
		return "", fmt.Errorf("initial author sign-in: %w", err)
	}
	path, err := publish(ctx, author, url.Values{"_csrf": {token}})
	if err != nil {
		return "", fmt.Errorf("publishing the first post: %w", err)
	}
	oldToken, err := author.formToken(ctx, path)
	if err != nil {
		return "", fmt.Errorf("opening the original upload form: %w", err)
	}
	err = withBrowser(ctx, func(tab context.Context) error {
		if _, err := requestCode(tab, s, authorEmail); err != nil {
			return err
		}
		if err := changePassword(tab, s, inbox); err != nil {
			return err
		}
		if err := rejectUpload(tab, author, path+"/attachments", oldToken, http.StatusUnauthorized); err != nil {
			return fmt.Errorf("old session: %w", err)
		}
		// The digest must count both posts and identify the second as the latest.
		if err := submitPost(tab, title); err != nil {
			return err
		}
		if err := chromedp.Do(tab, chromedp.Navigate(s.url+path)); err != nil {
			return browserFailure(tab, "reopening the original post in Chrome")
		}
		// Try the old form token with the new cookie. Leave the actual
		// form untouched so the next upload uses its fresh token.
		status, err := chromedp.Run(tab, chromedp.Evaluate[int](fmt.Sprintf(`(async () => {
			const form = document.querySelector('form[enctype="multipart/form-data"]');
			const body = new FormData(form);
			body.set("_csrf", %q);
			body.set("attachment", new File(["Stale"], "stale.txt", {type:"text/plain"}));
			return (await fetch(form.action, {method:"POST", body})).status;
		})()`, oldToken), chromedp.EvalAwaitPromise))
		if err != nil {
			return browserFailure(tab, "submitting the old upload form with the new session")
		}
		if status != http.StatusForbidden {
			return fmt.Errorf("old upload form with the new session: expected 403, got %d", status)
		}
		return attachNotes(tab, path+"/attachments", notes)
	})
	return path, err
}

type mailMode int

const (
	delivery mailMode = iota
	pending
	preview
)

// Reopen SMTP for each process so a slow digest cannot be mistaken for
// mail escaping the development preview.
func (j journal) run(ctx context.Context, mode mailMode, check func(*server, *testsmtp.Recorder) error, env ...string) (err error) {
	image, err := os.ReadFile(j.binary)
	if err != nil {
		return err
	}
	if sha256.Sum256(image) != j.hash {
		return errors.New("deployed blog changed between starts")
	}
	var inbox *testsmtp.Recorder
	if mode != pending {
		inbox, err = testsmtp.Listen()
		if err != nil {
			return err
		}
		defer func() { err = errors.Join(err, inbox.Close()) }()
		env = append(env, "TRAM_SMTP_ADDR="+inbox.Addr())
	}
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	cmd := command(ctx, j.cwd, j.binary)
	cmd.Env = append(cmd.Env, "DATABASE_URL="+j.database)
	cmd.Env = append(cmd.Env, env...)
	var marker, path string
	if mode == preview {
		// Match the loopback child launched by tram dev, without rebuilding.
		marker, path = rand.Text(), previewPath
		cmd.Env = append(cmd.Env, serve.DevMarkerEnv+"="+marker, "_TRAM_DEV_LOCAL=1")
	}
	s, err := startAnnounced(cmd, cancel, marker, path)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, s.stop(), s.verifyStopped()) }()
	return check(s, inbox)
}

func checkFakes(ctx context.Context, dir string) error {
	examples := []string{"TestEditorDigest", "TestCreateComment", "TestPostAttachment"}
	if err := requireExamples(ctx, dir, examples, "./app/jobs", "./app/controllers"); err != nil {
		return err
	}
	fmt.Println("Verified blog tests with job, mail and storage fakes")
	return nil
}

// A missing or skipped example must not turn into a successful empty run.
func requireExamples(ctx context.Context, dir string, examples []string, packages ...string) error {
	args := []string{"go", "test", "-json", "-count=1", "-run", "^(" + strings.Join(examples, "|") + ")$"}
	cmd := command(ctx, dir, append(args, packages...)...)
	var log bytes.Buffer
	cmd.Stdout = &log
	if err := cmd.Run(); err != nil {
		fmt.Print(log.String())
		return err
	}
	passed := map[string]bool{}
	for dec := json.NewDecoder(&log); dec.More(); {
		var event struct{ Action, Test string }
		if err := dec.Decode(&event); err != nil {
			return err
		}
		if event.Action == "pass" {
			passed[event.Test] = true
		}
	}
	for _, name := range examples {
		if !passed[name] {
			return fmt.Errorf("%s did not pass", name)
		}
	}
	return nil
}

package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"html"
	"io"
	"mime"
	"mime/quotedprintable"
	"net/http"
	"net/mail"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/tramhq/tram/internal/testsmtp"
)

const (
	previewPath   = "/_tram/mail"
	notifyEditor  = "editor@example.test"
	notifySubject = "New comment on Tram Journal"
)

// Exercise the first part of section 11 across process boundaries. The
// check sees only HTTP and SMTP, never the queue's storage or worker API.
func notifications(ctx context.Context, dir string) error {
	tram, err := buildTram(ctx, dir)
	if err != nil {
		return err
	}
	return withDeployment(ctx, dir, func(binary, database string) (err error) {
		ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
		defer cancel()
		reply := "Saved before restart & delivered " + rand.Text()
		path, err := queueReply(ctx, binary, database, reply)
		if err != nil {
			return fmt.Errorf("saving with SMTP unset: %w", err)
		}

		// Only open the SMTP listener after the original process has exited.
		inbox, err := testsmtp.Listen()
		if err != nil {
			return err
		}
		defer func() { err = errors.Join(err, inbox.Close()) }()
		if err := receiveReply(ctx, binary, database, path, reply, inbox); err != nil {
			return fmt.Errorf("after restart: %w", err)
		}
		fmt.Println("Verified one notification for the saved reply after restart")

		// Even with SMTP configured, development mail must stay in the preview.
		env := []string{"DATABASE_URL=" + database, "TRAM_SMTP_ADDR=" + inbox.Addr()}
		err = withDev(ctx, dir, tram, env, func(ctx context.Context, s *server, log string) error {
			if err := s.awaitHeading(ctx, controllerEdit.html, true); err != nil {
				return err
			}
			if err := previewReply(ctx, s, path); err != nil {
				return err
			}
			if err := noMoreMail(ctx, inbox); err != nil {
				return err
			}
			output, err := os.ReadFile(log)
			if err != nil {
				return err
			}
			if strings.Count(string(output), previewPath) != 1 || !strings.Contains(string(output), s.url+previewPath+"\n") {
				return fmt.Errorf("expected one development link to %s", s.url+previewPath)
			}
			return nil
		})
		if err != nil {
			return fmt.Errorf("development preview: %w", err)
		}
		fmt.Println("Verified an escaped reply in the local development inbox")
		return nil
	})
}

func queueReply(ctx context.Context, binary, database, reply string) (path string, err error) {
	s, err := start(ctx, filepath.Dir(binary), binary, database)
	if err != nil {
		return "", err
	}
	defer func() { err = errors.Join(err, s.stop(), s.verifyStopped()) }()
	author, token, err := signIn(ctx, s, binary, database, rand.Text())
	if err != nil {
		return "", err
	}
	path, err = publish(ctx, author, url.Values{"_csrf": {token}})
	if err != nil {
		return "", err
	}
	if _, err := s.expect(ctx, "POST", path+"/comments", url.Values{"body": {"   "}}, http.StatusUnprocessableEntity); err != nil {
		return "", err
	}
	if err := saveReply(ctx, s, path, reply); err != nil {
		return "", err
	}
	_, err = s.expect(ctx, "GET", previewPath, nil, http.StatusNotFound)
	return path, err
}

func saveReply(ctx context.Context, s *server, path, reply string) error {
	location, err := s.post(ctx, path+"/comments", url.Values{"body": {reply}})
	if err != nil {
		return err
	}
	if location != path {
		return fmt.Errorf("reply redirected to %q instead of %q", location, path)
	}
	return s.get(ctx, path, html.EscapeString(reply))
}

func receiveReply(ctx context.Context, binary, database, path, reply string, inbox *testsmtp.Recorder) (err error) {
	s, err := start(ctx, filepath.Dir(binary), binary, database, "TRAM_SMTP_ADDR="+inbox.Addr())
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, s.stop(), s.verifyStopped()) }()
	// Delivery must start without anyone visiting the restarted blog.
	wait, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	d, err := inbox.Next(wait)
	if err != nil {
		return fmt.Errorf("waiting for SMTP delivery: %w", err)
	}
	subject, text, err := readMessage(d, notifyEditor)
	if err != nil {
		return err
	}
	if subject != notifySubject {
		return fmt.Errorf("unexpected notification subject %q", subject)
	}
	if err := checkReply(text, reply); err != nil {
		return err
	}
	if _, err := s.expect(ctx, "GET", previewPath, nil, http.StatusNotFound); err != nil {
		return err
	}
	if err := s.get(ctx, path, html.EscapeString(reply)); err != nil {
		return err
	}
	return noMoreMail(ctx, inbox)
}

// No worker fails during this delivery. Catch an extra notification (e.g.
// from the rejected form) without promising exactly-once processing on crash.
func noMoreMail(ctx context.Context, inbox *testsmtp.Recorder) error {
	wait, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	_, err := inbox.Next(wait)
	if errors.Is(err, context.DeadlineExceeded) {
		return ctx.Err()
	}
	if err != nil {
		return err
	}
	return errors.New("unexpected SMTP delivery")
}

func readMessage(d testsmtp.Delivery, recipient string) (string, string, error) {
	if len(d.To) != 1 || d.To[0] != recipient {
		return "", "", errors.New("unexpected SMTP recipients")
	}
	m, err := mail.ReadMessage(bytes.NewReader(d.Data))
	if err != nil {
		return "", "", err
	}
	subject, err := new(mime.WordDecoder).DecodeHeader(m.Header.Get("Subject"))
	if err != nil {
		return "", "", err
	}
	body := m.Body
	switch enc := strings.ToLower(m.Header.Get("Content-Transfer-Encoding")); enc {
	case "quoted-printable":
		body = quotedprintable.NewReader(body)
	case "base64":
		body = base64.NewDecoder(base64.StdEncoding, body)
	case "", "7bit", "8bit":
	default:
		return "", "", fmt.Errorf("unsupported message encoding %q", enc)
	}
	text, err := io.ReadAll(body)
	return subject, string(text), err
}

func checkReply(text, reply string) error {
	body := strings.TrimSuffix(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	if body != postTitle+"\n\n"+reply {
		return errors.New("notification did not match the published title and saved reply")
	}
	return nil
}

func previewReply(ctx context.Context, s *server, path string) error {
	reply := "<b>Fresh reply & " + rand.Text() + "</b>"
	if err := saveReply(ctx, s, path, reply); err != nil {
		return err
	}
	return awaitPreview(ctx, s, reply)
}

func awaitPreview(ctx context.Context, s *server, reply string) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	for {
		body, err := s.page(ctx, previewPath)
		if err != nil {
			return err
		}
		if strings.Contains(body, "<b>Fresh reply") || strings.Contains(body, postTitle) {
			return errors.New("unescaped comment or title in development inbox")
		}
		if strings.Contains(body, html.EscapeString(reply)) {
			for _, want := range []string{notifyEditor, notifySubject, html.EscapeString(postTitle)} {
				if !strings.Contains(body, want) {
					return fmt.Errorf("development notification missing %q", want)
				}
			}
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("waiting for escaped comment at %s: %w", previewPath, ctx.Err())
		case <-time.After(50 * time.Millisecond):
		}
	}
}

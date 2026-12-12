package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/tramhq/tram/internal/testsmtp"
)

func recovery(ctx context.Context, dir string) error {
	return withDeployment(ctx, dir, func(binary, database string) (err error) {
		inbox, err := testsmtp.Listen()
		if err != nil {
			return err
		}
		defer func() { err = errors.Join(err, inbox.Close()) }()
		s, err := start(ctx, filepath.Dir(binary), binary, database, "TRAM_SMTP_ADDR="+inbox.Addr())
		if err != nil {
			return err
		}
		defer func() { err = errors.Join(err, s.stop(), s.verifyStopped()) }()

		// Keep a signed-in browser separate so clearing cookies in Chrome
		// alone cannot pass the revocation check.
		password := rand.Text()
		author, token, err := signIn(ctx, s, binary, database, password)
		if err != nil {
			return err
		}
		if err := s.get(ctx, "/sessions", `href="/passwords"`); err != nil {
			return fmt.Errorf("finding password recovery on the sign-in page: %w", err)
		}
		var instructions string
		if err := withBrowser(ctx, func(tab context.Context) error {
			instructions, err = requestCode(tab, s, "unknown@example.test")
			return err
		}); err != nil {
			return err
		}
		if err := noMoreMail(ctx, inbox); err != nil {
			return fmt.Errorf("unknown account: %w", err)
		}
		if err := withBrowser(ctx, func(tab context.Context) error {
			known, err := requestCode(tab, s, authorEmail)
			if err != nil {
				return err
			}
			if known == "" || known != instructions {
				return errors.New("expected identical instructions for known and unknown accounts")
			}
			return changePassword(tab, s, inbox)
		}); err != nil {
			return err
		}
		post := url.Values{"_csrf": {token}, "title": {"Old session"}, "body": {"Should never be published"}}
		if _, err := author.expect(ctx, "POST", "/posts", post, http.StatusUnauthorized); err != nil {
			return fmt.Errorf("publishing with the previous session: %w", err)
		}
		login, err := author.formToken(ctx, "/sessions")
		if err != nil {
			return err
		}
		form := url.Values{"email": {authorEmail}, "password": {password}, "_csrf": {login}}
		if _, err := author.expect(ctx, "POST", "/sessions", form, http.StatusUnprocessableEntity); err != nil {
			return fmt.Errorf("signing in with the previous password: %w", err)
		}
		if err := noMoreMail(ctx, inbox); err != nil {
			return err
		}
		fmt.Println("Verified password recovery in Chrome, confirmation by email and rejection of the old session and password")
		return nil
	})
}

func requestCode(tab context.Context, s *server, email string) (string, error) {
	if err := chromedp.Do(tab, chromedp.Navigate(s.url+"/sessions")); err != nil {
		return "", browserFailure(tab, "opening sign-in in Chrome")
	}
	if _, err := chromedp.RunResponse(tab, chromedp.Click(chromedp.CSS(`a[href="/passwords"]`))); err != nil {
		return "", browserFailure(tab, "following the password recovery link in Chrome")
	}
	if err := submitForm(tab, "requesting a reset code", `input[name=code]`,
		chromedp.SendKeys(chromedp.CSS(`form[action="/passwords"] input[name=email]`), email),
		chromedp.Click(chromedp.CSS(`form[action="/passwords"] button`)),
	); err != nil {
		return "", err
	}
	location, err := chromedp.Run(tab, chromedp.Evaluate[string]("location.href"))
	if err != nil || location != s.url+"/password_resets" {
		return "", errors.New("expected a redirect to /password_resets after requesting a code")
	}
	instructions, err := chromedp.Run(tab, chromedp.Evaluate[string]("document.body.innerText"))
	if err != nil {
		return "", browserFailure(tab, "reading reset instructions in Chrome")
	}
	return instructions, nil
}

func changePassword(tab context.Context, s *server, inbox *testsmtp.Recorder) error {
	body, err := recoveryMail(tab, inbox, "Your password reset code")
	if err != nil {
		return err
	}
	code, _, ok := strings.Cut(body, "\n")
	code = strings.TrimSpace(code)
	if !ok || code == "" {
		return errors.New("missing code on first line of reset email")
	}
	password := rand.Text()
	if err := submitForm(tab, "changing the password", `form[action="/sessions"] button`,
		chromedp.SendKeys(chromedp.CSS("input[name=code]"), code),
		chromedp.SendKeys(chromedp.CSS("input[name=password]"), password),
		chromedp.SendKeys(chromedp.CSS("input[name=confirmation]"), password),
		chromedp.Click(chromedp.CSS(`form[action="/password_resets"] button`)),
	); err != nil {
		return err
	}
	location, err := chromedp.Run(tab, chromedp.Evaluate[string]("location.href"))
	if err != nil || location != s.url+"/sessions" {
		return errors.New("expected a redirect to /sessions after changing the password")
	}
	notice, err := recoveryMail(tab, inbox, "Your password has changed")
	if err != nil {
		return err
	}
	if strings.TrimSpace(notice) == "" || strings.Contains(notice, code) || strings.Contains(notice, password) {
		return errors.New("empty confirmation or credentials in confirmation")
	}
	return submitForm(tab, "signing in with the new password", `form[action="/posts"] input[name=title]`,
		chromedp.SendKeys(chromedp.CSS("input[name=email]"), authorEmail),
		chromedp.SendKeys(chromedp.CSS("input[name=password]"), password),
		chromedp.Click(chromedp.CSS(`form[action="/sessions"] button`)),
	)
}

func recoveryMail(ctx context.Context, inbox *testsmtp.Recorder, want string) (string, error) {
	wait, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	d, err := inbox.Next(wait)
	if err != nil {
		return "", fmt.Errorf("waiting for %q: %w", want, err)
	}
	subject, text, err := readMessage(d, authorEmail)
	if err != nil || subject != want {
		return "", fmt.Errorf("expected %q for the author", want)
	}
	return text, nil
}

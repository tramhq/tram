package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/tramhq/tram/internal/testsmtp"
)

// The blog also registers storage and caching. Compare everything that belongs to auth.
func compareAuth(app string) error {
	for _, name := range []string{
		"app/controllers/sessions.go",
		"app/controllers/sessions_test.go",
		"app/controllers/sign_outs.go",
		"app/controllers/passwords.go",
		"app/controllers/passwords_test.go",
		"app/controllers/password_resets.go",
		"app/mailers/passwords.go",
		"app/views/sessions/index.html",
		"app/views/passwords/index.html",
		"app/views/passwords/index_gen.go",
		"app/views/password_resets/index.html",
		"apptest/auth.go",
		"apptest/auth_test.go",
		"cmd/migrate/main.go",
		"db/setup/setup.go",
	} {
		want, err := os.ReadFile(filepath.Join("blog", name))
		if err != nil {
			return err
		}
		got, err := os.ReadFile(filepath.Join(app, name))
		if err != nil {
			return err
		}
		if name == "app/views/sessions/index.html" || name == "app/views/password_resets/index.html" {
			// Only the blog updates Saved posts. Add its exact hooks to the
			// journal HTML in memory and compare every byte of the result.
			const form = `<form class="account-form" method="post"`
			forms := 1
			if name == "app/views/sessions/index.html" {
				forms = 2
			}
			if bytes.Count(got, []byte(form)) != forms {
				return fmt.Errorf("generate auth: expected %d account forms in %s", forms, name)
			}
			if bytes.Contains(got, []byte("data-saved-change")) || bytes.Contains(got, []byte("SavedUpdates")) {
				return fmt.Errorf("generate auth: unexpected saved posts code in %s", name)
			}
			got = bytes.ReplaceAll(got, []byte(form), []byte(form+` data-saved-change="login"`))
			got = append(got, "{{ render partials.SavedUpdates() }}\n"...)
		} else {
			want = bytes.ReplaceAll(want, []byte("example.com/blog/"), []byte("example.com/journal/"))
		}
		if name == "db/setup/setup.go" {
			want = bytes.Replace(want, []byte("\t\"github.com/tramhq/tram/cache\"\n"), nil, 1)
			want = bytes.Replace(want, []byte("\t\"github.com/tramhq/tram/storage\"\n"), nil, 1)
			want = bytes.Replace(want, []byte(`auth.Schema, storage.Schema("posts"), cache.Schema(Discussion)}`), []byte("auth.Schema}"), 1)
		}
		if !bytes.Equal(got, want) {
			return fmt.Errorf("generate auth: %s differs from blog", name)
		}
	}
	return nil
}

func consumerAuth(ctx context.Context, binary, database, path string) (err error) {
	inbox, err := testsmtp.Listen()
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, inbox.Close()) }()
	guest, err := start(ctx, filepath.Dir(binary), binary, database, "TRAM_SMTP_ADDR="+inbox.Addr())
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, guest.stop(), guest.verifyStopped()) }()

	// Installing accounts must leave the app's publishing policy alone.
	if err := verifyJournal(ctx, guest, path); err != nil {
		return err
	}
	if _, err := publish(ctx, guest, url.Values{}); err != nil {
		return fmt.Errorf("anonymous publishing after generate auth: %w", err)
	}
	password := rand.Text()
	account, err := addAndSignIn(ctx, guest, binary, database, "account:add", authorEmail, password)
	if err != nil {
		return err
	}
	page, err := account.page(ctx, "/sessions")
	if err != nil {
		return err
	}
	// The first token on this page belongs to sign-in.
	_, signOut, ok := strings.Cut(page, `action="/sign_outs"`)
	if !ok || !strings.Contains(page, "Signed in as "+authorEmail) {
		return errors.New("missing account or sign-out form after login")
	}
	token, err := tokenFromForm(signOut, "/sessions")
	if err != nil {
		return err
	}
	if _, err := account.post(ctx, "/sign_outs", url.Values{"_csrf": {token}}); err != nil {
		return err
	}
	page, err = account.page(ctx, "/sessions")
	if err != nil {
		return err
	}
	if strings.Contains(page, authorEmail) || strings.Contains(page, `action="/sign_outs"`) {
		return errors.New("still signed in after sign-out")
	}
	if err := journalHistory(ctx, guest, binary, database, path, password); err != nil {
		return err
	}
	if err := resetAccount(ctx, account, inbox, password); err != nil {
		return err
	}
	fmt.Println("Verified generated accounts, public posts, sign-out and password recovery by email")
	return nil
}

func resetAccount(ctx context.Context, account *server, inbox *testsmtp.Recorder, old string) error {
	submit := func(path string, values url.Values, status int) error {
		token, err := account.formToken(ctx, path)
		if err != nil {
			return err
		}
		values.Set("_csrf", token)
		_, err = account.expect(ctx, "POST", path, values, status)
		return err
	}
	if err := submit("/passwords", url.Values{"email": {authorEmail}}, http.StatusSeeOther); err != nil {
		return err
	}
	body, err := recoveryMail(ctx, inbox, "Your password reset code")
	if err != nil {
		return err
	}
	code, _, _ := strings.Cut(body, "\n")
	password := rand.Text()
	form := url.Values{"code": {strings.TrimSpace(code)}, "password": {password}, "confirmation": {password}}
	if err := submit("/password_resets", form, http.StatusSeeOther); err != nil {
		return err
	}
	if _, err := recoveryMail(ctx, inbox, "Your password has changed"); err != nil {
		return err
	}
	login := url.Values{"email": {authorEmail}, "password": {old}}
	if err := submit("/sessions", login, http.StatusUnprocessableEntity); err != nil {
		return fmt.Errorf("previous password: %w", err)
	}
	login.Set("password", password)
	if err := submit("/sessions", login, http.StatusSeeOther); err != nil {
		return fmt.Errorf("new password: %w", err)
	}
	return account.get(ctx, "/sessions", "Signed in as "+authorEmail)
}

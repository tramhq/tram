package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/chromedp/chromedp"
	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/internal/testsmtp"
)

const authorEmail = "author@example.test"

// Use the deployed command and forms. A separate cookie jar keeps the
// reader, replies and the empty-directory scaffold checks anonymous.
func signIn(ctx context.Context, guest *server, binary, database, password string) (*server, string, error) {
	author, err := addAndSignIn(ctx, guest, binary, database, "author:add", authorEmail, password)
	if err != nil {
		return nil, "", err
	}
	token, err := author.formToken(ctx, "/posts")
	return author, token, err
}

func addAndSignIn(ctx context.Context, guest *server, binary, database, action, email, password string) (*server, error) {
	cmd := command(ctx, filepath.Dir(binary), binary, action)
	cmd.Env = append(cmd.Env, "DATABASE_URL="+database)
	cmd.Stdin = strings.NewReader(email + "\n" + password + "\n")
	cmd.Stdout, cmd.Stderr = nil, nil
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("%s: %w", action, err)
	}

	return login(ctx, guest, email, password)
}

func login(ctx context.Context, guest *server, email, password string) (*server, error) {
	author := *guest
	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, err
	}
	author.client = &http.Client{Jar: jar, CheckRedirect: direct.CheckRedirect}
	login, err := author.formToken(ctx, "/sessions")
	if err != nil {
		return nil, err
	}
	values := url.Values{"email": {email}, "password": {password}}
	if _, err := author.expect(ctx, "POST", "/sessions", values, http.StatusForbidden); err != nil {
		return nil, fmt.Errorf("login without form token: %w", err)
	}
	values.Set("_csrf", login)
	if _, err := author.post(ctx, "/sessions", values); err != nil {
		return nil, err
	}
	return &author, nil
}

func (s *server) formToken(ctx context.Context, path string) (string, error) {
	page, err := s.page(ctx, path)
	if err != nil {
		return "", err
	}
	return tokenFromForm(page, path)
}

func tokenFromForm(page, path string) (string, error) {
	match := regexp.MustCompile(`name="_csrf" value="([^"]+)"`).FindStringSubmatch(page)
	if match == nil {
		return "", fmt.Errorf("GET %s: missing form token", path)
	}
	return match[1], nil
}

func authors(ctx context.Context, dir string) error {
	return withDeployment(ctx, dir, func(binary, database string) (err error) {
		password := rand.Text()
		if err := saveDrafts(ctx, binary, database, password); err != nil {
			return fmt.Errorf("before restart: %w", err)
		}
		inbox, err := testsmtp.Listen()
		if err != nil {
			return err
		}
		defer func() { err = errors.Join(err, inbox.Close()) }()
		s, err := start(ctx, filepath.Dir(binary), binary, database,
			"TRAM_SMTP_ADDR="+inbox.Addr(), "BLOG_DIGEST_CRON=publication")
		if err != nil {
			return err
		}
		defer func() { err = errors.Join(err, s.stop(), s.verifyStopped()) }()
		form := url.Values{"title": {"Guest post"}, "body": {"First edition"}, "byline": {"Editor"}, "author_id": {"other"}}
		if _, err := s.expect(ctx, "POST", "/posts", form, http.StatusUnauthorized); err != nil {
			return fmt.Errorf("guest publishing: %w", err)
		}
		if err := resumeDrafts(ctx, s, password); err != nil {
			return fmt.Errorf("after restart: %w", err)
		}
		author, err := login(ctx, s, authorEmail, password)
		if err != nil {
			return err
		}
		token, err := author.formToken(ctx, "/posts")
		if err != nil {
			return err
		}
		for _, path := range []string{"/posts", "/sign_outs"} {
			if _, err := author.expect(ctx, "POST", path, form, http.StatusForbidden); err != nil {
				return fmt.Errorf("write without form token: %w", err)
			}
		}
		form.Set("_csrf", token)
		path, err := publish(ctx, author, form)
		if err != nil {
			return err
		}

		// Retain the pre-logout cookie. Clearing the browser alone would
		// still leave a copy of the credential usable elsewhere.
		origin, err := url.Parse(s.url)
		if err != nil {
			return err
		}
		jar := author.client.Jar
		old := jar.Cookies(origin)
		if _, err := author.post(ctx, "/sign_outs", url.Values{"_csrf": {token}}); err != nil {
			return err
		}
		if len(old) == 0 || len(jar.Cookies(origin)) != 0 {
			return errors.New("sign-out did not clear the session cookie")
		}
		jar.SetCookies(origin, old)
		if _, err := author.expect(ctx, "POST", "/posts", form, http.StatusUnauthorized); err != nil {
			return fmt.Errorf("reusing a signed-out session: %w", err)
		}
		const reply = "A guest reply"
		if err := saveReply(ctx, s, path, reply); err != nil {
			return err
		}
		if err := withBrowser(ctx, func(tab context.Context) error {
			return browserAuthor(tab, s, password)
		}); err != nil {
			return err
		}
		if err := checkOwner(ctx, database); err != nil {
			return err
		}
		if err := withBrowser(ctx, func(tab context.Context) error {
			return correctTitle(tab, s, path, password)
		}); err != nil {
			return err
		}
		if err := withBrowser(ctx, func(tab context.Context) error {
			return publishDraft(tab, s, password)
		}); err != nil {
			return err
		}
		// Wait before the search adds more posts to the worker's count.
		if err := publicationDigest(ctx, database, inbox, reply); err != nil {
			return fmt.Errorf("digest after two reviews: %w", err)
		}
		// Run the search after publishDraft counts the posts on one page.
		if err := postHistory(ctx, s, binary, database, password); err != nil {
			return err
		}
		fmt.Println("Verified Chrome publishing, title search across pages and authors, private saved posts, My posts, post ownership, two-tab title corrections, guest replies, form protection, session revocation and blank posts and replies after switching authors and going Back")
		return nil
	})
}

// The two logins must publish as the same author even though only the
// first submitted a byline and a forged ID. Inspect only the app table.
// TestCreatePost checks the exact ID against the account fixture.
func checkOwner(ctx context.Context, database string) error {
	d, err := db.Open(ctx, database)
	if err != nil {
		return err
	}
	defer d.Close()
	var count, owners int
	var owner string
	if err := d.QueryRowContext(ctx, "SELECT count(*), count(DISTINCT author_id), min(author_id) FROM posts").Scan(&count, &owners, &owner); err != nil {
		return err
	}
	if count != 2 || owners != 1 || owner == "" || owner == "other" || owner == "Editor" {
		return errors.New("expected exactly two posts with the same owner independent of submitted author ID and byline")
	}
	return nil
}

func publishInChrome(tab context.Context, s *server, password string) error {
	if err := loginInChrome(tab, s, password); err != nil {
		return err
	}
	return submitPost(tab, "From Chrome")
}

func loginInChrome(tab context.Context, s *server, password string) error {
	if err := chromedp.Do(tab, chromedp.Navigate(s.url+"/posts")); err != nil {
		return err
	}
	return loginFromPosts(tab, authorEmail, password)
}

func loginFromPosts(tab context.Context, email, password string) error {
	if _, err := chromedp.RunResponse(tab, chromedp.Click(chromedp.CSS(`a[href="/sessions"]`))); err != nil {
		return err
	}
	if _, err := chromedp.RunResponse(tab,
		chromedp.SendKeys(chromedp.CSS("input[name=email]"), email),
		chromedp.SendKeys(chromedp.CSS("input[name=password]"), password),
		chromedp.Click(chromedp.CSS(`form[action="/sessions"] button`)),
	); err != nil {
		return err
	}
	return nil
}

const publishPost = chromedp.CSS(`form[method=post][action="/posts"] button`)
const chromePostBody = "Published by an author — **Tea** < coffee & cake"

func submitPost(tab context.Context, title string) error {
	return submitForm(tab, "publishing a post", "article h1",
		chromedp.SendKeys(chromedp.CSS("input[name=title]"), title),
		chromedp.SendKeys(chromedp.CSS("textarea[name=body]"), chromePostBody),
		chromedp.Click(publishPost),
	)
}

func publishWithCorrection(tab context.Context) error {
	const minutes = chromedp.CSS("input[name=reading_minutes]")
	if err := chromedp.Do(tab,
		chromedp.SendKeys(chromedp.CSS("input[name=title]"), "From Chrome"),
		chromedp.SendKeys(chromedp.CSS("textarea[name=body]"), "Published by an author"),
		chromedp.SendKeys(minutes, "9223372036854775808"),
		chromedp.Click(publishPost),
	); err != nil {
		return browserFailure(tab, "submitting an oversized reading time")
	}
	kept, err := chromedp.Run(tab, chromedp.Evaluate[bool](`(() => {
		const field = document.activeElement
		return location.pathname === "/posts" &&
			field.matches("input[name=reading_minutes][data-tram-integer]:invalid") &&
			field.validationMessage.includes("9223372036854775807") &&
			field.value === "9223372036854775808" &&
			field.form.elements.title.value === "From Chrome" &&
			field.form.elements.body.value === "Published by an author"
	})()`))
	if err != nil || !kept {
		return browserFailure(tab, "expected Chrome to keep the draft and focus the reading time with its upper limit")
	}
	if err := submitForm(tab, "publishing after correcting the reading time", "article h1",
		chromedp.Clear(minutes), chromedp.SendKeys(minutes, "7"), chromedp.Click(publishPost),
	); err != nil {
		return err
	}
	shown, err := chromedp.Run(tab, chromedp.Evaluate[bool](`/\b7 min read$/.test(document.querySelector("article .publication")?.innerText.trim())`))
	if err != nil || !shown {
		return browserFailure(tab, "expected the corrected reading time on the published post")
	}
	return nil
}

func browserAuthor(tab context.Context, s *server, password string) error {
	if err := loginInChrome(tab, s, password); err != nil {
		return fmt.Errorf("signing in to publish in Chrome: %w", err)
	}
	if err := publishWithCorrection(tab); err != nil {
		return err
	}
	if _, err := chromedp.RunResponse(tab, chromedp.Click(chromedp.CSS(`header a[href="/posts"]`))); err != nil {
		return fmt.Errorf("returning to posts in Chrome: %w", err)
	}
	linked, err := chromedp.Run(tab, chromedp.Evaluate[bool](`document.querySelector('a[href="/my_posts"]')?.innerText === "My posts"`))
	if err != nil {
		return err
	}
	if !linked {
		return errors.New("missing My posts link on the signed-in posts page")
	}
	if _, err := chromedp.RunResponse(tab, chromedp.Click(chromedp.CSS(`a[href="/my_posts"]`))); err != nil {
		return fmt.Errorf("opening My posts in Chrome: %w", err)
	}
	found, err := chromedp.Run(tab, chromedp.Evaluate[bool](`location.pathname === "/my_posts" &&
		document.querySelector("h1")?.innerText === "My posts" &&
		Array.from(document.querySelectorAll("article h2 a")).some(a => a.innerText === "From Chrome")`))
	if err != nil {
		return err
	}
	if !found {
		return errors.New("expected the published title on My posts")
	}
	if _, err := chromedp.RunResponse(tab, chromedp.Click(chromedp.CSS(`form[action="/sign_outs"] button`))); err != nil {
		return fmt.Errorf("signing out in Chrome: %w", err)
	}
	if err := chromedp.Do(tab, chromedp.WaitVisible(chromedp.CSS(`a[href="/sessions"]`))); err != nil {
		return fmt.Errorf("signing out in Chrome: %w", err)
	}
	guest, err := chromedp.Run(tab, chromedp.Evaluate[bool](fmt.Sprintf(`location.pathname === "/posts" &&
		!document.querySelector('a[href="/my_posts"], a[href="/bookmarks"], a[href="/drafts"], form[method=post][action="/posts"], form[action="/sign_outs"]') &&
		!document.body.innerText.includes(%q)`, authorEmail)))
	if err != nil {
		return err
	}
	if !guest {
		return errors.New("expected public posts without My posts or author controls after sign-out")
	}
	page, err := s.page(tab, "/posts")
	if err != nil {
		return err
	}
	if strings.Count(page, "From Chrome") != 1 || strings.Contains(page, `name="title"`) || strings.Contains(page, authorEmail) {
		return errors.New("expected one published title and no author controls or account details for guests")
	}
	return nil
}

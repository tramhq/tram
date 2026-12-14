package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/tramhq/tram/db"
	"golang.org/x/net/html"
)

const (
	bodyRequired = "Body is required."
	shortTitle   = "Use at least three characters for the title."
)

func checkModelSaves(ctx context.Context, dir string, s *server, log string, before map[string]string) (err error) {
	if err := s.awaitHeading(ctx, controllerEdit.html, true); err != nil {
		return err
	}
	create := func(title, body, path string) error {
		location, err := s.post(ctx, "/posts", url.Values{"title": {title}, "body": {body}})
		if err != nil {
			return err
		}
		if location != path {
			return fmt.Errorf("POST /posts redirected to %q, want %q", location, path)
		}
		return s.get(ctx, path, "<p>"+body+"</p>")
	}
	if err := create("Go", "First walk", "/posts/1"); err != nil {
		return err
	}
	d, err := db.Open(ctx, filepath.Join(dir, "test.sqlite3"))
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, d.Close()) }()
	var created time.Time
	if err := d.QueryRowContext(ctx, "SELECT created_at FROM posts WHERE id=1").Scan(&created); err != nil {
		return err
	}
	const oldDate = "2 Jan 2006, 15:04 UTC"
	const newDate = "Published at 2006-01-02 15:04:05 UTC"
	created = created.UTC()
	readDate := func(ctx context.Context, path string) (string, error) {
		page, err := s.page(ctx, path)
		if err != nil {
			return "", err
		}
		return postSignal(page, "time")
	}
	checkDate := func(layout string) error {
		want := created.Format(layout)
		for _, path := range []string{"/posts", "/posts/1"} {
			got, err := readDate(ctx, path)
			if err != nil {
				return fmt.Errorf("GET %s: %w", path, err)
			}
			if got != want {
				return fmt.Errorf("GET %s: got %q, want %q", path, got, want)
			}
		}
		return nil
	}
	if err := checkDate(oldDate); err != nil {
		return err
	}

	target := edit{file: "app/models/post.go"}
	source := before[target.file]
	var totals []time.Duration
	defer func() { err = errors.Join(target.checkBudget(totals), err) }()
	measure := func(method, from, to string, await func() error) error {
		if strings.Count(source, from) != 1 {
			return fmt.Errorf("expected one %q in %s", from, target.file)
		}
		source = strings.Replace(source, from, to, 1)
		file, changed := filepath.Join(dir, target.file), []byte(source)
		fmt.Println("tram dev save to HTTP:", target.file, method)
		save := time.Now()
		if err := os.WriteFile(file, changed, 0644); err != nil {
			return err
		}
		written := time.Now()
		if err := await(); err != nil {
			return fmt.Errorf("%s: %w", method, err)
		}
		end := time.Now()
		totals = append(totals, end.Sub(save))
		fmt.Printf("  %d: %v\n", len(totals), end.Sub(save))
		if detail := slowLiveSave(log, save, written, end); detail != "" {
			fmt.Println(detail)
		}
		return nil
	}

	if err := measure("Post.Published", oldDate, newDate, func() error {
		return awaitModelChange(ctx, created.Format(oldDate), created.Format(newDate), func(ctx context.Context) (string, error) {
			return readDate(ctx, "/posts")
		})
	}); err != nil {
		return err
	}
	if err := checkDate(newDate); err != nil {
		return err
	}
	if err := s.checkPostAlert(ctx, "", bodyRequired); err != nil {
		return err
	}
	const bodyCheck = `if strings.TrimSpace(p.Body) == "" {`
	const titleCheck = `if len([]rune(strings.TrimSpace(p.Title))) < 3 {
		return db.Invalid("` + shortTitle + `")
	}
	`
	if err := measure("PostParams.Validate", bodyCheck, titleCheck+bodyCheck, func() error {
		return s.checkPostAlert(ctx, "", shortTitle)
	}); err != nil {
		return err
	}
	if err := s.checkPostAlert(ctx, "First walk", shortTitle); err != nil {
		return err
	}
	if err := checkDate(newDate); err != nil {
		return err
	}
	if err := create("Run", "Second walk", "/posts/2"); err != nil {
		return err
	}
	var intact bool
	if err := d.QueryRowContext(ctx, `SELECT count(*) = 2
		AND count(*) FILTER (WHERE id=1 AND title='Go' AND body='First walk') = 1
		AND count(*) FILTER (WHERE id=2 AND title='Run' AND body='Second walk') = 1 FROM posts`).Scan(&intact); err != nil {
		return err
	}
	if !intact {
		return errors.New("wanted only the original and newly accepted posts")
	}
	after, err := growthFiles(dir)
	if err != nil {
		return err
	}
	if after[target.file] != source {
		return fmt.Errorf("lost edits in %s", target.file)
	}
	return growthChanges(before, after, target.file)
}

// Only retry an empty body. Both versions must reject it. A valid body
// can create a row on the old server, so submit it exactly once.
func (s *server) checkPostAlert(ctx context.Context, body, want string) error {
	previous := ""
	if body == "" {
		previous = bodyRequired
	}
	return awaitModelChange(ctx, previous, want, func(ctx context.Context) (string, error) {
		return s.postAlert(ctx, body)
	})
}

func awaitModelChange(ctx context.Context, previous, want string, read func(context.Context) (string, error)) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	for {
		got, err := read(ctx)
		if err != nil {
			return err
		}
		if got == want {
			return nil
		}
		if previous == "" || got != previous {
			return fmt.Errorf("got %q, want %q", got, want)
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("waiting for %q: %w", want, ctx.Err())
		case <-time.After(5 * time.Millisecond):
		}
	}
}

func (s *server) postAlert(ctx context.Context, body string) (string, error) {
	form := url.Values{"title": {"Go"}, "body": {body}}
	req, err := http.NewRequestWithContext(ctx, "POST", s.url+"/posts", strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := s.client.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	mediaType, _, _ := strings.Cut(res.Header.Get("Content-Type"), ";")
	if res.StatusCode != http.StatusUnprocessableEntity || mediaType != "text/html" {
		return "", fmt.Errorf("POST /posts: expected 422 HTML, got %s %s", res.Status, res.Header.Get("Content-Type"))
	}
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return "", err
	}
	return postSignal(string(data), "alert")
}

// Before the second creation, each scaffold page has exactly one article.
// Check the markup of the article or creation form, including its ancestors.
func postSignal(page, kind string) (string, error) {
	doc, err := html.Parse(strings.NewReader(page))
	if err != nil {
		return "", err
	}
	has := func(n *html.Node, key, value string) bool {
		return slices.Contains(n.Attr, html.Attribute{Key: key, Val: value})
	}
	var text string
	for n := range doc.Descendants() {
		if n.Type != html.ElementNode {
			continue
		}
		parent := n.Parent
		if kind == "alert" {
			if !has(n, "role", "alert") {
				continue
			}
			if n.Data != "div" || parent.Data != "form" || !has(parent, "action", "/posts") || !has(parent, "method", "post") {
				return "", errors.New("expected an alert in the POST /posts form")
			}
		} else if n.Data != "time" {
			continue
		} else if parent.Data != "article" {
			return "", errors.New("expected time in the post article")
		}
		for a := n; a != nil; a = a.Parent {
			if a.Data == "template" || slices.ContainsFunc(a.Attr, func(attr html.Attribute) bool { return attr.Key == "hidden" }) {
				return "", fmt.Errorf("hidden post %s", kind)
			}
		}
		if text != "" || n.FirstChild == nil || n.FirstChild != n.LastChild || n.FirstChild.Type != html.TextNode {
			return "", fmt.Errorf("expected one plain text post %s", kind)
		}
		text = n.FirstChild.Data
	}
	if text == "" {
		return "", fmt.Errorf("missing post %s", kind)
	}
	return text, nil
}

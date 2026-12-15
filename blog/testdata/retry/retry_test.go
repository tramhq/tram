// Package retry exercises two deployed copies of the blog without a mail server.
// From the blog directory, run go test -count=1 ./testdata/retry.
// To rehearse a rolling change, append -args -second-blog /absolute/path/to/blog.
package retry

import (
	"crypto/rand"
	"flag"
	"html"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"example.com/blog/app/mailers"
	"example.com/blog/app/models"
	"example.com/blog/routes"
	"github.com/tramhq/tram/apptest"
	"github.com/tramhq/tram/db"
)

var secondBlog = flag.String("second-blog", "", "absolute path to a trusted second blog binary")

func TestReplyAcrossCopies(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "blog")
	if exec.CommandContext(t.Context(), "go", "build", "-o", bin, "../..").Run() != nil {
		t.Fatal("build the blog from its root to check for errors")
	}
	if *secondBlog == "" {
		replyAcrossCopies(t, bin, bin, false)
		return
	}
	if !filepath.IsAbs(*secondBlog) {
		t.Fatal("expected an absolute path to a trusted binary")
	}
	t.Run("second posts first", func(t *testing.T) { replyAcrossCopies(t, bin, *secondBlog, false) })
	t.Run("second retries", func(t *testing.T) { replyAcrossCopies(t, bin, *secondBlog, true) })
}

func replyAcrossCopies(t *testing.T, bin, other string, secondRetries bool) {
	database := apptest.SharedDatabaseURL(t)
	if command(t, database, bin, "migrate").Run() != nil {
		t.Fatal("migration failed")
	}
	a, b := start(t, database, bin), start(t, database, other)
	if a == b {
		t.Fatal("expected two different listeners")
	}
	observer, err := db.OpenReader(t.Context(), database)
	if err != nil {
		t.Fatal("open test database")
	}
	defer observer.Close()

	const owner = "writer@example.test"
	const visitor = "reader@example.test"
	author := signIn(t, database, bin, b, owner)
	reader := signIn(t, database, bin, a, visitor)
	identities := func() {
		t.Helper()
		for _, base := range []string{a, b} {
			for client, email := range map[*http.Client]string{author: owner, reader: visitor} {
				page := visit(t, client, base+routes.SessionsPath(), nil, 200)
				if !strings.Contains(page, "Signed in as "+email+".") {
					t.Fatal("wrong signed-in identity")
				}
			}
		}
	}
	identities()

	const title = "Morning notes"
	const draft = " River & <fog> + sun "
	posts := routes.PostsPath()
	page := visit(t, author, a+posts, nil, 200)
	story := visit(t, author, a+posts, url.Values{
		"_csrf": {hidden(t, page, posts, "_csrf")}, "title": {title}, "body": {"A new day"},
	}, 303)
	id, err := strconv.ParseInt(strings.TrimPrefix(story, posts+"/"), 10, 64)
	if err != nil || id < 1 || story != routes.PostPath(id) {
		t.Fatal("wrong publication redirect")
	}
	comments, settings := routes.PostCommentsPath(id), routes.PostReplySettingsPath(id)
	page = visit(t, reader, a+story, nil, 200)
	form := url.Values{"body": {draft}, "reply_id": {hidden(t, page, comments, "reply_id")}}

	change := func(base, want string) {
		t.Helper()
		page := visit(t, author, base+settings, nil, 200)
		closed := hidden(t, page, settings, "closed")
		if closed != want {
			t.Fatal("wrong reply setting")
		}
		values := url.Values{"closed": {closed}, "_csrf": {hidden(t, page, settings, "_csrf")}}
		if visit(t, author, base+settings, values, 303) != story {
			t.Fatal("wrong settings redirect")
		}
	}
	conflict := func(base, notice string) {
		t.Helper()
		page := visit(t, reader, base+comments, form, 409)
		box := regexp.MustCompile(`<textarea readonly[^>]*>\n([^<]*)</textarea>`).FindStringSubmatch(page)
		if !strings.Contains(page, notice) || len(box) != 2 || html.UnescapeString(box[1]) != form.Get("body") {
			t.Fatal("missing conflict notice or submitted draft")
		}
	}

	// Count every reply, including any saved against the wrong post.
	type saved struct {
		replyID int64
		notice  apptest.PendingEmail
	}
	check := func(stage string, want int) saved {
		t.Helper()
		var n, matching int
		var got saved
		err := observer.QueryRowContext(t.Context(), `SELECT count(*), coalesce(min(id), 0),
			count(CASE WHEN post_id = $1 AND body = $2 THEN 1 END) FROM comments`, id, draft).Scan(&n, &got.replyID, &matching)
		if err != nil {
			t.Fatalf("%s: cannot read replies", stage)
		}
		messages := apptest.PendingEmails(t, observer)
		if n != want || matching != want || len(messages) != want {
			t.Fatalf("%s: got %d replies (%d matching) and %d messages, want %d each", stage, n, matching, len(messages), want)
		}
		if want == 1 {
			got.notice = messages[0]
			if got.notice.Message != mailers.CommentNotification(models.Post{Title: title}, models.Comment{Body: draft}) {
				t.Fatalf("%s: wrong notification", stage)
			}
		}
		return got
	}

	change(a, "true")
	conflict(b, "Replies are closed.")
	check("closed", 0)
	change(b, "false")

	first, retry := b, a
	if secondRetries {
		first, retry = a, b
	}
	// Observe the redirect without letting the reader follow it or keep
	// response cookies. The second request repeats the original form.
	lost := *reader
	lost.Jar, _ = cookiejar.New(nil)
	origin, _ := url.Parse(first + comments)
	lost.Jar.SetCookies(origin, reader.Jar.Cookies(origin))
	if visit(t, &lost, first+comments, form, 303) != story {
		t.Fatal("wrong first redirect")
	}
	original := check("first response", 1)
	if visit(t, reader, retry+comments, form, 303) != story {
		t.Fatal("wrong retry redirect")
	}
	if check("retry", 1) != original {
		t.Fatal("retry replaced a saved row")
	}

	form.Set("body", draft+" edited")
	conflict(retry, "This form already posted a reply.")
	if check("changed words", 1) != original {
		t.Fatal("conflict replaced a saved row")
	}
	identities()
	for _, base := range []string{a, b} {
		page := visit(t, reader, base+story, nil, 200)
		if strings.Count(html.UnescapeString(page), "</time>"+draft+"</p>") != 1 {
			t.Fatal("expected one visible reply")
		}
	}
}

func signIn(t *testing.T, database, bin, base, email string) *http.Client {
	t.Helper()
	password := rand.Text()
	cmd := command(t, database, bin, "author:add")
	cmd.Stdin = strings.NewReader(email + "\n" + password + "\n")
	if cmd.Run() != nil {
		t.Fatal("account setup failed")
	}
	jar, _ := cookiejar.New(nil)
	client := &http.Client{
		Jar: jar, Transport: &http.Transport{}, Timeout: 5 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	t.Cleanup(client.CloseIdleConnections)
	path := routes.SessionsPath()
	page := visit(t, client, base+path, nil, 200)
	form := url.Values{"email": {email}, "password": {password}, "_csrf": {hidden(t, page, path, "_csrf")}}
	if visit(t, client, base+path, form, 303) != "/" {
		t.Fatal("wrong sign-in redirect")
	}
	return client
}

func hidden(t *testing.T, page, path, name string) string {
	t.Helper()
	forms := regexp.MustCompile(`(?s)<form [^>]*method="post"[^>]*action="`+regexp.QuoteMeta(path)+`"[^>]*>.*?</form>`).FindAllString(page, -1)
	if len(forms) != 1 {
		t.Fatal("expected one matching POST form")
	}
	page = forms[0]
	matches := regexp.MustCompile(`<input type="hidden" name="`+name+`" value="([^"]+)">`).FindAllStringSubmatch(page, -1)
	if len(matches) != 1 {
		t.Fatalf("expected one hidden %s", name)
	}
	return html.UnescapeString(matches[0][1])
}

// visit returns the page or the destination of a 303 without following it.
func visit(t *testing.T, c *http.Client, address string, form url.Values, status int) string {
	t.Helper()
	var res *http.Response
	var err error
	if form == nil {
		res, err = c.Get(address)
	} else {
		res, err = c.PostForm(address, form)
	}
	if err != nil {
		t.Fatal("request failed")
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal("read response")
	}
	if res.StatusCode != status {
		t.Fatalf("got %d, expected %d", res.StatusCode, status)
	}
	if status == 303 {
		return res.Header.Get("Location")
	}
	if res.Header.Get("Location") != "" {
		t.Fatal("unexpected redirect location")
	}
	return string(body)
}

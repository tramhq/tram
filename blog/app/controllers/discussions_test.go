package controllers_test

import (
	"strconv"
	"strings"
	"testing"

	"example.com/blog/app/models"
	"example.com/blog/apptest"
	"example.com/blog/routes"
)

func TestMyDiscussions(t *testing.T) {
	t.Parallel()
	s := apptest.NewWithSQLCounts(t)
	owner := s.LoginAccount("first")
	s.As(owner)
	create := func(title string) models.Post {
		t.Helper()
		p, err := models.Posts().Create(s, models.PostParams{Title: title, Body: "Story", AuthorID: owner.ID})
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	post := create("First")
	path := routes.MyPostsPath()
	empty := s.Get(path)
	empty.AssertContains("0 replies")
	reply := func(body string) {
		t.Helper()
		if _, err := post.Comments().Create(s, models.CommentParams{Body: body}); err != nil {
			t.Fatal(err)
		}
	}
	reply(strings.Repeat("\u3000\t", 50) + "Beyond the prefix")
	s.Get(path).AssertContains("1 reply · Open the story to read the last reply.")
	long := strings.Repeat("魚", 72)
	reply(" <now>\n\t" + long + "cut here")
	// A backdated import is still last in the discussion.
	if _, err := s.DB().ExecContext(s, `UPDATE comments SET created_at='2001-01-01 00:00:00'
		WHERE id = (SELECT MAX(id) FROM comments WHERE post_id = $1)`, post.ID); err != nil {
		t.Fatal(err)
	}
	boundary := create("Second")
	for range 19 {
		create("Another")
	}
	page := s.Get(path)
	page.AssertNotContains("Last reply “")
	if strings.Count(page.Body(), "0 replies") != 20 || page.SQLCalls() != 2 || empty.SQLCalls() != 2 {
		t.Fatal("expected 20 quiet stories and two calls for either page size")
	}
	older := path + "?before=" + strconv.FormatInt(boundary.ID, 10)
	page.AssertContains(`href="` + older + `"`)
	excerpt := "2 replies · Last reply “&lt;now&gt; " + long + "…”"
	last := s.Get(older)
	last.AssertContains(excerpt)
	last.AssertNotContains("cut here")
	last.AssertNotContains("Beyond the prefix")
	s.Get(path + "?q=First").AssertContains(excerpt)
	if err := post.SetSaved(s, owner.ID, true); err != nil {
		t.Fatal(err)
	}
	s.Get(routes.PostsPath() + "?q=First").AssertNotContains("Last reply “")
	s.Get(routes.BookmarksPath()).AssertNotContains("Last reply “")
}

func TestReplyCountBoundary(t *testing.T) {
	t.Parallel()
	s := apptest.NewWithSQLCounts(t)
	author := s.LoginAccount("first")
	s.As(author)
	create := func(title string) models.Post {
		t.Helper()
		p, err := models.Posts().Create(s, models.PostParams{Title: title, Body: "text", AuthorID: author.ID, RepliesClosed: true})
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	other := create("Popular")
	if _, err := other.Comments().Create(s, models.CommentParams{Body: "Other text"}); err != nil {
		t.Fatal(err)
	}
	story := create("Popular")
	_, err := s.DB().ExecContext(s, `WITH RECURSIVE ids(n) AS (
		SELECT 1 UNION ALL SELECT n+1 FROM ids WHERE n<999
	) INSERT INTO comments(post_id, body) SELECT $1, 'Reply ' || n FROM ids ORDER BY n`, story.ID)
	if err != nil {
		t.Fatal(err)
	}
	link := func(id int64) string {
		return `href="` + routes.PostReplySettingsPath(id) + `" aria-label="View total replies for Popular, story ` +
			strconv.FormatInt(id, 10) + `">View total replies</a>`
	}
	check := func(n int, label string) {
		t.Helper()
		page := s.Get(routes.MyPostsPath())
		articles := strings.Split(page.Body(), "<article>")
		want := "<p>" + label + " · Last reply “Reply " + strconv.Itoa(n) + "”</p>"
		if len(articles) != 3 || !strings.Contains(articles[1], want) ||
			!strings.Contains(articles[2], "<p>1 reply · Last reply “Other text”</p>") {
			t.Fatalf("wrong story or summary at %d", n)
		}
		if strings.Contains(articles[1], link(story.ID)) != (n > 1000) || strings.Contains(articles[2], "View total replies") {
			t.Fatalf("wrong total link at %d", n)
		}
		if page.SQLCalls() != 2 {
			t.Fatalf("page used %d calls", page.SQLCalls())
		}
		s.Get(routes.PostReplySettingsPath(story.ID)).AssertContains("<p>Total replies: " + strconv.Itoa(n) + "</p>")
	}
	check(999, "999 replies")
	for n := 1000; n <= 1003; n++ {
		if _, err := story.Comments().Create(s, models.CommentParams{Body: "Reply " + strconv.Itoa(n)}); err != nil {
			t.Fatal(err)
		}
		label := "Over 1,000 replies"
		if n == 1000 {
			label = "1,000 replies"
		}
		check(n, label)
	}
	if _, err := s.DB().ExecContext(s, `DELETE FROM comments WHERE id IN (
		SELECT id FROM comments WHERE post_id=$1 ORDER BY id DESC LIMIT 3)`, story.ID); err != nil {
		t.Fatal(err)
	}
	check(1000, "1,000 replies")
	// Identical titles still need distinct link names.
	if _, err := s.DB().ExecContext(s, `INSERT INTO comments (post_id, body)
		SELECT $1, body FROM comments WHERE post_id = $2`, other.ID, story.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := story.Comments().Create(s, models.CommentParams{Body: "Extra"}); err != nil {
		t.Fatal(err)
	}
	page := s.Get(routes.MyPostsPath())
	page.AssertContains(link(story.ID))
	page.AssertContains(link(other.ID))
}

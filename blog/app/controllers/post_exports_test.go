package controllers_test

import (
	"net/http"
	"strconv"
	"testing"
	"time"

	"example.com/blog/app/models"
	"example.com/blog/apptest"
	"example.com/blog/routes"
)

func TestPostExport(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	owner := s.LoginAccount("first")
	const body = "# Café\r\n\r\n**Tea** < coffee & \"cake\"  \n"
	post, err := models.Posts().Create(s, models.PostParams{
		AuthorID: owner.ID, Title: "Tastes", Byline: owner.Email, Body: body,
	})
	if err != nil {
		t.Fatal(err)
	}
	// Midnight on February 1 in UTC is still January on the Pacific coast.
	date := time.Date(2024, time.January, 31, 16, 0, 0, 0, time.FixedZone("PST", -8*60*60))
	if _, err := s.DB().ExecContext(s, `UPDATE posts SET created_at = $1 WHERE id = $2`, date, post.ID); err != nil {
		t.Fatal(err)
	}
	id := strconv.FormatInt(post.ID, 10)
	page := routes.PostPath(post.ID)
	path := "/2024/02/posts/" + id + ".md"
	link := `href="` + path + `" download="post-` + id + `.md"`
	html := s.Get(page)
	html.AssertContains(link)
	html.AssertContains("**Tea** &lt; coffee &amp;")
	source := s.Get(path).AssertStatus(http.StatusOK)
	source.AssertHeader("Content-Type", "text/markdown; charset=utf-8")
	source.AssertHeader("X-Content-Type-Options", "nosniff")
	source.AssertBody(body)

	s.As(owner).Post(routes.PostCommentsPath(post.ID), apptest.Form{"body": "A reply"}).AssertRedirect(page)
	s.Post(routes.PostAttachmentsPath(post.ID), apptest.Form{"attachment": apptest.File("testdata/notes.txt")}).AssertRedirect(page)
	s.Post(routes.PostCorrectionsPath(post.ID), apptest.Form{"title": "Menu", "revision": "0"}).AssertRedirect(page)
	s.Get(path).AssertBody(body)
	s.Post(routes.SignOutsPath(), nil).AssertRedirect("/")
	s.Get(path).AssertBody(body)
	s.Get(page).AssertContains(link)
	s.Get("/archive/2024/02").AssertContains(`href="` + page + `">Menu</a>`)

	for _, bad := range []string{
		"/2024/01/posts/" + id + ".md",
		"/2023/02/posts/" + id + ".md",
		"/2024/2/posts/" + id + ".md",
		"/2024/02/posts/",
		"/2024/02/posts/.md",
		"/2024/02/posts/" + id,
		path + ".md",
		"/2024/02/posts/" + id + ".html",
		"/2024/02/posts/+" + id + ".md",
		"/2024/02/posts/0" + id + ".md",
		"/2024/02/posts/0.md",
		"/2024/02/posts/-1.md",
		"/2024/02/posts/x.md",
		"/2024/02/posts/9223372036854775808.md",
		"/2024/02/posts/" + strconv.FormatInt(post.ID+1, 10) + ".md",
	} {
		t.Logf("expecting 404 at %s", bad)
		s.Get(bad).AssertStatus(http.StatusNotFound).AssertNotContains("Café")
	}
}

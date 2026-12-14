package controllers_test

import (
	"fmt"
	"net/http"
	"testing"

	"example.com/blog/app/models"
	"example.com/blog/apptest"
	"example.com/blog/routes"
)

func TestEarlierComments(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	post, other := s.Fixtures().Post("first"), s.Fixtures().Post("other")
	path := routes.PostCommentsPath(post.ID)
	main := routes.PostPath(post.ID)
	create := func(p models.Post, body string) int64 {
		t.Helper()
		comment, err := p.Comments().Create(s, models.CommentParams{Body: body})
		if err != nil {
			t.Fatal(err)
		}
		return comment.ID
	}
	var links [52]string
	for i := 1; i <= 51; i++ {
		create(other, "Unrelated")
		id := create(post, fmt.Sprintf("Reply [%d]", i))
		links[i] = fmt.Sprintf("%s?before=%d", path, id)
	}
	for _, url := range []string{main, path} {
		page := s.Get(url)
		page.AssertContains("Showing the latest 25 comments.")
		page.AssertNotContains("Reply [26]")
		page.AssertContains("Reply [27]")
		page.AssertContains("Reply [51]")
		page.AssertNotContains("Unrelated")
		page.AssertContains(`href="` + links[27] + `"`)
	}
	checkEarlier := func() {
		t.Helper()
		page := s.Get(links[27])
		page.AssertNotContains("Showing the latest")
		page.AssertNotContains("<tram-stream")
		page.AssertHeader("Cache-Control", "no-store")
		page.AssertNotContains("<form")
		page.AssertNotContains("Fresh reply")
		page.AssertContains(`href="` + path + `">Latest comments</a>`)
		page.AssertNotContains("Unrelated")
		page.AssertNotContains("Reply [1]")
		page.AssertContains("Reply [2]")
		page.AssertContains("Reply [26]")
		page.AssertNotContains("Reply [27]")
		page.AssertContains(`href="` + links[2] + `"`)
		last := s.Get(links[2])
		last.AssertContains("Reply [1]")
		last.AssertNotContains("Reply [2]")
		last.AssertNotContains("?before=")
	}
	checkEarlier()
	s.Get(links[1]).AssertContains("No earlier comments.")
	replies, err := post.PublicReplies(s)
	if err != nil {
		t.Fatal(err)
	}
	if len(replies.Items) != 25 {
		t.Fatalf("got %d replies", len(replies.Items))
	}
	for i, reply := range replies.Items {
		if reply.Body != fmt.Sprintf("Reply [%d]", i+27) {
			t.Fatalf("unexpected reply at %d: %q", i, reply.Body)
		}
	}
	s.NewBrowser().Post(path, apptest.Form{"body": "Fresh reply"}).AssertRedirect(main)
	checkEarlier()
	page := s.Get(main)
	page.AssertContains("Fresh reply")
	page.AssertNotContains("Reply [27]")
	page.AssertContains(`href="` + links[28] + `"`)
}

func TestInvalidCommentPage(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	path := routes.PostCommentsPath(s.Fixtures().Post("first").ID)
	for _, value := range []string{"", "0", "-1", "%2B1", "1&before=2", "9223372036854775808", "%zz"} {
		s.Get(path + "?before=" + value).AssertStatus(http.StatusBadRequest)
	}
}

func TestDiscussionStartsPaging(t *testing.T) {
	t.Parallel()
	reader := apptest.New(t)
	writer := reader.NewBrowser()
	post := reader.Fixtures().Post("first")
	main, path := routes.PostPath(post.ID), routes.PostCommentsPath(post.ID)
	var links [4]string
	for i := 1; i <= 24; i++ {
		c, err := post.Comments().Create(reader, models.CommentParams{Body: fmt.Sprintf("Reply [%d]", i)})
		if err != nil {
			t.Fatal(err)
		}
		if i <= 3 {
			links[i] = fmt.Sprintf("%s?before=%d", path, c.ID)
		}
	}
	page := reader.Get(main)
	page.AssertNotContains("Showing the latest")
	page.AssertNotContains("?before=")
	submit := func(i int) {
		t.Helper()
		writer.Post(path, apptest.Form{"body": fmt.Sprintf("Reply [%d]", i)}).AssertRedirect(main)
	}
	submit(25)
	page = reader.Get(main)
	page.AssertNotContains("Showing the latest")
	page.AssertContains("Reply [1]")
	page.AssertContains("Reply [25]")
	page.AssertNotContains("?before=")
	submit(26)
	page = reader.Get(main)
	page.AssertContains("Showing the latest 25 comments.")
	page.AssertNotContains("Reply [1]")
	page.AssertContains("Reply [2]")
	page.AssertContains("Reply [26]")
	page.AssertContains(`id="earlier-comments" href="` + links[2] + `" target="_blank"`)
	reader.Get(links[2]).AssertContains("Reply [1]")
	submit(27)
	page = reader.Get(main)
	page.AssertNotContains("Reply [2]")
	page.AssertContains("Reply [3]")
	page.AssertContains("Reply [27]")
	page.AssertContains(`href="` + links[3] + `"`)
	reader.Get(links[3]).AssertContains("Reply [2]")
	invalid := writer.Post(path, apptest.Form{"body": " "}).AssertStatus(http.StatusUnprocessableEntity)
	invalid.AssertContains("Reply [27]")
	invalid.AssertNotContains("Reply [2]")
	invalid.AssertContains(`href="` + links[3] + `"`)

	// Maintenance clears the discussion while the reader keeps the link from reply 26.
	if _, err := reader.DB().ExecContext(reader, "DELETE FROM comments WHERE post_id = $1", post.ID); err != nil {
		t.Fatal(err)
	}
	submit(28)
	earlier := reader.Get(links[2])
	earlier.AssertNotContains("Reply [28]")
	earlier.AssertContains("No earlier comments.")
	reader.Get(main).AssertContains("Reply [28]")
}

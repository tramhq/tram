package controllers_test

import (
	"crypto/sha256"
	"fmt"
	"maps"
	"net/http"
	"regexp"
	"slices"
	"testing"

	"example.com/blog/app/mailers"
	"example.com/blog/app/models"
	"example.com/blog/apptest"
	"example.com/blog/config"
	"example.com/blog/routes"
)

func replyID(t *testing.T, page string) string {
	t.Helper()
	ids := regexp.MustCompile(`<input type="hidden" name="reply_id" value="([^"]+)">`).FindAllStringSubmatch(page, -1)
	if len(ids) != 1 {
		t.Fatal("expected one reply ID in the form")
	}
	return ids[0][1]
}

func TestRetryComment(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	post := s.Fixtures().Post("first")
	page, path := routes.PostPath(post.ID), routes.PostCommentsPath(post.ID)
	story := s.Get(page)
	discussion := s.Get(path)
	other := s.NewBrowser().Get(page)
	story.AssertHeader("Cache-Control", "no-store")
	discussion.AssertHeader("Cache-Control", "no-store")
	other.AssertHeader("Cache-Control", "no-store")
	id := replyID(t, story.Body())
	next := replyID(t, discussion.Body())
	guest := replyID(t, other.Body())
	if guest == id || guest == next {
		t.Fatal("a second guest received a reused reply form")
	}

	// Change one accepted value at a time. The action reads reply_id separately.
	const body = " Nice walk!\n"
	values := map[string][2]string{
		"body": {body, "Another trail"},
	}
	var fields []string
	for _, resource := range config.Routes {
		if resource.Name == "comments" && resource.Under == "posts" {
			fields = slices.Clone(resource.Permit)
		}
	}
	slices.Sort(fields)
	if tested := slices.Sorted(maps.Keys(values)); !slices.Equal(fields, tested) {
		t.Fatalf("review reply retries for changes to comments.Permit: permitted %q, tested %q", fields, tested)
	}

	form := apptest.Form{"reply_id": id}
	for field, pair := range values {
		if pair[0] == "" || pair[1] == "" || pair[0] == pair[1] {
			t.Fatalf("give %s two distinct nonempty values for reply retries", field)
		}
		form[field] = pair[0]
	}
	for range 2 {
		s.Post(path, form).AssertRedirect(page)
	}
	var changed []apptest.Form
	for _, field := range fields {
		t.Logf("retry changing only %s", field)
		edit := maps.Clone(form)
		edit[field] = values[field][1]
		s.Post(path, edit).AssertStatus(http.StatusConflict).AssertContains("This form already posted a reply.")
		changed = append(changed, edit)
	}
	replies, err := post.Comments().All(s)
	if err != nil || len(replies) != 1 || replies[0].Body != body {
		t.Fatalf("expected one reply after retry, got %v, %v", replies, err)
	}
	s.AssertEmailEnqueued(mailers.CommentNotification(post, replies[0]))

	receipt := apptest.Last(s, models.ReplyReceipts())
	if receipt.RequestKey != id || receipt.StoryNumber != post.ID || receipt.BodyHash != fmt.Sprintf("%x", sha256.Sum256([]byte(body))) {
		t.Fatal("receipt did not match the form, story and exact reply")
	}

	originalID := replies[0].ID
	// A second form can post the same words intentionally.
	form["reply_id"] = next
	s.Post(path, form).AssertRedirect(page)
	replies, err = post.Comments().All(s)
	if err != nil || len(replies) != 2 || replies[1].Body != body || len(s.Emails()) != 2 {
		t.Fatalf("expected two replies and notifications, got %v, %v", replies, err)
	}

	// The edits themselves must be acceptable on fresh forms.
	for _, edit := range changed {
		edit["reply_id"] = replyID(t, s.Get(path).Body())
		for range 2 {
			s.Post(path, edit).AssertRedirect(page)
		}
	}
	replies, err = post.Comments().All(s)
	if err != nil || len(replies) != 2+len(changed) || replies[0].ID != originalID || len(s.Emails()) != len(replies) {
		t.Fatal("expected the original reply and one reply and notification per fresh form")
	}
}

func TestRetryCommentConflict(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	post, other := s.Fixtures().Post("first"), s.Fixtures().Post("other")
	page, path := routes.PostPath(post.ID), routes.PostCommentsPath(post.ID)
	id := replyID(t, s.Get(path).Body())
	form := apptest.Form{"body": "Nice walk!", "reply_id": id}
	s.Post(path, form).AssertRedirect(page)
	comment := apptest.Last(s, post.Comments())

	s.Post(routes.PostCommentsPath(other.ID), form).AssertStatus(http.StatusConflict).
		AssertNotContains("Add comment")
	edited := apptest.Form{"body": "\nNice walk! </textarea>", "reply_id": id}
	conflict := s.Post(path, edited).AssertStatus(http.StatusConflict)
	conflict.AssertHeader("Cache-Control", "no-store")
	conflict.AssertContains(`role="alert"`)
	conflict.AssertContains(`<textarea readonly autocomplete="off" rows="3">` + "\n\nNice walk! &lt;/textarea&gt;</textarea>")
	conflict.AssertContains(`<textarea data-tram-draft name="body" readonly autocomplete="off" rows="3" placeholder=" "></textarea>`)
	conflict.AssertContains(`href="` + path + `" target="_blank"`)
	conflict.AssertNotContains("Add comment")
	conflict.AssertNotContains(id)

	// Removing a comment and closing the story must not erase its receipt.
	if _, err := s.DB().ExecContext(s, "DELETE FROM comments WHERE id = $1", comment.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DB().ExecContext(s, "UPDATE posts SET replies_closed = TRUE WHERE id = $1", post.ID); err != nil {
		t.Fatal(err)
	}
	s.Post(path, form).AssertRedirect(page)
	closed := s.Post(path, edited).AssertStatus(http.StatusConflict)
	closed.AssertContains("Replies are closed.")
	closed.AssertContains("This form already posted a reply.")
	closed.AssertContains("\n\nNice walk! &lt;/textarea&gt;</textarea>")
	closed.AssertNotContains("Start a new reply")
	closed.AssertNotContains("Add comment")
	for _, p := range []models.Post{post, other} {
		if replies, err := p.Comments().All(s); err != nil || len(replies) != 0 {
			t.Fatalf("unexpected replies after retry: %v, %v", replies, err)
		}
	}
	s.AssertEmailEnqueued(mailers.CommentNotification(post, comment))
}

func TestRetryRejectedComment(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	post := s.Fixtures().Post("first")
	page, path := routes.PostPath(post.ID), routes.PostCommentsPath(post.ID)
	id := replyID(t, s.Get(path).Body())
	for _, bad := range []any{"", id[:25], id + "A", id[:25] + "0", []string{id, id}} {
		s.Post(path, apptest.Form{"body": "Hello", "reply_id": bad}).AssertStatus(http.StatusBadRequest)
	}
	s.Post(path, apptest.Form{"body": " ", "reply_id": id}).AssertStatus(http.StatusUnprocessableEntity)
	s.AssertNoEmailEnqueued()
	s.Post(path, apptest.Form{"body": "Hello", "reply_id": id}).AssertRedirect(page)
	s.AssertEmailEnqueued(mailers.CommentNotification(post, apptest.Last(s, post.Comments())))
}

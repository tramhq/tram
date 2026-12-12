package mailers_test

import (
	"testing"

	"example.com/blog/app/mailers"
	"example.com/blog/app/models"
	"example.com/blog/apptest"
	"example.com/blog/routes"
	"github.com/tramhq/tram/mail"
)

func TestCommentNotification(t *testing.T) {
	post := models.Post{Title: "On the road\r\nBcc: reader@example.test"}
	comment := models.Comment{Body: "Hi <editor>!\nSafe travels."}
	want := mail.Message{
		From:    "journal@example.test",
		To:      "editor@example.test",
		Subject: "New comment on Tram Journal",
		Text:    post.Title + "\n\n" + comment.Body,
	}
	if got := mailers.CommentNotification(post, comment); got != want {
		t.Fatalf("want %+v, got %+v", want, got)
	}
}

func TestReplyToLegacyPost(t *testing.T) {
	// Earlier SQLite writes could store titles that no longer pass validation.
	t.Setenv("TRAM_TEST_POSTGRES_URL", "")
	s := apptest.New(t)
	post := s.Fixtures().Post("first")
	const title = "Montréal\x00to\xff東京"
	if _, err := s.DB().ExecContext(s, "UPDATE posts SET title = $1 WHERE id = $2", title, post.ID); err != nil {
		t.Fatal(err)
	}

	const reply = "Bon voyage!\n🚋"
	s.Post(routes.PostCommentsPath(post.ID), apptest.Form{"body": reply}).AssertRedirect(routes.PostPath(post.ID))
	comment := apptest.Last(s, post.Comments())
	if comment.Body != reply {
		t.Fatalf("got reply %q", comment.Body)
	}
	want := mailers.CommentNotification(post, comment)
	want.Text = "Montréal\uFFFDto\uFFFD東京\n\n" + reply
	s.AssertEmailEnqueued(want)
	if stored, err := models.Posts().Find(s, post.ID); err != nil || stored.Title != title {
		t.Fatalf("legacy title changed: %q, %v", stored.Title, err)
	}
}

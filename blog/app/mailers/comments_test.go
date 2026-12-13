package mailers_test

import (
	"testing"

	"example.com/blog/app/mailers"
	"example.com/blog/app/models"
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

func TestCommentNotificationWithLegacyTitle(t *testing.T) {
	post := models.Post{Title: "Montréal\x00to\xff東京"}
	comment := models.Comment{Body: "Bon voyage!"}
	if got := mailers.CommentNotification(post, comment).Text; got != "Montréal\uFFFDto\uFFFD東京\n\nBon voyage!" {
		t.Fatalf("unexpected message text: %q", got)
	}
}

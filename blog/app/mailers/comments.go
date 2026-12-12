package mailers

import (
	"strings"

	"example.com/blog/app/models"
	"github.com/tramhq/tram/mail"
)

func CommentNotification(post models.Post, comment models.Comment) mail.Message {
	return mail.Message{
		From:    "journal@example.test",
		To:      "editor@example.test",
		Subject: "New comment on Tram Journal",
		Text:    readableTitle(post.Title) + "\n\n" + comment.Body,
	}
}

// Older posts may contain bytes that cannot appear in a plain text message.
func readableTitle(title string) string {
	return strings.ReplaceAll(strings.ToValidUTF8(title, "\uFFFD"), "\x00", "\uFFFD")
}

package mailers

import (
	"fmt"

	"example.com/blog/app/models"
	"github.com/tramhq/tram/mail"
)

func EditorDigest(activity models.Activity) mail.Message {
	return mail.Message{
		From:    "journal@example.test",
		To:      "editor@example.test",
		Subject: "Tram Journal activity",
		Text: fmt.Sprintf("Posts: %d\nReplies: %d\n\nLatest post: %s",
			activity.Posts, activity.Replies, readableTitle(activity.LatestTitle)),
	}
}

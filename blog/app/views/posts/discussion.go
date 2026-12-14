package posts

import (
	"example.com/blog/app/models"
	"example.com/blog/app/views/comments"
	"github.com/tramhq/tram/view"
)

func discussion(post models.Post, replies models.Discussion) view.HTML {
	return comments.Discussion(post, replies, comments.ReplyForm{})
}

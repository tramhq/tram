package controllers

import (
	"errors"
	"net/http"

	"example.com/blog/app/mailers"
	"example.com/blog/app/models"
	"example.com/blog/app/views/comments"
	"example.com/blog/app/views/partials"
	"example.com/blog/routes"
	"github.com/tramhq/tram/app"
)

type CommentsController struct{}

func (c *CommentsController) Create(ctx *app.Context, postID int64, params models.CommentParams) error {
	post, err := models.Posts().Find(ctx, postID)
	if err != nil {
		return err
	}
	err = ctx.Transaction(func(tx *app.Tx) error {
		comment, err := post.Comments().Create(tx, params)
		if err != nil {
			return err
		}
		return mailers.CommentNotification(post, comment).DeliverLater(tx)
	})
	if err != nil {
		var invalid app.Invalid
		if errors.As(err, &invalid) {
			return c.discussion(ctx, post, http.StatusUnprocessableEntity, invalid.Error())
		}
		return err
	}
	ctx.Broadcast(routes.PostCommentsPath(post.ID))
	return ctx.Redirect(routes.PostPath(post.ID))
}

func (c *CommentsController) Index(ctx *app.Context, postID int64) error {
	post, err := models.Posts().Find(ctx, postID)
	if err != nil {
		return err
	}
	if ctx.StreamRequested() {
		return ctx.StreamUpdates(routes.PostCommentsPath(post.ID), func() ([]app.Update, error) {
			replies, err := post.PublicReplies(ctx)
			if err != nil {
				return nil, err
			}
			file, err := post.Attachment().Info(ctx)
			if err != nil {
				return nil, err
			}
			updates := []app.Update{{Target: post.RepliesID(), Content: partials.Replies(replies)}}
			if file.Name != "" {
				updates = append(updates, app.Update{
					Target: post.AttachmentID(), Content: partials.Attachment(post.ID, file.Name),
				})
			}
			return updates, nil
		})
	}
	return c.discussion(ctx, post, http.StatusOK)
}

func (c *CommentsController) discussion(ctx *app.Context, post models.Post, status int, messages ...string) error {
	replies, err := post.PublicReplies(ctx)
	if err != nil {
		return err
	}
	ctx.NoStore()
	return ctx.HTMLStatus(status, comments.Index(post, replies, messages...))
}

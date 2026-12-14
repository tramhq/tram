package controllers

import (
	"errors"
	"net/http"
	"strconv"

	"example.com/blog/app/mailers"
	"example.com/blog/app/models"
	"example.com/blog/app/views/comments"
	"example.com/blog/app/views/partials"
	"example.com/blog/routes"
	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/db"
)

type CommentsController struct{}

func (c *CommentsController) Create(ctx *app.Context, postID int64, params models.CommentParams) error {
	var post models.Post
	closed := errors.New("replies are closed")
	err := ctx.Transaction(func(tx *app.Tx) error {
		var err error
		post, err = models.Posts().FindForReply(tx, postID)
		if err != nil {
			return err
		}
		if post.RepliesClosed {
			return closed
		}
		comment, err := post.Comments().Create(tx, params)
		if err != nil {
			return err
		}
		return mailers.CommentNotification(post, comment).DeliverLater(tx)
	})
	if err != nil {
		if errors.Is(err, closed) {
			if err := db.ValidateText(params.Body); err != nil {
				return err
			}
			return c.discussion(ctx, post, http.StatusConflict, "", params.Body)
		}
		var invalid app.Invalid
		if errors.As(err, &invalid) {
			return c.discussion(ctx, post, http.StatusUnprocessableEntity, invalid.Error(), "")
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
	query, err := ctx.Query()
	if err != nil {
		return err
	}
	if values := query["before"]; len(values) > 0 {
		before, err := strconv.ParseUint(values[0], 10, 63)
		if len(values) != 1 || err != nil || before == 0 || ctx.StreamRequested() {
			return ctx.TextStatus(http.StatusBadRequest, "Invalid comment page")
		}
		replies, err := post.EarlierReplies(ctx, int64(before))
		if err != nil {
			return err
		}
		ctx.NoStore()
		return ctx.HTML(comments.Index(post, replies, "", ""))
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
			updates := []app.Update{{Target: post.RepliesID(), Content: comments.Replies(post.ID, replies)}}
			if file.Name != "" {
				updates = append(updates, app.Update{
					Target: post.AttachmentID(), Content: partials.Attachment(post.ID, file.Name),
				})
			}
			return updates, nil
		})
	}
	return c.discussion(ctx, post, http.StatusOK, "", "")
}

func (c *CommentsController) discussion(ctx *app.Context, post models.Post, status int, message, draft string) error {
	replies, err := post.PublicReplies(ctx)
	if err != nil {
		return err
	}
	ctx.NoStore()
	return ctx.HTMLStatus(status, comments.Index(post, replies, message, draft))
}

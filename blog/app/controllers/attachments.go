package controllers

import (
	"example.com/blog/app/models"
	"example.com/blog/routes"
	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/auth"
)

type AttachmentsController struct{}

func (c *AttachmentsController) Create(ctx *app.Context, postID int64) error {
	session, err := auth.Require(ctx)
	if err != nil {
		return err
	}
	post, err := models.Posts().Find(ctx, postID)
	if err != nil {
		return err
	}
	if !post.OwnedBy(session.ID) {
		return app.Forbidden
	}
	if err := post.Attachment().Attach(ctx, ctx.File("attachment")); err != nil {
		return err
	}
	ctx.Broadcast(routes.PostCommentsPath(post.ID))
	return ctx.Redirect(routes.PostPath(post.ID))
}

func (c *AttachmentsController) Index(ctx *app.Context, postID int64) error {
	post, err := models.Posts().Find(ctx, postID)
	if err != nil {
		return err
	}
	return ctx.Download(post.Attachment())
}

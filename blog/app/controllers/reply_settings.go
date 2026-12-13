package controllers

import (
	"example.com/blog/app/views/reply_settings"
	"example.com/blog/routes"
	"github.com/tramhq/tram/app"
)

type ReplySettingsController struct{}

func (c *ReplySettingsController) Index(ctx *app.Context, postID int64) error {
	post, token, err := ownedPost(ctx, postID)
	if err != nil {
		return err
	}
	return ctx.HTML(reply_settings.Index(post, token))
}

func (c *ReplySettingsController) Create(ctx *app.Context, postID int64) error {
	post, _, err := ownedPost(ctx, postID)
	if err != nil {
		return err
	}
	form, err := ctx.Form()
	if err != nil {
		return err
	}
	closed, err := ctx.FormBool(form, "closed", false)
	if err != nil {
		return err
	}
	if err := ctx.Transaction(func(tx *app.Tx) error {
		return post.SetRepliesClosed(tx, closed)
	}); err != nil {
		return err
	}
	return ctx.Redirect(routes.PostPath(postID))
}

package controllers

import (
	"example.com/blog/app/models"
	"example.com/blog/app/views/saves"
	"example.com/blog/routes"
	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/auth"
)

type SavesController struct{}

func (c *SavesController) Index(ctx *app.Context, postID int64) error {
	session, err := auth.Require(ctx)
	if err != nil {
		return err
	}
	post, err := models.Posts().Find(ctx, postID)
	if err != nil {
		return err
	}
	saved, err := post.SavedBy(ctx, session.ID)
	if err != nil {
		return err
	}
	return ctx.HTML(saves.Index(post, saved, session.FormToken))
}

func (c *SavesController) Create(ctx *app.Context, postID int64) error {
	session, err := auth.Require(ctx)
	if err != nil {
		return err
	}
	post, err := models.Posts().Find(ctx, postID)
	if err != nil {
		return err
	}
	form, err := ctx.Form()
	if err != nil {
		return err
	}
	saved, err := ctx.FormBool(form, "saved", false)
	if err != nil {
		return err
	}
	if err := post.SetSaved(ctx, session.ID, saved); err != nil {
		return err
	}
	return ctx.Redirect(routes.BookmarksPath())
}

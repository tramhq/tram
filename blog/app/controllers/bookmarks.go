package controllers

import (
	"net/http"

	"example.com/blog/app/models"
	"example.com/blog/app/views/posts"
	"example.com/blog/routes"
	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/auth"
)

type BookmarksController struct{}

func (c *BookmarksController) Index(ctx *app.Context) error {
	session, err := auth.Require(ctx)
	if err != nil {
		return err
	}
	filter, ok := postFilter(ctx)
	if !ok {
		return ctx.TextStatus(http.StatusBadRequest, "Invalid page")
	}
	page, err := models.Posts().SavedPage(ctx, session.ID, filter)
	if err != nil {
		return err
	}
	data := postIndex(session, "Saved posts", routes.BookmarksPath(), filter, page)
	data.SavedOnly = true
	return ctx.HTML(posts.Index(data))
}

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
	query, err := ctx.Query()
	filter, ok := parsePostFilter(query, err)
	if !ok {
		return ctx.TextStatus(http.StatusBadRequest, "Invalid page")
	}
	if values := query["replies"]; len(values) > 0 {
		if len(values) != 1 || values[0] != "open" {
			return ctx.TextStatus(http.StatusBadRequest, "Invalid replies filter")
		}
		filter.OpenRepliesOnly = true
	}
	page, err := models.Posts().SavedPage(ctx, session.ID, filter)
	if err != nil {
		return err
	}
	data := postIndex(session, "Saved posts", routes.BookmarksPath(), filter, page)
	data.SavedOnly = true
	data.OpenRepliesOnly = filter.OpenRepliesOnly
	data.OpenRepliesPath = routes.BookmarksPath() + postQuery(models.PostFilter{
		TitleContains: filter.TitleContains, OpenRepliesOnly: true,
	})
	if filter.OpenRepliesOnly {
		data.ClearSearchPath = routes.BookmarksPath() + "?replies=open"
	}
	return ctx.HTML(posts.Index(data))
}

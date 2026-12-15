package controllers

import (
	"net/http"

	"example.com/blog/app/models"
	"example.com/blog/app/views/posts"
	"example.com/blog/routes"
	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/auth"
)

type MyPostsController struct{}

func (c *MyPostsController) Index(ctx *app.Context) error {
	session, err := auth.Require(ctx)
	if err != nil {
		return err
	}
	filter, ok := postFilter(ctx)
	if !ok {
		return ctx.TextStatus(http.StatusBadRequest, "Invalid page")
	}
	page, err := models.Posts().AuthorPage(ctx, session.ID, filter)
	if err != nil {
		return err
	}
	data := postIndex(session, "My posts", routes.MyPostsPath(), filter, page)
	data.Replies = page.Replies
	return ctx.HTML(posts.Index(data))
}

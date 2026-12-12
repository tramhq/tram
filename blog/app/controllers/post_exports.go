package controllers

import (
	"database/sql"
	"strconv"

	"example.com/blog/app/models"
	"github.com/tramhq/tram/app"
)

type PostExportsController struct{}

func (c *PostExportsController) Show(ctx *app.Context, year, month, id string) error {
	postID, err := strconv.ParseInt(id, 10, 64)
	if err != nil || postID < 1 || strconv.FormatInt(postID, 10) != id {
		return sql.ErrNoRows
	}
	post, err := models.Posts().Find(ctx, postID)
	if err != nil {
		return err
	}
	if y, m := post.ArchiveMonth(); year != y || month != m {
		return sql.ErrNoRows
	}
	return ctx.Markdown(post.Body)
}

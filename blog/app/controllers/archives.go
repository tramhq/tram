package controllers

import (
	"database/sql"

	"example.com/blog/internal/archive"
	"github.com/tramhq/tram/app"
)

type ArchivesController struct{}

func (c *ArchivesController) Show(ctx *app.Context, year, month string) error {
	date, ok := archive.ParseMonth(year + "-" + month)
	if !ok {
		return sql.ErrNoRows
	}
	page, err := archive.Page(ctx, date)
	if err != nil {
		return err
	}
	return ctx.HTML(page)
}

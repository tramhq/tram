package controllers

import (
	"database/sql"
	"net/http"
	"strconv"
	"strings"

	"example.com/blog/app/models/monthly"
	"example.com/blog/internal/archive"
	"github.com/tramhq/tram/app"
)

type ArchivesController struct{}

func (c *ArchivesController) Show(ctx *app.Context, year, month string) error {
	date, ok := archive.ParseMonth(year + "-" + month)
	if !ok {
		return sql.ErrNoRows
	}
	before, ok := archiveBefore(ctx)
	if !ok {
		return ctx.TextStatus(http.StatusBadRequest, "Invalid page")
	}

	var page monthly.Page
	err := ctx.Snapshot(func(tx *app.Snapshot) error {
		var err error
		page, err = monthly.ReadPage(tx, date, before)
		return err
	})
	if err != nil {
		return err
	}
	if len(page.Posts) == 0 {
		return sql.ErrNoRows
	}
	return ctx.HTML(archive.Render(date, page))
}

func archiveBefore(ctx *app.Context) (*int64, bool) {
	query, err := ctx.Query()
	if err != nil || len(query["before"]) > 1 {
		return nil, false
	}
	if !query.Has("before") {
		return nil, true
	}
	raw := query.Get("before")
	id, err := strconv.ParseInt(raw, 10, 64)
	return &id, err == nil && !strings.HasPrefix(raw, "+")
}

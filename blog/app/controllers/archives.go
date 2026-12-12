package controllers

import (
	"database/sql"
	"time"

	"example.com/blog/app/models"
	"example.com/blog/app/views/archives"
	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/view"
)

type ArchivesController struct{}

func (c *ArchivesController) Show(ctx *app.Context, year, month string) error {
	date, ok := ParseArchiveMonth(year + "-" + month)
	if !ok {
		return sql.ErrNoRows
	}
	page, err := ArchivePage(ctx, date)
	if err != nil {
		return err
	}
	return ctx.HTML(page)
}

func ParseArchiveMonth(month string) (time.Time, bool) {
	date, err := time.Parse("2006-01", month)
	return date, err == nil && date.Year() != 0
}

func ArchivePage(ctx db.Context, date time.Time) (view.HTML, error) {
	posts, err := models.PostsInMonth(ctx, date)
	if err != nil {
		return view.HTML{}, err
	}
	if len(posts) == 0 {
		return view.HTML{}, sql.ErrNoRows
	}
	return archives.Show(date.Format("January 2006"), posts), nil
}

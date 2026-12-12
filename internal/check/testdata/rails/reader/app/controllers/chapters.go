package controllers

import (
	"database/sql"
	"errors"
	"log"
	"net/http"

	"example.com/reader/app/models"
	"example.com/reader/app/views/chapters"
	"github.com/tramhq/tram/app"
)

type ChaptersController struct{}

func (c *ChaptersController) Show(ctx *app.Context, book, chapter string) error {
	ctx.NoStore()
	page, err := models.PublishedChapter(ctx, book, chapter)
	if errors.Is(err, sql.ErrNoRows) {
		return ctx.TextStatus(http.StatusNotFound, "Not found")
	}
	if err != nil {
		log.Print(err)
		return ctx.TextStatus(http.StatusInternalServerError, "Internal server error\n")
	}
	return ctx.HTML(chapters.Show(page))
}

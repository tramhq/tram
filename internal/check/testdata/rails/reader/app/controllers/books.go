package controllers

import (
	"database/sql"
	"errors"
	"log"
	"net/http"

	"example.com/reader/app/models"
	"example.com/reader/app/views/books"
	"github.com/tramhq/tram/app"
)

type BooksController struct{}

func (c *BooksController) Show(ctx *app.Context, book string) error {
	ctx.NoStore()
	title, err := models.BookTitle(ctx, book)
	if errors.Is(err, sql.ErrNoRows) {
		return ctx.TextStatus(http.StatusNotFound, "Not found")
	}
	if err != nil {
		log.Print(err)
		return ctx.TextStatus(http.StatusInternalServerError, "Internal server error\n")
	}
	return ctx.HTML(books.Show(title))
}

package controllers

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"

	"example.com/journal/app/models"
	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/db"
)

type CitationsController struct{}
type CitationParams struct{ Choice, Caption string }

func (*CitationsController) Create(ctx *app.Context, postID int64, form CitationParams) error {
	post, err := models.Posts().Find(ctx, postID)
	if err != nil {
		return err
	}
	choice, err := strconv.ParseInt(form.Choice, 10, 64)
	if err != nil || choice < 1 {
		return ctx.TextStatus(http.StatusUnprocessableEntity, "Choose a source.")
	}
	saved, err := post.Cite(ctx, choice, form.Caption)
	var invalid db.Invalid
	switch {
	case errors.As(err, &invalid):
		return ctx.TextStatus(http.StatusUnprocessableEntity, invalid.Error())
	case errors.Is(err, sql.ErrNoRows):
		return ctx.TextStatus(http.StatusUnprocessableEntity, "Choose an approved source not already cited here.")
	case err != nil:
		return err
	}
	return ctx.TextStatus(http.StatusCreated, saved.Caption)
}

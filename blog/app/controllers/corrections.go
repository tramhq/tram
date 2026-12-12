package controllers

import (
	"errors"
	"net/http"
	"strings"

	"example.com/blog/app/views/corrections"
	"example.com/blog/routes"
	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/db"
)

type CorrectionsController struct{}

type CorrectionParams struct {
	Title    string
	Revision string
}

func (c *CorrectionsController) Index(ctx *app.Context, postID int64) error {
	post, token, err := ownedPost(ctx, postID)
	if err != nil {
		return err
	}
	return ctx.HTML(corrections.Index(post, token, post.Title, post.TitleRevision, ""))
}

func (c *CorrectionsController) Create(ctx *app.Context, postID int64, params CorrectionParams) error {
	post, token, err := ownedPost(ctx, postID)
	if err != nil {
		return err
	}
	form, err := ctx.Form()
	if err != nil {
		return err
	}
	revision, err := ctx.FormInt64(form, "revision", false)
	if err != nil || strings.ContainsAny(params.Revision, "+-") {
		return ctx.TextStatus(http.StatusBadRequest, "Invalid title revision")
	}
	saved, err := post.CorrectTitle(ctx, params.Title, revision)
	var invalid app.Invalid
	if errors.As(err, &invalid) {
		if db.ValidateText(params.Title) != nil {
			params.Title = ""
		}
		// Keep the submitted revision until the author has seen a conflict.
		return ctx.HTMLStatus(http.StatusUnprocessableEntity, corrections.Index(post, token, params.Title, revision, invalid.Error()))
	}
	if err != nil {
		return err
	}
	if saved {
		return ctx.Redirect(routes.PostPath(postID))
	}
	latest, token, err := ownedPost(ctx, postID)
	if err != nil {
		return err
	}
	const message = "The title changed since you opened this page. Compare your draft with the published title above before saving again."
	return ctx.HTMLStatus(http.StatusConflict, corrections.Index(latest, token, params.Title, latest.TitleRevision, message))
}

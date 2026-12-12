package controllers

import (
	"errors"
	"math"
	"net/http"
	"strings"

	"example.com/blog/app/models"
	"example.com/blog/app/views/drafts"
	"example.com/blog/routes"
	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/auth"
	"github.com/tramhq/tram/db"
)

type DraftsController struct{}

func (c *DraftsController) Index(ctx *app.Context) error {
	session, err := auth.Require(ctx)
	if err != nil {
		return err
	}
	saved, err := models.Drafts().ForAuthor(ctx, session.ID)
	if err != nil {
		return err
	}
	draft := models.DraftParams{Title: saved.Title, Body: saved.Body, Revision: saved.Revision}
	return ctx.HTML(drafts.Index(session.FormToken, draft, models.Draft{}, ""))
}

func (c *DraftsController) Create(ctx *app.Context, params models.DraftParams) error {
	session, err := auth.Require(ctx)
	if err != nil {
		return err
	}
	form, err := ctx.Form()
	if err != nil {
		return err
	}
	// The generated integer binding accepts signed numbers. Revisions are unsigned.
	if strings.ContainsAny(form.Get("revision"), "+-") || params.Revision == math.MaxInt64 {
		return ctx.TextStatus(http.StatusBadRequest, "Invalid draft revision")
	}
	params.AuthorID = session.ID
	saved, err := models.Drafts().Save(ctx, params)
	var invalid app.Invalid
	if errors.As(err, &invalid) {
		if db.ValidateText(params.Title) != nil {
			params.Title = ""
		}
		if db.ValidateText(params.Body) != nil {
			params.Body = ""
		}
		return ctx.HTMLStatus(http.StatusUnprocessableEntity, drafts.Index(session.FormToken, params, models.Draft{}, invalid.Error()))
	}
	if err != nil {
		return err
	}
	if saved {
		return ctx.Redirect(routes.DraftsPath())
	}
	latest, err := models.Drafts().ForAuthor(ctx, session.ID)
	if err != nil {
		return err
	}
	params.Revision = latest.Revision
	if latest.Title == "" && latest.Body == "" {
		const message = "There’s no saved draft to compare. Your edits weren’t saved. Save again to keep them as a new private draft."
		return ctx.HTMLStatus(http.StatusConflict, drafts.Index(session.FormToken, params, models.Draft{}, message))
	}
	const message = "Your changes weren’t saved. Compare the last saved draft with your text below before saving again."
	return ctx.HTMLStatus(http.StatusConflict, drafts.Index(session.FormToken, params, latest, message))
}

package controllers

import (
	"errors"
	"math"
	"net/http"
	"strings"

	"example.com/blog/app/jobs"
	"example.com/blog/app/models"
	"example.com/blog/app/views/publications"
	"example.com/blog/routes"
	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/auth"
)

type PublicationsController struct{}

type PublicationParams struct {
	DraftID  string
	Revision string
}

func (c *PublicationsController) Index(ctx *app.Context) error {
	session, err := auth.Require(ctx)
	if err != nil {
		return err
	}
	draft, err := models.Drafts().ForAuthor(ctx, session.ID)
	if err != nil {
		return err
	}
	var message string
	if draft.Empty() {
		message = "There’s no saved draft to review."
	} else if err := draft.PostParams().Validate(); err != nil {
		message = err.Error()
	}
	return ctx.HTML(publications.Index(session.FormToken, draft, message))
}

func (c *PublicationsController) Create(ctx *app.Context, params PublicationParams) error {
	session, err := auth.Require(ctx)
	if err != nil {
		return err
	}
	form, err := ctx.Form()
	if err != nil {
		return err
	}
	id, err := ctx.FormInt64(form, "draft_id", false)
	if err != nil || id <= 0 || strings.ContainsAny(params.DraftID, "+-") {
		return ctx.TextStatus(http.StatusBadRequest, "Invalid draft ID")
	}
	revision, err := ctx.FormInt64(form, "revision", false)
	if err != nil || revision <= 0 || revision == math.MaxInt64 || strings.ContainsAny(params.Revision, "+-") {
		return ctx.TextStatus(http.StatusBadRequest, "Invalid draft revision")
	}
	draft, err := models.Drafts().ForAuthor(ctx, session.ID)
	if err != nil {
		return err
	}
	if draft.ID != id {
		return app.Forbidden
	}
	if draft.Empty() || draft.Revision != revision {
		return publicationConflict(ctx)
	}

	// Write first inside the transaction. A concurrent save or publication
	// changes the revision and prevents this copy from becoming a post.
	var post models.Post
	var cleared bool
	err = ctx.Transaction(func(tx *app.Tx) error {
		var err error
		cleared, err = draft.ClearForPublication(tx)
		if err != nil || !cleared {
			return err
		}
		post, err = models.Posts().Create(tx, draft.PostParams())
		if err != nil {
			return err
		}
		if jobs.DigestTrigger() == jobs.OnPublication {
			return jobs.EditorDigest.PerformLater(tx)
		}
		return nil
	})
	var invalid app.Invalid
	if errors.As(err, &invalid) {
		return ctx.HTMLStatus(http.StatusUnprocessableEntity, publications.Index("", models.Draft{}, invalid.Error()))
	}
	if err != nil {
		return err
	}
	if !cleared {
		return publicationConflict(ctx)
	}
	return ctx.Redirect(routes.PostPath(post.ID))
}

func publicationConflict(ctx *app.Context) error {
	const message = "This draft changed or was already published. Review the latest saved draft before publishing."
	return ctx.HTMLStatus(http.StatusConflict, publications.Index("", models.Draft{}, message))
}

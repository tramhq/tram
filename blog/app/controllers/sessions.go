package controllers

import (
	"errors"
	"net/http"

	"example.com/blog/app/views/sessions"
	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/auth"
)

type SessionsController struct{}

type SessionParams struct {
	Email    string
	Password string
}

func (c *SessionsController) Index(ctx *app.Context) error {
	return c.form(ctx, http.StatusOK)
}

func (c *SessionsController) Create(ctx *app.Context, params SessionParams) error {
	if err := auth.SignIn(ctx, params.Email, params.Password); err != nil {
		var invalid app.Invalid
		if errors.As(err, &invalid) {
			return c.form(ctx, http.StatusUnprocessableEntity, invalid.Error())
		}
		return err
	}
	return ctx.Redirect("/")
}

func (c *SessionsController) form(ctx *app.Context, status int, messages ...string) error {
	token, err := auth.LoginToken(ctx)
	if err != nil {
		return err
	}
	session, err := auth.Current(ctx)
	if err != nil {
		return err
	}
	notice := passwordChangedNotice(ctx, -1)
	changed := ctx.Method() == http.MethodGet && ctx.Cookie(notice.Name) == notice.Value
	if changed {
		ctx.SetCookie(notice)
	}
	return ctx.HTMLStatus(status, sessions.Index(token, session.Email, session.FormToken, changed, messages...))
}

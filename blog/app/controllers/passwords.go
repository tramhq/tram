package controllers

import (
	"errors"
	"net/http"

	"example.com/blog/app/mailers"
	"example.com/blog/app/views/passwords"
	"example.com/blog/routes"
	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/auth"
)

type PasswordsController struct{}

type PasswordParams struct {
	Email string
}

func (c *PasswordsController) Index(ctx *app.Context) error {
	return c.form(ctx, http.StatusOK)
}

func (c *PasswordsController) Create(ctx *app.Context, params PasswordParams) error {
	if err := auth.RequestReset(ctx, params.Email, mailers.PasswordReset); err != nil {
		if errors.Is(err, app.Forbidden) {
			return c.form(ctx, http.StatusForbidden, "This form expired. Enter your email again to request a code.")
		}
		var invalid app.Invalid
		if errors.As(err, &invalid) {
			return c.form(ctx, http.StatusUnprocessableEntity, invalid.Error())
		}
		return err
	}
	return ctx.Redirect(routes.PasswordResetsPath())
}

func (c *PasswordsController) form(ctx *app.Context, status int, messages ...string) error {
	token, err := auth.LoginToken(ctx)
	if err != nil {
		return err
	}
	return ctx.HTMLStatus(status, passwords.Index(token, messages...))
}

package controllers

import (
	"example.com/chime/app/models"
	"example.com/chime/routes"
	"github.com/tramhq/tram/app"
)

type TimedCuesController struct{}

func (*TimedCuesController) Create(ctx *app.Context) error {
	form, err := ctx.Form()
	if err != nil {
		return err
	}
	// Zero confirms the cue is on the beat. An omitted shift makes no decision.
	beats, err := ctx.FormInt64(form, "beats", false)
	if err != nil {
		return err
	}
	cue, err := models.Cues().Create(ctx, models.CueParams{
		Label: form.Get("label"), Beats: beats, Confirmed: true,
	})
	if err != nil {
		return err
	}
	return ctx.Redirect(routes.CuePath(cue.ID))
}

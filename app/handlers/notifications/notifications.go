// Package notifications lets each person choose what is worth interrupting them.
package notifications

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/internal/reminders"
	"app/internal/workspaces"
	"app/models"
	"app/services"
)

type choices struct {
	Payments bool `json:"payments"`
	Chores   bool `json:"chores"`
	Swaps    bool `json:"swaps"`
}

func (f *choices) Rules() validation.Rules { return validation.For(f) }

func Show(r *web.Request) *web.Response {
	w, err := workspaces.Current(r)
	if err != nil {
		return web.Fail(err)
	}
	settings, err := reminders.Find(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Notifications", inertia.Props{
		"workspace": w, "settings": settings, "publicKey": services.From(r).Push.PublicKey()})
}

func Update(r *web.Request) *web.Response {
	f, err := r.Validate[choices]()
	if err != nil {
		return web.Fail(err)
	}
	if err := reminders.Save(r, models.CurrentUser(r).ID, reminders.Settings(f)); err != nil {
		return web.Fail(err)
	}
	return web.Back()
}

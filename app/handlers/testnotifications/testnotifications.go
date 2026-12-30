// Package testnotifications sends a notification on request, to check that they arrive.
package testnotifications

import (
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/rate"
	"go.laravel.com/web"

	"app/internal/push"
	"app/internal/signin"
	"app/models"
	"app/services"
)

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if err := signin.Throttle(r, "test-notification:"+user.AuthIdentifier(), "test", rate.PerMinute(3)); err != nil {
		return web.Fail(err)
	}
	delivered, err := services.From(r).Push.Send(r, user.ID, push.Message{
		Title: lang.Get(r, "Notifications work"), Body: lang.Get(r, "This is how we'll let you know."), URL: "/", Tag: "test"})
	if err != nil {
		return web.Fail(err)
	}
	if !delivered {
		return web.Invalid("test", lang.Get(r, "It couldn't be sent. Turn notifications off and on again on this device."))
	}
	inertia.Flash(r, "toast", lang.Get(r, "Sent. It should arrive in a few seconds."))
	return web.Back()
}

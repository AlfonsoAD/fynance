// Package devices turns notifications on and off in one browser.
package devices

import (
	"errors"

	"go.laravel.com/lang"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/internal/push"
	"app/internal/reminders"
	"app/models"
)

type device struct {
	Endpoint string `json:"endpoint"`
	P256dh   string `json:"p256dh"`
	Auth     string `json:"auth"`
}

func (f *device) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Endpoint, rule.Required, rule.Max(2000)),
		rule.Field(&f.P256dh, rule.Required, rule.Max(200)),
		rule.Field(&f.Auth, rule.Required, rule.Max(100)),
	)
}

type address struct {
	Endpoint string `json:"endpoint"`
}

func (f *address) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Endpoint, rule.Required, rule.Max(2000)))
}

func Store(r *web.Request) *web.Response {
	f, err := r.Validate[device]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r).ID
	err = push.Save(r, user, push.Device{Endpoint: f.Endpoint, P256dh: f.P256dh, Auth: f.Auth})
	if errors.Is(err, push.ErrDevice) {
		return web.Invalid("endpoint", lang.Get(r, "This browser can't receive notifications."))
	}
	if err != nil {
		return web.Fail(err)
	}
	if err := reminders.Start(r, user); err != nil {
		return web.Fail(err)
	}
	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	f, err := r.Validate[address]()
	if err != nil {
		return web.Fail(err)
	}
	if err := push.Forget(r, models.CurrentUser(r).ID, f.Endpoint); err != nil {
		return web.Fail(err)
	}
	return web.Back()
}

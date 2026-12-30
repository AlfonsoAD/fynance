// Package challenges is the second step of signing in.
package challenges

import (
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/internal/audit"
	"app/internal/signin"
	"app/internal/twofactor"
)

type answer struct {
	Code string `json:"code"`
}

func (f *answer) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Code, rule.Required, rule.Max(40)).Label("code"))
}

func Create(r *web.Request) *web.Response {
	user, _, err := signin.Held(r)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		return web.Redirect("/login")
	}
	return inertia.Render("TwoFactor/Challenge", nil)
}

func Store(r *web.Request) *web.Response {
	user, remember, err := signin.Held(r)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		inertia.Flash(r, "toast", lang.Get(r, "That took too long. Log in again."))
		return web.Redirect("/login")
	}
	form, err := r.Validate[answer]()
	if err != nil {
		return web.Fail(err)
	}
	// The limit is per person and not per address, so many addresses can't share the guessing.
	key := "two-factor:" + user.AuthIdentifier()
	if err := signin.Throttle(r, key, "code", rate.PerMinute(5), rate.PerHour(20)); err != nil {
		return web.Fail(err)
	}
	result, err := twofactor.Verify(r, user.ID, strings.TrimSpace(form.Code))
	if err != nil {
		return web.Fail(err)
	}
	switch result {
	case twofactor.Rejected:
		return web.Invalid("code", lang.Get(r, "That code isn't right. Use the newest one."))
	case twofactor.ByRecoveryCode:
		if err := audit.Record(r, audit.Event{Actor: user.ID, Action: "two_factor.recovery"}); err != nil {
			return web.Fail(err)
		}
		inertia.Flash(r, "toast", lang.Get(r, "That recovery code no longer works. Check how many you have left in your profile."))
	}
	if err := rate.Clear(r, key); err != nil {
		return web.Fail(err)
	}
	return signin.Complete(r, user, remember)
}

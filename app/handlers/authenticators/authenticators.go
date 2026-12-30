// Package authenticators manages the phone that gives a person their sign-in codes.
package authenticators

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/crypt"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/internal/audit"
	"app/internal/push"
	"app/internal/signin"
	"app/internal/twofactor"
	"app/internal/workspaces"
	"app/models"
)

const (
	page       = "/profile/two-factor"
	shownCodes = "recovery_codes"
)

type confirmation struct {
	Code    string `json:"code"`
	Current string `json:"current"`
}

func (f *confirmation) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.Required, rule.Max(40)).Label("code"),
		rule.Field(&f.Current, rule.Required).Label("current password"),
	)
}

type Protected struct {
	Current string `json:"current"`
}

func (f *Protected) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Current, rule.Required).Label("current password"))
}

type setup struct {
	Key  string          `json:"key"`
	Link string          `json:"link"`
	QR   twofactor.Image `json:"qr"`
}

func Show(r *web.Request) *web.Response {
	w, err := workspaces.Current(r)
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	state, err := twofactor.Of(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	props := inertia.Props{"workspace": w, "state": state, "setup": nil, "codes": nil}
	if sealed, ok := r.Session().Value[string](shownCodes); ok {
		if props["codes"], err = crypt.Decrypt[[]string](r, sealed); err != nil {
			return web.Fail(err)
		}
	}
	if !state.Enabled {
		secret, err := twofactor.Pending(r, user.ID)
		if err != nil {
			return web.Fail(err)
		}
		if secret != "" {
			link := twofactor.Link(user.Email, secret)
			image, err := twofactor.QR(link)
			if err != nil {
				return web.Fail(err)
			}
			props["setup"] = setup{Key: secret, Link: link, QR: image}
		}
	}
	return inertia.Render("TwoFactor/Show", props)
}

func Store(r *web.Request) *web.Response {
	if err := twofactor.Begin(r, models.CurrentUser(r).ID); err != nil {
		return web.Fail(err)
	}
	return web.Redirect(page)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[confirmation]()
	if err != nil {
		return web.Fail(err)
	}
	if err := signin.CurrentPassword(r, form.Current); err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	var codes []string
	err = audit.Do(r, audit.Event{Actor: user.ID, Action: "two_factor.enable"}, func(ctx context.Context) error {
		if codes, err = twofactor.Confirm(ctx, user.ID, form.Code); err != nil {
			return err
		}
		if codes == nil {
			return signin.Invalid("code", lang.Get(r, "That code isn't right. Use the newest one."))
		}
		return nil
	})
	if err != nil {
		return web.Fail(err)
	}
	// Saving the same password again signs out the devices that never gave a code.
	if err := auth.UpdatePassword(r, form.Current); err != nil {
		return web.Fail(err)
	}
	if err := push.ForgetAll(r, user.ID); err != nil {
		return web.Fail(err)
	}
	return ShowCodes(r, codes)
}

func Destroy(r *web.Request) *web.Response {
	form, err := r.Validate[Protected]()
	if err != nil {
		return web.Fail(err)
	}
	if err := signin.CurrentPassword(r, form.Current); err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r).ID
	err = audit.Do(r, audit.Event{Actor: user, Action: "two_factor.disable"}, func(ctx context.Context) error {
		return twofactor.Remove(ctx, user)
	})
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", lang.Get(r, "Two-step verification is off."))
	return web.Redirect(page)
}

// ShowCodes shows them on the next page only. They are encrypted because sessions live in the database.
func ShowCodes(r *web.Request, codes []string) *web.Response {
	sealed, err := crypt.Encrypt(r, codes)
	if err != nil {
		return web.Fail(err)
	}
	r.Session().Flash(shownCodes, sealed)
	return web.Redirect(page)
}

package sessions

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/internal/push"
	"app/internal/signin"
	"app/internal/twofactor"
	"app/models"
)

type credentials struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *credentials) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

// departure names the browser, so it stops getting this person's notifications.
type departure struct {
	Endpoint string `json:"endpoint"`
}

func (f *departure) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Endpoint, rule.Max(2000)))
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Login", nil)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[credentials]()
	if err != nil {
		return web.Fail(err)
	}
	user, err := signin.Password(r, form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	state, err := twofactor.Of(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	if state.Enabled {
		signin.Hold(r, user, form.Remember)
		return web.Redirect("/two-factor")
	}
	return signin.Complete(r, user, form.Remember)
}

func Destroy(r *web.Request) *web.Response {
	form, err := r.Validate[departure]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Endpoint != "" {
		if err := push.Forget(r, models.CurrentUser(r).ID, form.Endpoint); err != nil {
			return web.Fail(err)
		}
	}
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	inertia.ClearHistory(r)
	return web.Redirect("/login")
}

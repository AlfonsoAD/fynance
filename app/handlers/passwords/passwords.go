package passwords

import (
	"context"
	"log/slog"

	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/mail"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/internal/audit"
	"app/internal/push"
	"app/internal/signin"
	"app/mails"
	"app/models"
)

type forgotForm struct {
	Email string `json:"email" transform:"lowercase"`
}

func (f *forgotForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email))
}

type resetForm struct {
	Token    string `json:"token"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *resetForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Token, rule.Required),
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required, rule.Min(10), hash.Password),
	)
}

type changeForm struct {
	Current  string `json:"current"`
	Password string `json:"password"`
}

func (f *changeForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Current, rule.Required).Label("current password"),
		rule.Field(&f.Password, rule.Required, rule.Min(10), hash.Password),
	)
}

func Forgot(*web.Request) *web.Response {
	return inertia.Render("Passwords/Forgot", nil)
}

// SendLink answers the same whether or not the email exists or the provider fails.
func SendLink(r *web.Request) *web.Response {
	form, err := r.Validate[forgotForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := signin.Throttle(r, "reset-network:"+signin.Network(r), "email", rate.PerMinute(5), rate.PerHour(20)); err != nil {
		return web.Fail(err)
	}
	// Waiting for the mail provider would make the answer slower only when the account exists.
	err = auth.SendResetLinkWith(r, form.Email, func(_ context.Context, user *models.User, link string) error {
		r.Background(func(ctx context.Context) error {
			return mail.To(user).Send(ctx, mails.ResetPassword{Name: user.Name, URL: link})
		})
		return nil
	})
	if err != nil {
		slog.ErrorContext(r, "password reset link failed", "error", err)
	}
	inertia.Flash(r, "toast", lang.Get(r, "If that email has an account, we sent it a link."))
	return web.Back()
}

func Edit(r *web.Request) *web.Response {
	token, email := r.PathValue("token"), r.URL.Query().Get("email")
	user, err := auth.ValidateResetToken[models.User](r, email, token)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Passwords/Reset", inertia.Props{"token": token, "email": email, "valid": user != nil})
}

func Reset(r *web.Request) *web.Response {
	form, err := r.Validate[resetForm]()
	if err != nil {
		return web.Fail(err)
	}
	user, err := auth.ResetPassword[models.User](r, form.Email, form.Token, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if err := push.ForgetAll(r, user.ID); err != nil {
		return web.Fail(err)
	}
	if err := audit.Record(r, audit.Event{Actor: user.ID, Action: "password.reset"}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", lang.Get(r, "Password saved. Log in with the new one."))
	return web.Redirect("/login")
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[changeForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := signin.CurrentPassword(r, form.Current); err != nil {
		return web.Fail(err)
	}
	if err := auth.UpdatePassword(r, form.Password); err != nil {
		return web.Fail(err)
	}
	if err := push.ForgetAll(r, models.CurrentUser(r).ID); err != nil {
		return web.Fail(err)
	}
	if err := audit.Record(r, audit.Event{Actor: models.CurrentUser(r).ID, Action: "password.change"}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", lang.Get(r, "Password changed. Your other devices were logged out."))
	return web.Back()
}

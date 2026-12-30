// Package signin holds the steps between a correct password and an open session.
package signin

import (
	"context"
	"errors"
	"math"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
)

const (
	heldUser     = "two_factor.user"
	heldRemember = "two_factor.remember"
	heldUntil    = "two_factor.until"
	holdFor      = 10 * time.Minute
)

// Password returns the person without signing them in, so a second step can come first.
func Password(r *web.Request, email, password string) (*models.User, error) {
	key := "login:" + email + "|" + r.IPNetwork()
	if err := Throttle(r, key, "email", rate.PerMinute(5)); err != nil {
		return nil, err
	}
	// A success doesn't clear this one, or one known password would allow endless guesses on other accounts.
	if err := Throttle(r, "login-network:"+r.IPNetwork(), "email", rate.PerMinute(60)); err != nil {
		return nil, err
	}
	user, err := auth.Validate[models.User](r, email, password)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, Invalid("email", lang.Get(r, "These credentials do not match our records."))
	}
	return user, rate.Clear(r, key)
}

// CurrentPassword checks it again before a change that an open session alone must not allow.
func CurrentPassword(r *web.Request, password string) error {
	key := "password:" + auth.ID(r)
	if err := Throttle(r, key, "current", rate.PerMinute(5)); err != nil {
		return err
	}
	if !auth.CheckPassword(r, password) {
		return Invalid("current", lang.Get(r, "That isn't your current password."))
	}
	return rate.Clear(r, key)
}

// Hold remembers who passed the password step. It gives no access by itself.
func Hold(r *web.Request, user *models.User, remember bool) {
	s := r.Session()
	s.Regenerate()
	s.Put(heldUser, user.AuthIdentifier())
	s.Put(heldRemember, remember)
	s.Put(heldUntil, strconv.FormatInt(date.Now(r).Add(holdFor).Unix(), 10))
}

// Held returns nil when nobody passed the password step recently.
func Held(r *web.Request) (user *models.User, remember bool, err error) {
	id, ok := r.Session().Value[string](heldUser)
	if !ok {
		return nil, false, nil
	}
	saved, _ := r.Session().Value[string](heldUntil)
	until, err := strconv.ParseInt(saved, 10, 64)
	if err != nil || date.Now(r).Unix() >= until {
		release(r)
		return nil, false, nil
	}
	remember, _ = r.Session().Value[bool](heldRemember)
	found, err := model.Query[models.User]().Find(r, id)
	user, err = auth.Found(&found, err)
	return user, remember, err
}

func release(r *web.Request) {
	r.Session().Forget(heldUser, heldRemember, heldUntil)
}

func Complete(r *web.Request, user *models.User, remember bool) *web.Response {
	release(r)
	if err := auth.Login(r, user, remember); err != nil {
		return web.Fail(err)
	}
	if token, ok := r.Session().Pull[string]("invitation_token"); ok {
		return web.Redirect("/invitations/" + token)
	}
	return auth.RedirectIntendedRoute("home")
}

func Throttle(ctx context.Context, key, field string, limit rate.Limit, more ...rate.Limit) error {
	_, err := rate.Attempt(ctx, strings.ToLower(key), limit, more...)
	if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
		seconds := max(int(math.Ceil(tooMany.RetryAfter.Seconds())), 1)
		return tooMany.On(field, lang.Choice(ctx, seconds, "Too many login attempts. Please try again in :seconds second.",
			"Too many login attempts. Please try again in :seconds seconds.", "seconds", seconds))
	}
	return err
}

func Invalid(field, message string) error {
	return &web.InputError{Fields: validation.Errors{{Field: field, Messages: []string{message}}}}
}

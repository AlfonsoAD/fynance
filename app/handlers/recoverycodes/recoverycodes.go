// Package recoverycodes replaces the codes that work without the phone.
package recoverycodes

import (
	"context"
	"net/http"

	"go.laravel.com/web"

	"app/handlers/authenticators"
	"app/internal/audit"
	"app/internal/signin"
	"app/internal/twofactor"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[authenticators.Protected]()
	if err != nil {
		return web.Fail(err)
	}
	if err := signin.CurrentPassword(r, form.Current); err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r).ID
	var codes []string
	err = audit.Do(r, audit.Event{Actor: user, Action: "two_factor.codes"}, func(ctx context.Context) error {
		codes, err = twofactor.RenewCodes(ctx, user)
		if err == nil && codes == nil {
			return &web.Error{Status: http.StatusConflict}
		}
		return err
	})
	if err != nil {
		return web.Fail(err)
	}
	return authenticators.ShowCodes(r, codes)
}

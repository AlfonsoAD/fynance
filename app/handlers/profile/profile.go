package profile

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/internal/twofactor"
	"app/internal/workspaces"
	"app/models"
)

type colors struct {
	Personal string `json:"personal"`
	Family   string `json:"family"`
}

func (f *colors) Rules() validation.Rules {
	palette := rule.In("corn", "sky", "mint", "pink", "peach", "lilac", "lime", "silver")
	return validation.For(f,
		rule.Field(&f.Personal, rule.Required, palette),
		rule.Field(&f.Family, rule.Required, palette, rule.Different(&f.Personal)),
	)
}

func Show(r *web.Request) *web.Response {
	w, err := workspaces.Current(r)
	if err != nil {
		return web.Fail(err)
	}
	state, err := twofactor.Of(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Profile", inertia.Props{"workspace": w, "twoFactor": state.Enabled})
}

func UpdateColors(r *web.Request) *web.Response {
	form, err := r.Validate[colors]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := db.Exec(r, `update users set personal_color = ?, family_color = ?, updated_at = now() where id = ?`,
		form.Personal, form.Family, models.CurrentUser(r).ID); err != nil {
		return web.Fail(err)
	}
	return web.Back()
}

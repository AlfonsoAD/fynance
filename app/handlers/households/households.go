package households

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/internal/workspaces"
	"app/models"
)

type store struct {
	Name string `json:"name"`
}

func (f *store) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(60)))
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Households/Create", nil)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[store]()
	if err != nil {
		return web.Fail(err)
	}
	id, err := workspaces.CreateFamily(r, models.CurrentUser(r).ID, form.Name)
	if errors.Is(err, workspaces.ErrAlreadyInFamily) {
		return web.Invalid("name", lang.Get(r, "You already belong to a family."))
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/w/" + id.String())
}

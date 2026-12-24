package categories

import (
	"context"
	"errors"
	"uuid"

	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/internal/accounts"
	"app/internal/audit"
	"app/internal/workspaces"
	"app/models"
)

type storeCategory struct {
	Name      string `json:"name"`
	Direction string `json:"direction"`
}

func (f *storeCategory) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(60)),
		rule.Field(&f.Direction, rule.Required, rule.In("expense", "income")),
	)
}

type renameCategory struct {
	Name string `json:"name"`
}

func (f *renameCategory) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(60)))
}

func Index(r *web.Request) *web.Response {
	w, err := workspaces.FromRequest(r)
	if err != nil {
		return web.Fail(err)
	}
	list, err := accounts.Categories(r, w.ID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Categories/Index", inertia.Props{"workspace": w, "categories": list, "canManage": w.CanManage()})
}

func Store(r *web.Request) *web.Response {
	w, err := workspaces.ManagedFromRequest(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[storeCategory]()
	if err != nil {
		return web.Fail(err)
	}
	return respond(r, accounts.AddCategory(r, w.ID, form.Name, form.Direction), "Category added.")
}

func Update(r *web.Request) *web.Response {
	w, id, err := target(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[renameCategory]()
	if err != nil {
		return web.Fail(err)
	}
	return respond(r, audit.Do(r, audit.Event{Actor: models.CurrentUser(r).ID, Workspace: w.ID, Action: "category.rename", Entity: id}, func(ctx context.Context) error {
		return accounts.RenameCategory(ctx, w.ID, id, form.Name)
	}), "Category updated.")
}

func Destroy(r *web.Request) *web.Response {
	w, id, err := target(r)
	if err != nil {
		return web.Fail(err)
	}
	return respond(r, audit.Do(r, audit.Event{Actor: models.CurrentUser(r).ID, Workspace: w.ID, Action: "category.archive", Entity: id}, func(ctx context.Context) error {
		return accounts.ArchiveCategory(ctx, w.ID, id)
	}), "Category archived.")
}

func target(r *web.Request) (workspaces.Workspace, uuid.UUID, error) {
	w, err := workspaces.ManagedFromRequest(r)
	if err != nil {
		return w, uuid.Nil(), err
	}
	id, err := uuid.Parse(r.PathValue("category"))
	if err != nil {
		return w, id, web.Errorf(404, "category not found")
	}
	return w, id, nil
}

func respond(r *web.Request, err error, message string) *web.Response {
	if errors.Is(err, accounts.ErrNameTaken) {
		return web.Invalid("name", lang.Get(r, "That name is already in use."))
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", lang.Get(r, message))
	return web.Back()
}

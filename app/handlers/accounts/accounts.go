package accounts

import (
	"context"
	"errors"
	"uuid"

	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/internal/accounts"
	"app/internal/audit"
	"app/internal/workspaces"
	"app/models"
)

type storeAccount struct {
	ID      string          `json:"id"`
	Name    string          `json:"name"`
	Subtype string          `json:"subtype"`
	Balance numeric.Decimal `json:"balance"`
}

func (f *storeAccount) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ID, rule.Required, rule.UUID),
		rule.Field(&f.Name, rule.Required, rule.Max(60)),
		rule.Field(&f.Subtype, rule.Required, rule.In("cash", "bank", "savings", "credit")).Label("account type"),
		rule.Field(&f.Balance, rule.Required, rule.DecimalBetween(0, 2), rule.Between(-999999999, 999999999)),
	)
}

type renameAccount struct {
	Name string `json:"name"`
}

func (f *renameAccount) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(60)))
}

func Index(r *web.Request) *web.Response {
	w, err := workspaces.FromRequest(r)
	if err != nil {
		return web.Fail(err)
	}
	list, err := accounts.List(r, w.ID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Accounts/Index", inertia.Props{
		"workspace": w, "accounts": list, "canManage": w.CanManage(), "newId": uuid.New(),
	})
}

func Store(r *web.Request) *web.Response {
	w, err := workspaces.ManagedFromRequest(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[storeAccount]()
	if err != nil {
		return web.Fail(err)
	}
	id, err := uuid.Parse(form.ID)
	if err != nil {
		return web.Fail(err)
	}
	err = accounts.Open(r, models.CurrentUser(r).ID, w.ID, accounts.Opening{ID: id, Name: form.Name, Subtype: form.Subtype, Balance: form.Balance})
	return respond(r, err, "Account added.")
}

func Update(r *web.Request) *web.Response {
	w, id, err := target(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[renameAccount]()
	if err != nil {
		return web.Fail(err)
	}
	return respond(r, audit.Do(r, audit.Event{Actor: models.CurrentUser(r).ID, Workspace: w.ID, Action: "account.rename", Entity: id}, func(ctx context.Context) error {
		return accounts.Rename(ctx, w.ID, id, form.Name)
	}), "Account updated.")
}

func Destroy(r *web.Request) *web.Response {
	w, id, err := target(r)
	if err != nil {
		return web.Fail(err)
	}
	return respond(r, audit.Do(r, audit.Event{Actor: models.CurrentUser(r).ID, Workspace: w.ID, Action: "account.archive", Entity: id}, func(ctx context.Context) error {
		return accounts.Archive(ctx, w.ID, id)
	}), "Account archived.")
}

func target(r *web.Request) (workspaces.Workspace, uuid.UUID, error) {
	w, err := workspaces.ManagedFromRequest(r)
	if err != nil {
		return w, uuid.Nil(), err
	}
	id, err := uuid.Parse(r.PathValue("account"))
	if err != nil {
		return w, id, web.Errorf(404, "account not found")
	}
	return w, id, nil
}

func respond(r *web.Request, err error, message string) *web.Response {
	switch {
	case errors.Is(err, accounts.ErrNameTaken):
		return web.Invalid("name", lang.Get(r, "That name is already in use."))
	case errors.Is(err, accounts.ErrHasBalance):
		return web.Invalid("account", lang.Get(r, "Move its balance to another account before archiving it."))
	case errors.Is(err, accounts.ErrReserved):
		return web.Invalid("account", lang.Get(r, "Take the money set aside here out of your goals before archiving it."))
	case errors.Is(err, accounts.ErrConflict):
		return web.Invalid("name", lang.Get(r, "Reload the page and try again."))
	case err != nil:
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", lang.Get(r, message))
	return web.Back()
}

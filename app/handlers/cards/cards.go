package cards

import (
	"errors"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/internal/calendar"
	"app/internal/cards"
	"app/internal/movements"
	"app/internal/workspaces"
	"app/models"
)

type settingsForm struct {
	ClosingDay  int `json:"closing_day"`
	PaymentDays int `json:"payment_days"`
}

func (f *settingsForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ClosingDay, rule.Required, rule.Between(1, 31)),
		rule.Field(&f.PaymentDays, rule.Required, rule.Between(1, 27)),
	)
}

type statementForm struct {
	ClosedOn date.Date       `json:"closed_on"`
	Amount   numeric.Decimal `json:"amount"`
}

func (f *statementForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ClosedOn, rule.Required),
		rule.Field(&f.Amount, rule.Required, rule.DecimalBetween(0, 2), rule.Between(0, 999999999)),
	)
}

func Show(r *web.Request) *web.Response {
	w, err := workspaces.FromRequest(r)
	if err != nil {
		return web.Fail(err)
	}
	id, err := cardID(r)
	if err != nil {
		return web.Fail(err)
	}
	card, err := cards.Find(r, w.ID, id)
	if err != nil {
		return web.Fail(err)
	}
	recent, err := movements.List(r, w.ID, movements.Filter{Account: id, Limit: 6})
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Cards/Show", inertia.Props{
		"workspace": w, "card": card, "recent": recent, "canManage": w.CanManage(), "today": calendar.Today(r),
	})
}

func Update(r *web.Request) *web.Response {
	w, id, err := managed(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[settingsForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := cards.SaveSettings(r, w.ID, id, cards.Settings{ClosingDay: form.ClosingDay, PaymentDays: form.PaymentDays}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", lang.Get(r, "Card dates saved."))
	return web.Back()
}

func ConfirmStatement(r *web.Request) *web.Response {
	w, id, err := managed(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[statementForm]()
	if err != nil {
		return web.Fail(err)
	}
	err = cards.ConfirmStatement(r, models.CurrentUser(r).ID, w.ID, id, form.ClosedOn, form.Amount)
	if errors.Is(err, cards.ErrStaleStatement) {
		return web.Invalid("amount", lang.Get(r, "Reload the page and try again."))
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", lang.Get(r, "Statement saved."))
	return web.Back()
}

func managed(r *web.Request) (workspaces.Workspace, uuid.UUID, error) {
	w, err := workspaces.ManagedFromRequest(r)
	if err != nil {
		return w, uuid.Nil(), err
	}
	id, err := cardID(r)
	return w, id, err
}

func cardID(r *web.Request) (uuid.UUID, error) {
	id, err := uuid.Parse(r.PathValue("card"))
	if err != nil {
		return id, web.Errorf(404, "card not found")
	}
	return id, nil
}

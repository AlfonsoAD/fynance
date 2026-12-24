package debts

import (
	"context"
	"errors"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/internal/accounts"
	"app/internal/audit"
	"app/internal/bills"
	"app/internal/calendar"
	"app/internal/debts"
	"app/internal/workspaces"
	"app/models"
)

type InstallmentFields struct {
	HasInstallment    bool            `json:"has_installment"`
	InstallmentAmount numeric.Decimal `json:"installment_amount"`
	Frequency         string          `json:"frequency"`
	Interval          int             `json:"interval"`
	NextOn            *date.Date      `json:"next_on"`
}

func (f *InstallmentFields) installment() *debts.Installment {
	if !f.HasInstallment {
		return nil
	}
	in := &debts.Installment{Amount: f.InstallmentAmount, Frequency: f.Frequency, Interval: f.Interval}
	if f.NextOn != nil {
		in.NextOn = *f.NextOn
	}
	return in
}

type debtForm struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Direction string          `json:"direction"`
	Currency  string          `json:"currency"`
	Amount    numeric.Decimal `json:"amount"`
	Account   string          `json:"account"`
	Pesos     numeric.Decimal `json:"pesos"`
	Date      date.Date       `json:"date"`
	InstallmentFields
}

func (f *debtForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ID, rule.Required, rule.UUID),
		rule.Field(&f.Name, rule.Required, rule.Max(60)),
		rule.Field(&f.Direction, rule.Required, rule.In(debts.Owed, debts.Lent)),
		rule.Field(&f.Currency, rule.Required, rule.In("MXN", "USD")),
		rule.Field(&f.Amount, rule.Required, rule.DecimalBetween(0, 2), rule.Between(0, 999999999)),
		rule.Field(&f.Pesos, rule.DecimalBetween(0, 2), rule.Between(0, 999999999)),
		rule.Field(&f.Date, rule.Required),
		rule.Field(&f.InstallmentAmount, rule.DecimalBetween(0, 2), rule.Between(0, 999999999)),
		rule.Field(&f.Frequency, rule.Required, rule.In("once", "weekly", "semimonthly", "monthly", "annual")),
		rule.Field(&f.Interval, rule.Required, rule.Between(1, 24)),
	)
}

type changeForm struct {
	Name string `json:"name"`
	InstallmentFields
}

func (f *changeForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(60)),
		rule.Field(&f.InstallmentAmount, rule.DecimalBetween(0, 2), rule.Between(0, 999999999)),
		rule.Field(&f.Frequency, rule.Required, rule.In("once", "weekly", "semimonthly", "monthly", "annual")),
		rule.Field(&f.Interval, rule.Required, rule.Between(1, 24)),
	)
}

func Index(r *web.Request) *web.Response {
	w, err := workspaces.FromRequest(r)
	if err != nil {
		return web.Fail(err)
	}
	list, err := debts.List(r, w.ID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Debts/Index", inertia.Props{"workspace": w, "debts": list, "canManage": w.CanManage(), "today": calendar.Today(r)})
}

func Create(r *web.Request) *web.Response {
	direction := debts.Owed
	if r.URL.Query().Get("direction") == debts.Lent {
		direction = debts.Lent
	}
	return form(r, nil, direction)
}

func Edit(r *web.Request) *web.Response {
	w, err := workspaces.ManagedFromRequest(r)
	if err != nil {
		return web.Fail(err)
	}
	d, err := debts.Find(r, w.ID, parseID(r.PathValue("debt")))
	if err != nil {
		return web.Fail(err)
	}
	if d.Canceled {
		return web.Redirect(path(w, d.ID))
	}
	return form(r, &d, d.Direction)
}

func form(r *web.Request, d *debts.Debt, direction string) *web.Response {
	w, err := workspaces.ManagedFromRequest(r)
	if err != nil {
		return web.Fail(err)
	}
	cash, err := accounts.Cash(r, w.ID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Debts/Form", inertia.Props{
		"workspace": w, "debt": d, "direction": direction, "accounts": cash, "today": calendar.Today(r), "newId": uuid.New(),
	})
}

func Store(r *web.Request) *web.Response {
	w, err := workspaces.ManagedFromRequest(r)
	if err != nil {
		return web.Fail(err)
	}
	f, err := r.Validate[debtForm]()
	if err != nil {
		return web.Fail(err)
	}
	id := parseID(f.ID)
	return respond(r, w, id, debts.Create(r, models.CurrentUser(r).ID, w.ID, debts.Opening{
		ID: id, Name: f.Name, Direction: f.Direction, Currency: f.Currency, Amount: f.Amount, AccountID: parseID(f.Account),
		Pesos: f.Pesos, Date: f.Date, Installment: f.installment(),
	}), "Debt saved.")
}

func Update(r *web.Request) *web.Response {
	w, err := workspaces.ManagedFromRequest(r)
	if err != nil {
		return web.Fail(err)
	}
	f, err := r.Validate[changeForm]()
	if err != nil {
		return web.Fail(err)
	}
	id, actor := parseID(r.PathValue("debt")), models.CurrentUser(r).ID
	return respond(r, w, id, audit.Do(r, audit.Event{Actor: actor, Workspace: w.ID, Action: "debt.update", Entity: id}, func(ctx context.Context) error {
		return debts.Update(ctx, actor, w.ID, id, f.Name, f.installment())
	}), "Debt saved.")
}

func Destroy(r *web.Request) *web.Response {
	w, err := workspaces.ManagedFromRequest(r)
	if err != nil {
		return web.Fail(err)
	}
	id, actor := parseID(r.PathValue("debt")), models.CurrentUser(r).ID
	return respond(r, w, uuid.Nil(), audit.Do(r, audit.Event{Actor: actor, Workspace: w.ID, Action: "debt.cancel", Entity: id}, func(ctx context.Context) error {
		return debts.Cancel(ctx, actor, w.ID, id)
	}), "Debt canceled.")
}

func Show(r *web.Request) *web.Response {
	w, err := workspaces.FromRequest(r)
	if err != nil {
		return web.Fail(err)
	}
	d, err := debts.Find(r, w.ID, parseID(r.PathValue("debt")))
	if err != nil {
		return web.Fail(err)
	}
	payments, err := debts.Payments(r, w.ID, d.ID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Debts/Show", inertia.Props{
		"workspace": w, "debt": d, "payments": payments, "canManage": w.CanManage(), "userId": models.CurrentUser(r).ID, "today": calendar.Today(r),
	})
}

func path(w workspaces.Workspace, debt uuid.UUID) string {
	base := "/w/" + w.ID.String() + "/debts"
	if debt == uuid.Nil() {
		return base
	}
	return base + "/" + debt.String()
}

func parseID(s string) uuid.UUID {
	id, err := uuid.Parse(s)
	if err != nil {
		return uuid.Nil()
	}
	return id
}

func respond(r *web.Request, w workspaces.Workspace, id uuid.UUID, err error, message string) *web.Response {
	for _, e := range []struct {
		err            error
		field, message string
	}{
		{debts.ErrAmount, "amount", "The amount must be greater than zero."},
		{debts.ErrPesos, "pesos", "Write how many pesos moved."},
		{debts.ErrDate, "date", "Choose today or an earlier date."},
		{debts.ErrAccount, "account", "Choose an account."},
		{debts.ErrNameTaken, "name", "That name is already in use."},
		{debts.ErrConflict, "name", "Reload the page and try again."},
		{debts.ErrClosed, "debt", "This debt was already canceled."},
		{debts.ErrHasPayments, "debt", "Cancel its payments first."},
		{debts.ErrArchived, "debt", "One of its accounts is archived."},
		{bills.ErrAmount, "installment_amount", "The amount must be greater than zero."},
		{bills.ErrDate, "next_on", "Choose a more recent date."},
	} {
		if errors.Is(err, e.err) {
			return web.Invalid(e.field, lang.Get(r, e.message))
		}
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", lang.Get(r, message))
	return web.Redirect(path(w, id))
}

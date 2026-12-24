package debtpayments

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

type paymentForm struct {
	Key      string           `json:"key"`
	Amount   numeric.Decimal  `json:"amount"`
	Total    numeric.Decimal  `json:"total"`
	Interest *numeric.Decimal `json:"interest"`
	Account  string           `json:"account"`
	Due      string           `json:"due"`
	Date     date.Date        `json:"date"`
}

func (f *paymentForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Key, rule.Required, rule.UUID),
		rule.Field(&f.Amount, rule.Required, rule.DecimalBetween(0, 2), rule.Between(0, 999999999)),
		rule.Field(&f.Total, rule.DecimalBetween(0, 2), rule.Between(0, 999999999)),
		rule.Field(&f.Interest, rule.DecimalBetween(0, 2), rule.Between(0, 999999999)),
		rule.Field(&f.Date, rule.Required),
	)
}

type splitForm struct {
	Amount numeric.Decimal `json:"amount"`
}

func (f *splitForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Amount, rule.Required, rule.DecimalBetween(0, 2), rule.Between(0, 999999999)))
}

func Create(r *web.Request) *web.Response {
	w, d, err := target(r)
	if err != nil {
		return web.Fail(err)
	}
	if d.Canceled {
		return web.Redirect(path(w, d))
	}
	if err := bills.Refresh(r, w.ID); err != nil {
		return web.Fail(err)
	}
	dues, err := bills.OpenForDebt(r, w.ID, d.ID)
	if err != nil {
		return web.Fail(err)
	}
	cash, err := accounts.Cash(r, w.ID)
	if err != nil {
		return web.Fail(err)
	}
	payments, err := debts.Payments(r, w.ID, d.ID)
	if err != nil {
		return web.Fail(err)
	}
	var last *debts.Payment
	if len(payments) > 0 {
		last = &payments[0]
	}
	return inertia.Render("Debts/Pay", inertia.Props{
		"workspace": w, "debt": d, "dues": dues[:min(len(dues), 3)], "accounts": cash, "last": last, "canManage": w.CanManage(),
		"today": calendar.Today(r), "requestKey": uuid.New(),
	})
}

func Store(r *web.Request) *web.Response {
	w, d, err := target(r)
	if err != nil {
		return web.Fail(err)
	}
	f, err := r.Validate[paymentForm]()
	if err != nil {
		return web.Fail(err)
	}
	return respond(r, w, d, debts.Pay(r, models.CurrentUser(r).ID, w.ID, d.ID, debts.Entry{
		Key: parseID(f.Key), AccountID: parseID(f.Account), DueID: parseID(f.Due), Pesos: f.Amount, Total: f.Total, Interest: f.Interest, Date: f.Date,
	}), "Payment recorded.")
}

func Edit(r *web.Request) *web.Response {
	w, d, p, err := changeable(r)
	if err != nil {
		return web.Fail(err)
	}
	if p.Reversed {
		return web.Redirect(path(w, d))
	}
	return inertia.Render("Debts/Split", inertia.Props{"workspace": w, "debt": d, "payment": p, "today": calendar.Today(r)})
}

func Update(r *web.Request) *web.Response {
	w, d, p, err := changeable(r)
	if err != nil {
		return web.Fail(err)
	}
	f, err := r.Validate[splitForm]()
	if err != nil {
		return web.Fail(err)
	}
	return respond(r, w, d, audited(r, w, "debt.payment.split", p.ID, func(ctx context.Context, actor int64) error {
		return debts.Split(ctx, actor, w.ID, d.ID, p.ID, f.Amount)
	}), "Interest saved.")
}

func Destroy(r *web.Request) *web.Response {
	w, d, p, err := changeable(r)
	if err != nil {
		return web.Fail(err)
	}
	return respond(r, w, d, audited(r, w, "debt.payment.cancel", p.ID, func(ctx context.Context, actor int64) error {
		return debts.CancelPayment(ctx, actor, w.ID, d.ID, p.ID)
	}), "Payment canceled.")
}

func audited(r *web.Request, w workspaces.Workspace, action string, entity uuid.UUID, change func(context.Context, int64) error) error {
	actor := models.CurrentUser(r).ID
	return audit.Do(r, audit.Event{Actor: actor, Workspace: w.ID, Action: action, Entity: entity}, func(ctx context.Context) error {
		return change(ctx, actor)
	})
}

func target(r *web.Request) (workspaces.Workspace, debts.Debt, error) {
	w, err := workspaces.FromRequest(r)
	if err != nil {
		return w, debts.Debt{}, err
	}
	d, err := debts.Find(r, w.ID, parseID(r.PathValue("debt")))
	return w, d, err
}

func changeable(r *web.Request) (workspaces.Workspace, debts.Debt, debts.Payment, error) {
	w, d, err := target(r)
	if err != nil {
		return w, d, debts.Payment{}, err
	}
	p, err := debts.FindPayment(r, w.ID, d.ID, parseID(r.PathValue("payment")))
	if err == nil && !w.CanManage() && p.AuthorID != models.CurrentUser(r).ID {
		err = web.Errorf(403, "not allowed")
	}
	return w, d, p, err
}

func path(w workspaces.Workspace, d debts.Debt) string {
	return "/w/" + w.ID.String() + "/debts/" + d.ID.String()
}

func parseID(s string) uuid.UUID {
	id, err := uuid.Parse(s)
	if err != nil {
		return uuid.Nil()
	}
	return id
}

func respond(r *web.Request, w workspaces.Workspace, d debts.Debt, err error, message string) *web.Response {
	for _, e := range []struct {
		err            error
		field, message string
	}{
		{debts.ErrAmount, "amount", "The amount must be greater than zero."},
		{debts.ErrPesos, "total", "Write how many dollars it covered."},
		{debts.ErrDate, "date", "Choose a date between the start of the debt and today."},
		{debts.ErrAccount, "account", "Choose an account."},
		{debts.ErrInterest, "interest", "The interest can't be more than the payment."},
		{debts.ErrOver, "interest", "That pays more than what is owed. Check the amount and the interest."},
		{debts.ErrClosed, "payment", "This was already canceled."},
		{debts.ErrArchived, "payment", "One of its accounts is archived."},
		{bills.ErrSettled, "due", "That installment was already paid or skipped."},
		{bills.ErrMovement, "due", "Choose one of the installments."},
	} {
		if errors.Is(err, e.err) {
			return web.Invalid(e.field, lang.Get(r, e.message))
		}
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", lang.Get(r, message))
	return web.Redirect(path(w, d))
}

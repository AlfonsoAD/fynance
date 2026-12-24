package reconciliations

import (
	"errors"
	"slices"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/internal/accounts"
	"app/internal/calendar"
	"app/internal/ledger"
	"app/internal/reconciliations"
	"app/internal/workspaces"
	"app/models"
)

type checkForm struct {
	Key      string          `json:"key"`
	Date     date.Date       `json:"date"`
	Book     numeric.Decimal `json:"book"`
	Observed numeric.Decimal `json:"observed"`
	Note     string          `json:"note"`
}

func (f *checkForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Key, rule.Required, rule.UUID),
		rule.Field(&f.Date, rule.Required),
		rule.Field(&f.Book, rule.Required, rule.DecimalBetween(0, 2)),
		rule.Field(&f.Observed, rule.Required, rule.DecimalBetween(0, 2), rule.Between(-999999999, 999999999)),
		rule.Field(&f.Note, rule.Max(200)),
	)
}

func Show(r *web.Request) *web.Response {
	w, account, err := target(r)
	if err != nil {
		return web.Fail(err)
	}
	today := calendar.Today(r)
	since, err := reconciliations.Since(r, w.ID, account.ID)
	if err != nil {
		return web.Fail(err)
	}
	asOf, err := date.Parse(r.URL.Query().Get("date"))
	if err != nil || asOf.Before(since) || asOf.After(today) {
		asOf = today
	}
	book, err := ledger.Balance(r, w.ID, account.ID, asOf)
	if err != nil {
		return web.Fail(err)
	}
	recent, err := reconciliations.Recent(r, w.ID, account.ID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Accounts/Check", inertia.Props{
		"workspace": w, "account": account, "book": book, "date": asOf, "since": since, "today": today, "recent": recent, "requestKey": uuid.New(),
	})
}

func Store(r *web.Request) *web.Response {
	w, account, err := target(r)
	if err != nil {
		return web.Fail(err)
	}
	f, err := r.Validate[checkForm]()
	if err != nil {
		return web.Fail(err)
	}
	key, err := uuid.Parse(f.Key)
	if err != nil {
		return web.Fail(err)
	}
	err = reconciliations.Record(r, models.CurrentUser(r).ID, w.ID, key, reconciliations.Check{
		AccountID: account.ID, AsOf: f.Date, Observed: f.Observed, Book: f.Book, Note: f.Note,
	})
	switch {
	case errors.Is(err, reconciliations.ErrReason):
		return web.Invalid("note", lang.Get(r, "Tell us why it differs."))
	case errors.Is(err, reconciliations.ErrChanged):
		return web.Invalid("observed", lang.Get(r, "The balance changed. Check it again."))
	case errors.Is(err, reconciliations.ErrDate):
		return web.Invalid("date", lang.Get(r, "Choose a date between the first movement and today."))
	case err != nil:
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", lang.Get(r, "Balance checked."))
	return web.Redirect("/w/" + w.ID.String() + "/accounts/" + account.ID.String() + "/check")
}

func target(r *web.Request) (workspaces.Workspace, accounts.Account, error) {
	w, err := workspaces.ManagedFromRequest(r)
	if err != nil {
		return w, accounts.Account{}, err
	}
	list, err := accounts.List(r, w.ID)
	if err != nil {
		return w, accounts.Account{}, err
	}
	i := slices.IndexFunc(list, func(a accounts.Account) bool { return a.ID.String() == r.PathValue("account") })
	if i < 0 {
		return w, accounts.Account{}, web.Errorf(404, "account not found")
	}
	return w, list[i], nil
}

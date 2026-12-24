package bills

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
	"app/internal/goals"
	"app/internal/movements"
	"app/internal/workspaces"
	"app/models"
)

type scheduleForm struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Amount    numeric.Decimal `json:"amount"`
	Currency  string          `json:"currency"`
	Frequency string          `json:"frequency"`
	Interval  int             `json:"interval"`
	NextOn    date.Date       `json:"next_on"`
	Category  string          `json:"category"`
	Concept   string          `json:"concept"`
}

func (f *scheduleForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ID, rule.Required, rule.UUID),
		rule.Field(&f.Name, rule.Required, rule.Max(60)),
		rule.Field(&f.Amount, rule.Required, rule.DecimalBetween(0, 2), rule.Between(0, 999999999)),
		rule.Field(&f.Currency, rule.Required, rule.In("MXN", "USD")),
		rule.Field(&f.Frequency, rule.Required, rule.In("once", "weekly", "semimonthly", "monthly", "annual")),
		rule.Field(&f.Interval, rule.Required, rule.Between(1, 24)),
		rule.Field(&f.NextOn, rule.Required),
	)
}

func (f *scheduleForm) terms() bills.Terms {
	t := bills.Terms{Name: f.Name, Amount: f.Amount, Currency: f.Currency, Frequency: f.Frequency, Interval: f.Interval,
		NextOn: f.NextOn, CategoryID: parseID(f.Category)}
	if id := parseID(f.Concept); id != uuid.Nil() {
		t.ConceptID = &id
	}
	return t
}

type paymentForm struct {
	Key     string          `json:"key"`
	Amount  numeric.Decimal `json:"amount"`
	Applied numeric.Decimal `json:"applied"`
	Settles bool            `json:"settles"`
	Account string          `json:"account"`
	Goal    string          `json:"goal"`
	Date    date.Date       `json:"date"`
}

func (f *paymentForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Key, rule.Required, rule.UUID),
		rule.Field(&f.Amount, rule.Required, rule.DecimalBetween(0, 2), rule.Between(0, 999999999)),
		rule.Field(&f.Applied, rule.DecimalBetween(0, 2), rule.Between(0, 999999999)),
		rule.Field(&f.Date, rule.Required),
	)
}

type linkForm struct {
	Movement string          `json:"movement"`
	Applied  numeric.Decimal `json:"applied"`
	Settles  bool            `json:"settles"`
}

func (f *linkForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Applied, rule.DecimalBetween(0, 2), rule.Between(0, 999999999)))
}

func Index(r *web.Request) *web.Response {
	w, err := workspaces.FromRequest(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := bills.Refresh(r, w.ID); err != nil {
		return web.Fail(err)
	}
	open, err := bills.Open(r, w.ID)
	if err != nil {
		return web.Fail(err)
	}
	paid, err := bills.RecentlyPaid(r, w.ID)
	if err != nil {
		return web.Fail(err)
	}
	schedules, err := bills.Schedules(r, w.ID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Bills/Index", inertia.Props{
		"workspace": w, "open": open, "paid": paid, "schedules": schedules, "canManage": w.CanManage(),
		"totals": totals(open), "today": calendar.Today(r),
	})
}

// totals never mixes currencies: dollars become pesos only when someone pays.
func totals(open []bills.Occurrence) map[string]numeric.Decimal {
	sums := map[string]numeric.Decimal{"MXN": numeric.MustParse("0.00"), "USD": numeric.MustParse("0.00")}
	for _, o := range open {
		sums[o.Currency] = sums[o.Currency].Add(o.Remaining)
	}
	return sums
}

func Create(r *web.Request) *web.Response {
	return form(r, nil)
}

func Edit(r *web.Request) *web.Response {
	w, err := workspaces.ManagedFromRequest(r)
	if err != nil {
		return web.Fail(err)
	}
	s, err := bills.FindSchedule(r, w.ID, parseID(r.PathValue("schedule")))
	if err != nil {
		return web.Fail(err)
	}
	if s.DebtID != nil {
		return web.Redirect("/w/" + w.ID.String() + "/debts/" + s.DebtID.String() + "/edit")
	}
	return form(r, &s)
}

func form(r *web.Request, s *bills.Schedule) *web.Response {
	w, err := workspaces.ManagedFromRequest(r)
	if err != nil {
		return web.Fail(err)
	}
	options, err := movements.FormOptions(r, models.CurrentUser(r).ID, w.ID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Bills/Form", inertia.Props{
		"workspace": w, "schedule": s, "categories": options.Categories, "concepts": options.Concepts, "today": calendar.Today(r), "newId": uuid.New(),
	})
}

func Store(r *web.Request) *web.Response {
	w, err := workspaces.ManagedFromRequest(r)
	if err != nil {
		return web.Fail(err)
	}
	f, err := r.Validate[scheduleForm]()
	if err != nil {
		return web.Fail(err)
	}
	return respond(r, w, bills.Create(r, models.CurrentUser(r).ID, w.ID, parseID(f.ID), f.terms()), "Payment saved.")
}

func Update(r *web.Request) *web.Response {
	w, err := workspaces.ManagedFromRequest(r)
	if err != nil {
		return web.Fail(err)
	}
	f, err := r.Validate[scheduleForm]()
	if err != nil {
		return web.Fail(err)
	}
	return respond(r, w, audit.Do(r, audit.Event{Actor: models.CurrentUser(r).ID, Workspace: w.ID, Action: "bill.update", Entity: parseID(r.PathValue("schedule"))}, func(ctx context.Context) error {
		if err := ownSchedule(ctx, w.ID, parseID(r.PathValue("schedule"))); err != nil {
			return err
		}
		return bills.Update(ctx, w.ID, parseID(r.PathValue("schedule")), f.terms())
	}), "Payment saved.")
}

func Destroy(r *web.Request) *web.Response {
	w, err := workspaces.ManagedFromRequest(r)
	if err != nil {
		return web.Fail(err)
	}
	return respond(r, w, audit.Do(r, audit.Event{Actor: models.CurrentUser(r).ID, Workspace: w.ID, Action: "bill.archive", Entity: parseID(r.PathValue("schedule"))}, func(ctx context.Context) error {
		if err := ownSchedule(ctx, w.ID, parseID(r.PathValue("schedule"))); err != nil {
			return err
		}
		return bills.Archive(ctx, w.ID, parseID(r.PathValue("schedule")))
	}), "Payment removed.")
}

// ownSchedule keeps an installment tied to its debt: it only changes from there.
func ownSchedule(ctx context.Context, workspace, id uuid.UUID) error {
	s, err := bills.FindSchedule(ctx, workspace, id)
	if err == nil && s.DebtID != nil {
		err = bills.ErrDebt
	}
	return err
}

func Show(r *web.Request) *web.Response {
	w, err := workspaces.FromRequest(r)
	if err != nil {
		return web.Fail(err)
	}
	o, err := bills.Find(r, w.ID, parseID(r.PathValue("occurrence")))
	if err != nil {
		return web.Fail(err)
	}
	if o.DebtID != nil {
		debt := "/w/" + w.ID.String() + "/debts/" + o.DebtID.String()
		if o.Skipped || o.Remaining.Sign() <= 0 {
			return web.Redirect(debt)
		}
		return web.Redirect(debt + "/payments/create?due=" + o.ID.String())
	}
	payments, err := bills.Payments(r, w.ID, o.ID)
	if err != nil {
		return web.Fail(err)
	}
	candidates, err := bills.Candidates(r, w.ID)
	if err != nil {
		return web.Fail(err)
	}
	accountList, err := accounts.List(r, w.ID)
	if err != nil {
		return web.Fail(err)
	}
	options, err := movements.FormOptions(r, models.CurrentUser(r).ID, w.ID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Bills/Show", inertia.Props{
		"workspace": w, "occurrence": o, "payments": payments, "candidates": candidates, "accounts": accountList,
		"lastUsed": options.LastUsed, "goals": options.Goals, "canManage": w.CanManage(), "today": calendar.Today(r), "requestKey": uuid.New(),
	})
}

func Pay(r *web.Request) *web.Response {
	w, err := workspaces.FromRequest(r)
	if err != nil {
		return web.Fail(err)
	}
	f, err := r.Validate[paymentForm]()
	if err != nil {
		return web.Fail(err)
	}
	err = bills.Pay(r, models.CurrentUser(r).ID, w.ID, parseID(f.Key), parseID(r.PathValue("occurrence")),
		bills.Expense{Amount: f.Amount, AccountID: parseID(f.Account), GoalID: parseID(f.Goal), Date: f.Date}, bills.Settlement{Settles: f.Settles, Applied: f.Applied})
	return respond(r, w, err, "Payment recorded.")
}

func Link(r *web.Request) *web.Response {
	w, err := workspaces.FromRequest(r)
	if err != nil {
		return web.Fail(err)
	}
	f, err := r.Validate[linkForm]()
	if err != nil {
		return web.Fail(err)
	}
	err = audit.Do(r, audit.Event{Actor: models.CurrentUser(r).ID, Workspace: w.ID, Action: "bill.link", Entity: parseID(r.PathValue("occurrence"))}, func(ctx context.Context) error {
		return bills.Link(ctx, w.ID, parseID(r.PathValue("occurrence")), parseID(f.Movement), bills.Settlement{Settles: f.Settles, Applied: f.Applied})
	})
	return respond(r, w, err, "Expense linked.")
}

func Unlink(r *web.Request) *web.Response {
	w, err := workspaces.FromRequest(r)
	if err != nil {
		return web.Fail(err)
	}
	return respond(r, w, audit.Do(r, audit.Event{Actor: models.CurrentUser(r).ID, Workspace: w.ID, Action: "bill.unlink", Entity: parseID(r.PathValue("occurrence"))}, func(ctx context.Context) error {
		return bills.Unlink(ctx, w.ID, parseID(r.PathValue("occurrence")), parseID(r.PathValue("payment")))
	}), "Expense unlinked.")
}

func Skip(r *web.Request) *web.Response {
	w, err := workspaces.ManagedFromRequest(r)
	if err != nil {
		return web.Fail(err)
	}
	return respond(r, w, audit.Do(r, audit.Event{Actor: models.CurrentUser(r).ID, Workspace: w.ID, Action: "bill.skip", Entity: parseID(r.PathValue("occurrence"))}, func(ctx context.Context) error {
		return bills.Skip(ctx, w.ID, parseID(r.PathValue("occurrence")))
	}), "Payment skipped.")
}

func respond(r *web.Request, w workspaces.Workspace, err error, message string) *web.Response {
	for _, e := range []struct {
		err            error
		field, message string
	}{
		{bills.ErrAmount, "amount", "The amount must be greater than zero."},
		{movements.ErrAmount, "amount", "The amount must be greater than zero."},
		{bills.ErrDate, "next_on", "Choose a more recent date."},
		{movements.ErrDate, "date", "Choose today or an earlier date."},
		{movements.ErrAccount, "account", "Choose an account."},
		{bills.ErrCategory, "category", "Choose a category."},
		{bills.ErrConcept, "concept", "Choose one of the details of that category."},
		{movements.ErrCategory, "payment", "Its category is archived. Edit the payment first."},
		{goals.ErrGoal, "goal", "That goal no longer has money set aside here."},
		{bills.ErrApplied, "applied", "That is more than what is left."},
		{bills.ErrSettled, "payment", "This was already paid or skipped."},
		{bills.ErrPaid, "payment", "It already has payments."},
		{bills.ErrMovement, "movement", "Choose one of the expenses."},
		{bills.ErrDebt, "payment", "Pay it from its debt."},
		{bills.ErrConflict, "name", "Reload the page and try again."},
	} {
		if errors.Is(err, e.err) {
			return web.Invalid(e.field, lang.Get(r, e.message))
		}
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", lang.Get(r, message))
	return web.Redirect("/w/" + w.ID.String() + "/bills")
}

func parseID(s string) uuid.UUID {
	id, err := uuid.Parse(s)
	if err != nil {
		return uuid.Nil()
	}
	return id
}

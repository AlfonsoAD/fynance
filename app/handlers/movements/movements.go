package movements

import (
	"errors"
	"net/url"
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
	"app/internal/budgets"
	"app/internal/calendar"
	"app/internal/goals"
	"app/internal/movements"
	"app/internal/workspaces"
	"app/models"
)

const pageSize = 50

type movementForm struct {
	Key      string          `json:"key"`
	Type     string          `json:"type"`
	Amount   numeric.Decimal `json:"amount"`
	Account  string          `json:"account"`
	Category string          `json:"category"`
	Concept  string          `json:"concept"`
	Goal     string          `json:"goal"`
	To       string          `json:"to"`
	Date     date.Date       `json:"date"`
	Memo     string          `json:"memo"`
	Another  bool            `json:"another"`
}

func (f *movementForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Key, rule.Required, rule.UUID),
		rule.Field(&f.Type, rule.Required, rule.In(movements.Expense, movements.Income, movements.Transfer, movements.Refund)),
		rule.Field(&f.Amount, rule.Required, rule.DecimalBetween(0, 2), rule.Between(0, 999999999)),
		rule.Field(&f.Date, rule.Required),
		rule.Field(&f.Memo, rule.Max(200)),
	)
}

func (f *movementForm) input() movements.Input {
	return movements.Input{
		Type: f.Type, Amount: f.Amount, AccountID: parseID(f.Account), CategoryID: parseID(f.Category), ConceptID: parseID(f.Concept), GoalID: parseID(f.Goal), ToID: parseID(f.To),
		Date: f.Date, Memo: f.Memo,
	}
}

type cancelForm struct {
	Key    string `json:"key"`
	Reason string `json:"reason"`
}

func (f *cancelForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Key, rule.Required, rule.UUID), rule.Field(&f.Reason, rule.Max(200)))
}

type filters struct {
	Q         string `json:"q"`
	Direction string `json:"direction"`
	Month     string `json:"month"`
	Account   string `json:"account"`
	Page      int    `json:"page"`
}

func Index(r *web.Request) *web.Response {
	w, err := workspaces.FromRequest(r)
	if err != nil {
		return web.Fail(err)
	}
	f, err := r.Query[filters]()
	if err != nil {
		return web.Fail(err)
	}
	f.Page = min(max(f.Page, 1), 10000)
	list, err := movements.List(r, w.ID, movements.Filter{
		Search: f.Q, Direction: f.Direction, Month: f.Month, Account: parseID(f.Account), Limit: pageSize + 1, Offset: (f.Page - 1) * pageSize,
	})
	if err != nil {
		return web.Fail(err)
	}
	months, err := movements.Months(r, w.ID)
	if err != nil {
		return web.Fail(err)
	}
	accountList, err := accounts.List(r, w.ID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("History", inertia.Props{
		"workspace": w, "movements": list[:min(len(list), pageSize)], "hasMore": len(list) > pageSize,
		"filters": f, "months": months, "accounts": accountList, "today": calendar.Today(r),
	})
}

func Create(r *web.Request) *web.Response {
	w, err := workspaces.FromRequest(r)
	if err != nil {
		return web.Fail(err)
	}
	if id := r.URL.Query().Get("repeat"); id != "" {
		return repeat(r, w, id)
	}
	kind := r.URL.Query().Get("type")
	if !slices.Contains([]string{movements.Income, movements.Transfer, movements.Refund}, kind) {
		kind = movements.Expense
	}
	return renderForm(r, w, kind, nil, nil)
}

// repeat opens a new movement filled in like an earlier one.
func repeat(r *web.Request, w workspaces.Workspace, id string) *web.Response {
	m, err := movements.Find(r, w.ID, parseID(id))
	if err != nil {
		return web.Fail(err)
	}
	if m.Type() == "" {
		return web.Abort(404)
	}
	return renderForm(r, w, m.Type(), nil, &m)
}

func Store(r *web.Request) *web.Response {
	w, err := workspaces.FromRequest(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[movementForm]()
	if err != nil {
		return web.Fail(err)
	}
	id, err := movements.Record(r, models.CurrentUser(r).ID, w.ID, parseID(form.Key), form.input())
	if err != nil {
		return fail(r, err)
	}
	inertia.Flash(r, "recorded", map[string]any{"id": id, "action": "recorded"})
	if form.Another {
		next := url.Values{"type": {form.Type}, "date": {form.Date.String()}}
		return web.Redirect("/w/" + w.ID.String() + "/movements/create?" + next.Encode())
	}
	return web.Redirect("/w/" + w.ID.String())
}

func Show(r *web.Request) *web.Response {
	w, m, err := target(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Movements/Show", inertia.Props{
		"workspace": w, "movement": m, "canChange": canChange(r, w, m) && !m.Canceled, "today": calendar.Today(r), "requestKey": uuid.New(),
	})
}

func Edit(r *web.Request) *web.Response {
	w, m, err := changeable(r)
	if err != nil {
		return web.Fail(err)
	}
	if m.Canceled {
		return web.Redirect("/w/" + w.ID.String() + "/movements/" + m.ID.String())
	}
	return renderForm(r, w, m.Type(), &m, nil)
}

func Update(r *web.Request) *web.Response {
	w, m, err := changeable(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[movementForm]()
	if err != nil {
		return web.Fail(err)
	}
	id, err := movements.Correct(r, models.CurrentUser(r).ID, w.ID, parseID(form.Key), m, form.input())
	if err != nil {
		return fail(r, err)
	}
	inertia.Flash(r, "recorded", map[string]any{"id": id, "action": "corrected"})
	return web.Redirect("/w/" + w.ID.String() + "/movements/" + id.String())
}

func Cancel(r *web.Request) *web.Response {
	w, m, err := changeable(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[cancelForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := movements.Cancel(r, models.CurrentUser(r).ID, w.ID, parseID(form.Key), m, form.Reason); err != nil {
		return fail(r, err)
	}
	inertia.Flash(r, "recorded", map[string]any{"id": m.ID, "action": "canceled"})
	return web.Redirect("/w/" + w.ID.String() + "/movements/" + m.ID.String())
}

func renderForm(r *web.Request, w workspaces.Workspace, kind string, original, repeated *movements.Movement) *web.Response {
	options, err := movements.FormOptions(r, models.CurrentUser(r).ID, w.ID)
	if err != nil {
		return web.Fail(err)
	}
	shortcuts, err := movements.FormShortcuts(r, models.CurrentUser(r).ID, w.ID, kind)
	if err != nil {
		return web.Fail(err)
	}
	left := map[string]numeric.Decimal{}
	if kind == movements.Expense {
		if left, err = budgetLeft(r, w.ID, original); err != nil {
			return web.Fail(err)
		}
	}
	return inertia.Render("Movements/Form", inertia.Props{
		"budgetLeft": left,
		"workspace":  w, "type": kind, "options": options, "shortcuts": shortcuts, "original": original, "repeated": repeated, "today": calendar.Today(r), "requestKey": uuid.New(),
	})
}

// budgetLeft is what each limit of this month has left, without counting the expense being corrected.
func budgetLeft(r *web.Request, workspace uuid.UUID, original *movements.Movement) (map[string]numeric.Decimal, error) {
	today := calendar.Today(r)
	budget, err := budgets.Find(r, workspace, today)
	left := map[string]numeric.Decimal{}
	for _, l := range budget.Lines {
		if l.Remaining == nil {
			continue
		}
		left[l.ID.String()] = *l.Remaining
		if original != nil && original.DebitID == l.ID && calendar.MonthOf(original.OccurredOn) == calendar.MonthOf(today) {
			left[l.ID.String()] = l.Remaining.Add(original.Amount)
		}
	}
	return left, err
}

func target(r *web.Request) (workspaces.Workspace, movements.Movement, error) {
	w, err := workspaces.FromRequest(r)
	if err != nil {
		return w, movements.Movement{}, err
	}
	m, err := movements.Find(r, w.ID, parseID(r.PathValue("movement")))
	return w, m, err
}

func changeable(r *web.Request) (workspaces.Workspace, movements.Movement, error) {
	w, m, err := target(r)
	if err == nil && !canChange(r, w, m) {
		err = web.Errorf(403, "not allowed")
	}
	return w, m, err
}

func canChange(r *web.Request, w workspaces.Workspace, m movements.Movement) bool {
	return m.Type() != "" && (w.CanManage() || m.AuthorID == models.CurrentUser(r).ID)
}

func parseID(s string) uuid.UUID {
	id, err := uuid.Parse(s)
	if err != nil {
		return uuid.Nil()
	}
	return id
}

func fail(r *web.Request, err error) *web.Response {
	for _, e := range []struct {
		err            error
		field, message string
	}{
		{movements.ErrAmount, "amount", "The amount must be greater than zero."},
		{movements.ErrDate, "date", "Choose today or an earlier date."},
		{movements.ErrAccount, "account", "Choose an account."},
		{movements.ErrCategory, "category", "Choose a category."},
		{movements.ErrConcept, "concept", "Choose one of the details of that category."},
		{goals.ErrGoal, "goal", "That goal no longer has money set aside here."},
		{goals.ErrCardPaid, "goal", "You already paid for that purchase, so the refund stays as credit on your card. Choose No."},
		{goals.ErrRefunded, "movement", "This expense has a refund that went back to its goal. Cancel the refund first."},
		{goals.ErrTaken, "movement", "The goal already used that money. Change that other movement first."},
		{movements.ErrSameAccount, "to", "Choose two different accounts."},
		{movements.ErrClosed, "movement", "This movement was already corrected or canceled."},
		{movements.ErrArchived, "movement", "One of its accounts is archived."},
	} {
		if errors.Is(err, e.err) {
			return web.Invalid(e.field, lang.Get(r, e.message))
		}
	}
	return web.Fail(err)
}

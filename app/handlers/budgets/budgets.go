package budgets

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

	"app/internal/audit"
	"app/internal/bills"
	"app/internal/budgets"
	"app/internal/calendar"
	"app/internal/workspaces"
	"app/models"
)

type item struct {
	ID      string          `json:"id"`
	Limit   numeric.Decimal `json:"limit"`
	Details []detail        `json:"details"`
}

type detail struct {
	ID       string          `json:"id"`
	Name     string          `json:"name"`
	Limit    numeric.Decimal `json:"limit"`
	Schedule string          `json:"schedule"`
}

type budgetForm struct {
	Month string `json:"month"`
	Items []item `json:"items"`
}

func (f *budgetForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Month, rule.Required), rule.Field(&f.Items, rule.Max(200)))
}

func Show(r *web.Request) *web.Response {
	w, err := workspaces.FromRequest(r)
	if err != nil {
		return web.Fail(err)
	}
	current := calendar.MonthOf(calendar.Today(r))
	month, err := calendar.ParseMonth(r.URL.Query().Get("month"))
	if err != nil {
		month = current
	}
	budget, err := budgets.Find(r, w.ID, month)
	if err != nil {
		return web.Fail(err)
	}
	scheduled, err := bills.PlannedIn(r, w.ID, calendar.MonthOf(month))
	if err != nil {
		return web.Fail(err)
	}
	editable := budgets.Editable(r, month)
	return inertia.Render("Budget", inertia.Props{
		"workspace": w, "budget": budget, "scheduled": scheduled, "canEdit": w.CanManage() && editable,
		"previousMonth": monthOf(month.AddMonths(-1)), "nextMonth": next(r, month),
	})
}

func Update(r *web.Request) *web.Response {
	w, err := workspaces.ManagedFromRequest(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[budgetForm]()
	if err != nil {
		return web.Fail(err)
	}
	month, err := calendar.ParseMonth(form.Month)
	if err != nil {
		return web.Invalid("month", lang.Get(r, "That month can't be edited."))
	}
	items := make([]budgets.Item, 0, len(form.Items))
	for _, i := range form.Items {
		id, err := uuid.Parse(i.ID)
		if err != nil {
			return web.Invalid("items", lang.Get(r, "Reload the page and try again."))
		}
		entry := budgets.Item{CategoryID: id, Limit: i.Limit}
		for _, d := range i.Details {
			entry.Details = append(entry.Details, budgets.DetailItem{ConceptID: parseID(d.ID), Name: d.Name, Limit: d.Limit, ScheduleID: parseID(d.Schedule)})
		}
		items = append(items, entry)
	}
	err = audit.Do(r, audit.Event{Actor: models.CurrentUser(r).ID, Workspace: w.ID, Action: "budget.save"}, func(ctx context.Context) error {
		return budgets.Save(ctx, models.CurrentUser(r).ID, w.ID, month, items)
	})
	switch {
	case errors.Is(err, budgets.ErrMonth):
		return web.Invalid("month", lang.Get(r, "That month can't be edited."))
	case errors.Is(err, budgets.ErrLimit):
		return web.Invalid("items", lang.Get(r, "Check the amounts: use zero or more, with two decimals at most."))
	case errors.Is(err, budgets.ErrDetail):
		return web.Invalid("items", lang.Get(r, "Give each detail its own name."))
	case errors.Is(err, budgets.ErrCategory):
		return web.Invalid("items", lang.Get(r, "Reload the page and try again."))
	case err != nil:
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", lang.Get(r, "Budget saved."))
	return web.Redirect("/w/" + w.ID.String() + "/budget?month=" + monthOf(month))
}

func next(r *web.Request, month date.Date) any {
	if following := month.AddMonths(1); budgets.Editable(r, following) || following.Before(calendar.Today(r)) {
		return monthOf(following)
	}
	return nil
}

func monthOf(d date.Date) string { return d.String()[:7] }

func parseID(s string) uuid.UUID {
	id, err := uuid.Parse(s)
	if err != nil {
		return uuid.Nil()
	}
	return id
}

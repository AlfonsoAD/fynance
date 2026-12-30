package plan

import (
	"slices"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/internal/bills"
	"app/internal/budgets"
	"app/internal/calendar"
	"app/internal/cards"
	"app/internal/contributions"
	"app/internal/debts"
	"app/internal/goals"
	"app/internal/workspaces"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	w, err := workspaces.FromRequest(r)
	if err != nil {
		return web.Fail(err)
	}
	budget, err := budgets.Find(r, w.ID, calendar.Today(r))
	if err != nil {
		return web.Fail(err)
	}
	if err := bills.Refresh(r, w.ID); err != nil {
		return web.Fail(err)
	}
	due, err := bills.Open(r, w.ID)
	if err != nil {
		return web.Fail(err)
	}
	goalList, err := goals.List(r, w.ID)
	if err != nil {
		return web.Fail(err)
	}
	debtList, err := debts.List(r, w.ID)
	if err != nil {
		return web.Fail(err)
	}
	cardList, err := cards.List(r, w.ID)
	if err != nil {
		return web.Fail(err)
	}
	props := inertia.Props{
		"workspace": w,
		"budget":    map[string]any{"planned": budget.Planned, "remaining": budget.Remaining, "month": budget.Month},
		"due":       due[:min(len(due), 1)],
		"goals":     slices.DeleteFunc(goalList, func(g goals.Goal) bool { return g.Closed }),
		"debts":     slices.DeleteFunc(debtList, func(d debts.Debt) bool { return d.Balance.IsZero() }),
		"cards":     cardList,
		"today":     calendar.Today(r),
	}
	if w.IsFamily() {
		if props["contribution"], err = contributions.StatusOf(r, w.ID, models.CurrentUser(r).ID); err != nil {
			return web.Fail(err)
		}
	}
	return inertia.Render("Plan", props)
}

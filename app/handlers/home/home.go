package home

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/internal/accounts"
	"app/internal/bills"
	"app/internal/budgets"
	"app/internal/calendar"
	"app/internal/cards"
	"app/internal/contributions"
	"app/internal/movements"
	"app/internal/workspaces"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	w, err := workspaces.Current(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/w/" + w.ID.String())
}

func Show(r *web.Request) *web.Response {
	w, err := workspaces.FromRequest(r)
	if err != nil {
		return web.Fail(err)
	}
	list, err := accounts.List(r, w.ID)
	if err != nil {
		return web.Fail(err)
	}
	month, err := movements.Month(r, w.ID)
	if err != nil {
		return web.Fail(err)
	}
	budget, err := budgets.Find(r, w.ID, calendar.Today(r))
	if err != nil {
		return web.Fail(err)
	}
	cardList, err := cards.List(r, w.ID)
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
	recent, err := movements.List(r, w.ID, movements.Filter{Limit: 6})
	if err != nil {
		return web.Fail(err)
	}
	props := inertia.Props{
		"workspace": w, "accounts": list, "available": accounts.Available(list),
		"month": month, "budget": map[string]any{"planned": budget.Planned, "remaining": budget.Remaining, "month": budget.Month}, "recent": recent, "cards": cardList, "due": due[:min(len(due), 1)], "today": calendar.Today(r),
	}
	if w.IsFamily() {
		members, err := workspaces.Members(r, w.ID)
		if err != nil {
			return web.Fail(err)
		}
		props["members"] = members
		status, err := contributionStatus(r, w)
		if err != nil {
			return web.Fail(err)
		}
		props["contribution"] = status
	}
	return inertia.Render("Home", props)
}

func contributionStatus(r *web.Request, w workspaces.Workspace) (*contributions.Status, error) {
	if err := contributions.Refresh(r, w.ID); err != nil {
		return nil, err
	}
	list, err := contributions.Statuses(r, w.ID)
	for i, s := range list {
		if s.UserID == models.CurrentUser(r).ID {
			return &list[i], err
		}
	}
	return nil, err
}

package home

import (
	"slices"
	"uuid"

	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/internal/accounts"
	"app/internal/advice"
	"app/internal/bills"
	"app/internal/budgets"
	"app/internal/calendar"
	"app/internal/cards"
	"app/internal/chores"
	"app/internal/contributions"
	"app/internal/debts"
	"app/internal/goals"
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
	goalList, err := goals.List(r, w.ID)
	if err != nil {
		return web.Fail(err)
	}
	open := []goals.Goal{}
	for _, g := range goalList {
		if !g.Closed && len(open) < 3 {
			open = append(open, g)
		}
	}
	debtList, err := debts.List(r, w.ID)
	if err != nil {
		return web.Fail(err)
	}
	debtList = slices.DeleteFunc(debtList, func(d debts.Debt) bool { return d.Balance.IsZero() })
	reserved, forCards, err := reservedCash(r, w, list)
	if err != nil {
		return web.Fail(err)
	}
	free := accounts.Available(list).Sub(reserved).Sub(forCards)
	tips := []advice.Advice{}
	if len(list) > 0 {
		if tips, err = advice.For(r, w.ID, advice.Situation{Free: free, Cards: cardList, Due: due, Budget: budget}); err != nil {
			return web.Fail(err)
		}
	}
	props := inertia.Props{
		"advice": tips,
		"goals":  open, "debts": debtList, "reserved": reserved, "reservedForCards": forCards, "free": free,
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
		if props["chores"], err = choresToday(r, w); err != nil {
			return web.Fail(err)
		}
	}
	return inertia.Render("Home", props)
}

// reservedCash is how much of the available money is set aside for goals, and how much to pay cards goals bought with.
func reservedCash(r *web.Request, w workspaces.Workspace, list []accounts.Account) (forGoals, forCards numeric.Decimal, err error) {
	forGoals, forCards = numeric.MustParse("0.00"), numeric.MustParse("0.00")
	liquid := func(id uuid.UUID) bool {
		return slices.ContainsFunc(list, func(a accounts.Account) bool { return a.ID == id && a.IsLiquid })
	}
	holdings, err := goals.Holdings(r, w.ID)
	if err != nil {
		return forGoals, forCards, err
	}
	for _, h := range holdings {
		if liquid(h.AccountID) {
			forGoals = forGoals.Add(h.Amount)
		}
	}
	cardHolds, err := goals.CardHolds(r, w.ID)
	for _, h := range cardHolds {
		if liquid(h.AccountID) {
			forCards = forCards.Add(h.Amount)
		}
	}
	return forGoals, forCards, err
}

func choresToday(r *web.Request, w workspaces.Workspace) (chores.Summary, error) {
	me, err := workspaces.MemberOf(r, w.ID, models.CurrentUser(r).ID)
	if err != nil {
		return chores.Summary{}, err
	}
	if err := chores.Refresh(r, w.ID); err != nil {
		return chores.Summary{}, err
	}
	return chores.Today(r, w.ID, me.ID)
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

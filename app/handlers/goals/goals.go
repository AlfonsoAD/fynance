package goals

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
	"app/internal/calendar"
	"app/internal/goals"
	"app/internal/workspaces"
	"app/models"
)

type goalForm struct {
	ID       string          `json:"id"`
	Name     string          `json:"name"`
	Amount   numeric.Decimal `json:"amount"`
	TargetOn *date.Date      `json:"target_on"`
}

func (f *goalForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ID, rule.Required, rule.UUID),
		rule.Field(&f.Name, rule.Required, rule.Max(60)),
		rule.Field(&f.Amount, rule.Required, rule.DecimalBetween(0, 2), rule.Between(0, 999999999)),
	)
}

func (f *goalForm) terms() goals.Terms {
	return goals.Terms{Name: f.Name, Target: f.Amount, TargetOn: f.TargetOn}
}

type shortfall struct {
	Account string          `json:"account"`
	Held    numeric.Decimal `json:"held"`
	Balance numeric.Decimal `json:"balance"`
}

func Index(r *web.Request) *web.Response {
	w, err := workspaces.FromRequest(r)
	if err != nil {
		return web.Fail(err)
	}
	list, err := goals.List(r, w.ID)
	if err != nil {
		return web.Fail(err)
	}
	holdings, err := goals.Holdings(r, w.ID)
	if err != nil {
		return web.Fail(err)
	}
	accountList, err := accounts.List(r, w.ID)
	if err != nil {
		return web.Fail(err)
	}
	elsewhere := []goals.Holding{}
	held := map[uuid.UUID]numeric.Decimal{}
	for _, h := range holdings {
		held[h.AccountID] = held[h.AccountID].Add(h.Amount)
		if h.GoalWorkspaceID != w.ID {
			elsewhere = append(elsewhere, h)
		}
	}
	cardHolds, err := goals.CardHolds(r, w.ID)
	if err != nil {
		return web.Fail(err)
	}
	for _, h := range cardHolds {
		held[h.AccountID] = held[h.AccountID].Add(h.Amount)
	}
	short := []shortfall{}
	for _, a := range accountList {
		if amount := held[a.ID]; amount.Cmp(a.Balance) > 0 && amount.Sign() > 0 {
			short = append(short, shortfall{a.Name, amount, a.Balance})
		}
	}
	return inertia.Render("Goals/Index", inertia.Props{
		"workspace": w, "goals": list, "elsewhere": elsewhere, "short": short, "cardHolds": cardHolds, "canManage": w.CanManage(), "today": calendar.Today(r),
	})
}

func Create(r *web.Request) *web.Response {
	return form(r, nil)
}

func Edit(r *web.Request) *web.Response {
	w, err := workspaces.ManagedFromRequest(r)
	if err != nil {
		return web.Fail(err)
	}
	g, err := goals.Find(r, w.ID, goalID(r))
	if err != nil {
		return web.Fail(err)
	}
	if g.Closed {
		return web.Redirect(path(w, g.ID))
	}
	return form(r, &g)
}

func form(r *web.Request, g *goals.Goal) *web.Response {
	w, err := workspaces.ManagedFromRequest(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Goals/Form", inertia.Props{"workspace": w, "goal": g, "today": calendar.Today(r), "newId": uuid.New()})
}

func Store(r *web.Request) *web.Response {
	w, err := workspaces.ManagedFromRequest(r)
	if err != nil {
		return web.Fail(err)
	}
	f, err := r.Validate[goalForm]()
	if err != nil {
		return web.Fail(err)
	}
	id, err := uuid.Parse(f.ID)
	if err != nil {
		return web.Fail(err)
	}
	return respond(r, w, id, goals.Create(r, models.CurrentUser(r).ID, w.ID, id, f.terms()), "Goal saved.")
}

func Update(r *web.Request) *web.Response {
	w, err := workspaces.ManagedFromRequest(r)
	if err != nil {
		return web.Fail(err)
	}
	f, err := r.Validate[goalForm]()
	if err != nil {
		return web.Fail(err)
	}
	id := goalID(r)
	return respond(r, w, id, audit.Do(r, audit.Event{Actor: models.CurrentUser(r).ID, Workspace: w.ID, Action: "goal.update", Entity: id}, func(ctx context.Context) error {
		return goals.Update(ctx, w.ID, id, f.terms())
	}), "Goal saved.")
}

func Destroy(r *web.Request) *web.Response {
	w, err := workspaces.ManagedFromRequest(r)
	if err != nil {
		return web.Fail(err)
	}
	id := goalID(r)
	return respond(r, w, id, audit.Do(r, audit.Event{Actor: models.CurrentUser(r).ID, Workspace: w.ID, Action: "goal.close", Entity: id}, func(ctx context.Context) error {
		return goals.Close(ctx, w.ID, id)
	}), "Goal closed.")
}

func Show(r *web.Request) *web.Response {
	w, err := workspaces.FromRequest(r)
	if err != nil {
		return web.Fail(err)
	}
	g, err := goals.Find(r, w.ID, goalID(r))
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	shares, err := goals.Shares(r, w.ID, g.ID)
	if err != nil {
		return web.Fail(err)
	}
	entries, err := goals.Entries(r, user.ID, w.ID, g.ID)
	if err != nil {
		return web.Fail(err)
	}
	personal, err := workspaces.Personal(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	mine, err := heldIn(r, personal.ID, g.ID)
	if err != nil {
		return web.Fail(err)
	}
	fund := numeric.MustParse("0.00")
	if w.IsFamily() {
		if fund, err = heldIn(r, w.ID, g.ID); err != nil {
			return web.Fail(err)
		}
	}
	return inertia.Render("Goals/Show", inertia.Props{
		"workspace": w, "goal": g, "shares": shares, "entries": entries, "mine": mine, "fund": fund, "personalId": personal.ID,
		"canManage": w.CanManage(), "today": calendar.Today(r),
	})
}

func heldIn(r *web.Request, workspace, goal uuid.UUID) (numeric.Decimal, error) {
	total := numeric.MustParse("0.00")
	holdings, err := goals.Holdings(r, workspace)
	for _, h := range holdings {
		if h.GoalID == goal {
			total = total.Add(h.Amount)
		}
	}
	return total, err
}

func goalID(r *web.Request) uuid.UUID {
	id, err := uuid.Parse(r.PathValue("goal"))
	if err != nil {
		return uuid.Nil()
	}
	return id
}

func path(w workspaces.Workspace, goal uuid.UUID) string {
	return "/w/" + w.ID.String() + "/goals/" + goal.String()
}

func respond(r *web.Request, w workspaces.Workspace, id uuid.UUID, err error, message string) *web.Response {
	switch {
	case errors.Is(err, goals.ErrAmount):
		return web.Invalid("amount", lang.Get(r, "The amount must be greater than zero."))
	case errors.Is(err, goals.ErrDate):
		return web.Invalid("target_on", lang.Get(r, "Choose a date after today."))
	case errors.Is(err, goals.ErrConflict):
		return web.Invalid("name", lang.Get(r, "Reload the page and try again."))
	case errors.Is(err, goals.ErrClosed):
		return web.Invalid("goal", lang.Get(r, "This goal is already closed."))
	case err != nil:
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", lang.Get(r, message))
	return web.Redirect(path(w, id))
}

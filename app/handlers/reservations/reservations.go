// Package reservations sets money aside for a goal and frees it.
package reservations

import (
	"errors"
	"uuid"

	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/internal/accounts"
	"app/internal/goals"
	"app/internal/workspaces"
	"app/models"
)

type reservationForm struct {
	Key     string          `json:"key"`
	Kind    string          `json:"kind"`
	Amount  numeric.Decimal `json:"amount"`
	Account string          `json:"account"`
}

func (f *reservationForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Key, rule.Required, rule.UUID),
		rule.Field(&f.Kind, rule.Required, rule.In(goals.Reserve, goals.Release)),
		rule.Field(&f.Amount, rule.Required, rule.DecimalBetween(0, 2), rule.Between(0, 999999999)),
	)
}

// source is an account this person may use for the goal: their own, or the household's if they manage it.
type source struct {
	ID          uuid.UUID       `json:"id"`
	Name        string          `json:"name"`
	Household   bool            `json:"household"`
	Free        numeric.Decimal `json:"free"`
	Held        numeric.Decimal `json:"held"`
	WorkspaceID uuid.UUID       `json:"-"`
}

func Create(r *web.Request) *web.Response {
	w, goal, err := target(r)
	if err != nil {
		return web.Fail(err)
	}
	if goal.Closed {
		return web.Redirect("/w/" + w.ID.String() + "/goals/" + goal.ID.String())
	}
	list, err := sources(r, w, goal.ID)
	if err != nil {
		return web.Fail(err)
	}
	kind := goals.Reserve
	if r.URL.Query().Get("release") == "1" {
		kind = goals.Release
	}
	personal, err := workspaces.Personal(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Goals/Reserve", inertia.Props{
		"workspace": w, "goal": goal, "kind": kind, "sources": list, "personalId": personal.ID, "requestKey": uuid.New(),
	})
}

func Store(r *web.Request) *web.Response {
	w, goal, err := target(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[reservationForm]()
	if err != nil {
		return web.Fail(err)
	}
	list, err := sources(r, w, goal.ID)
	if err != nil {
		return web.Fail(err)
	}
	key, err := uuid.Parse(form.Key)
	if err != nil {
		return web.Fail(err)
	}
	change := goals.Change{ID: key, Kind: form.Kind, Amount: form.Amount}
	for _, s := range list {
		if s.ID.String() == form.Account {
			change.AccountID, change.AccountWorkspaceID = s.ID, s.WorkspaceID
		}
	}
	err = goals.ErrAccount
	if change.AccountID != uuid.Nil() {
		err = goals.Apply(r, models.CurrentUser(r).ID, w.ID, goal.ID, change)
	}
	for _, e := range []struct {
		err            error
		field, message string
	}{
		{goals.ErrAmount, "amount", "The amount must be greater than zero."},
		{goals.ErrFree, "amount", "There isn't that much free money in that account."},
		{goals.ErrHeld, "amount", "There isn't that much set aside in that account."},
		{goals.ErrAccount, "account", "Choose an account."},
		{goals.ErrClosed, "account", "This goal is already closed."},
		{goals.ErrConflict, "account", "Reload the page and try again."},
	} {
		if errors.Is(err, e.err) {
			return web.Invalid(e.field, lang.Get(r, e.message))
		}
	}
	if err != nil {
		return web.Fail(err)
	}
	message := "Money set aside."
	if form.Kind == goals.Release {
		message = "That money is free again."
	}
	inertia.Flash(r, "toast", lang.Get(r, message))
	return web.Redirect("/w/" + w.ID.String() + "/goals/" + goal.ID.String())
}

func target(r *web.Request) (workspaces.Workspace, goals.Goal, error) {
	w, err := workspaces.FromRequest(r)
	if err != nil {
		return w, goals.Goal{}, err
	}
	id, err := uuid.Parse(r.PathValue("goal"))
	if err != nil {
		return w, goals.Goal{}, web.Errorf(404, "goal not found")
	}
	g, err := goals.Find(r, w.ID, id)
	return w, g, err
}

func sources(r *web.Request, w workspaces.Workspace, goal uuid.UUID) ([]source, error) {
	allowed := []workspaces.Workspace{w}
	if w.IsFamily() {
		personal, err := workspaces.Personal(r, models.CurrentUser(r).ID)
		if err != nil {
			return nil, err
		}
		allowed = []workspaces.Workspace{personal}
		if w.CanManage() {
			allowed = append(allowed, w)
		}
	}
	list := []source{}
	for _, space := range allowed {
		found, err := accounts.List(r, space.ID)
		if err != nil {
			return nil, err
		}
		holdings, err := goals.Holdings(r, space.ID)
		if err != nil {
			return nil, err
		}
		cardHolds, err := goals.CardHolds(r, space.ID)
		if err != nil {
			return nil, err
		}
		for _, a := range found {
			if a.Subtype == "credit" || a.Subtype == "debt" {
				continue
			}
			s := source{ID: a.ID, Name: a.Name, Household: space.IsFamily(), Free: a.Balance, Held: numeric.MustParse("0.00"), WorkspaceID: space.ID}
			for _, h := range holdings {
				if h.AccountID != a.ID {
					continue
				}
				s.Free = s.Free.Sub(h.Amount)
				if h.GoalID == goal {
					s.Held = s.Held.Add(h.Amount)
				}
			}
			for _, h := range cardHolds {
				if h.AccountID == a.ID {
					s.Free = s.Free.Sub(h.Amount)
				}
			}
			list = append(list, s)
		}
	}
	return list, nil
}

package agreements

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
	"app/internal/calendar"
	"app/internal/contributions"
	"app/internal/workspaces"
	"app/models"
)

type share struct {
	Member string          `json:"member"`
	Amount numeric.Decimal `json:"amount"`
	Weight int64           `json:"weight"`
}

type agreementForm struct {
	Method    string          `json:"method"`
	Frequency string          `json:"frequency"`
	StartsOn  date.Date       `json:"starts_on"`
	Total     numeric.Decimal `json:"total"`
	Shares    []share         `json:"shares"`
}

func (f *agreementForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Method, rule.Required, rule.In("equal", "fixed", "weighted")),
		rule.Field(&f.Frequency, rule.Required, rule.In("weekly", "semimonthly", "monthly")),
		rule.Field(&f.StartsOn, rule.Required),
		rule.Field(&f.Total, rule.DecimalBetween(0, 2), rule.Between(0, 999999999)),
		rule.Field(&f.Shares, rule.Required, rule.Max(50)),
	)
}

func Edit(r *web.Request) *web.Response {
	w, err := managedFamily(r)
	if err != nil {
		return web.Fail(err)
	}
	members, err := workspaces.Members(r, w.ID)
	if err != nil {
		return web.Fail(err)
	}
	plan, err := contributions.ActivePlan(r, w.ID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Agreements/Edit", inertia.Props{"workspace": w, "members": members, "plan": plan, "today": calendar.Today(r)})
}

func Update(r *web.Request) *web.Response {
	w, err := managedFamily(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[agreementForm]()
	if err != nil {
		return web.Fail(err)
	}
	a := contributions.Agreement{Method: form.Method, Frequency: form.Frequency, StartsOn: form.StartsOn, Total: form.Total}
	for _, s := range form.Shares {
		id, err := uuid.Parse(s.Member)
		if err != nil {
			return web.Invalid("shares", lang.Get(r, "Reload the page and try again."))
		}
		entry := contributions.Share{MemberID: id, Amount: s.Amount}
		if form.Method == "weighted" {
			entry.Weight = &s.Weight
		}
		a.Shares = append(a.Shares, entry)
	}
	err = audit.Do(r, audit.Event{Actor: models.CurrentUser(r).ID, Workspace: w.ID, Action: "agreement.save"}, func(ctx context.Context) error {
		return contributions.Agree(ctx, models.CurrentUser(r).ID, w.ID, a)
	})
	switch {
	case errors.Is(err, contributions.ErrDate):
		return web.Invalid("starts_on", lang.Get(r, "Choose a date from today on."))
	case errors.Is(err, contributions.ErrShares):
		return web.Invalid("shares", lang.Get(r, "Check the amounts of the agreement."))
	case errors.Is(err, contributions.ErrMember):
		return web.Invalid("shares", lang.Get(r, "Reload the page and try again."))
	case err != nil:
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", lang.Get(r, "Agreement saved."))
	return web.Redirect("/w/" + w.ID.String() + "/contributions")
}

func Destroy(r *web.Request) *web.Response {
	w, err := managedFamily(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := audit.Do(r, audit.Event{Actor: models.CurrentUser(r).ID, Workspace: w.ID, Action: "agreement.end"}, func(ctx context.Context) error {
		return contributions.End(ctx, w.ID)
	}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", lang.Get(r, "Agreement ended."))
	return web.Redirect("/w/" + w.ID.String() + "/contributions")
}

func managedFamily(r *web.Request) (workspaces.Workspace, error) {
	w, err := workspaces.FamilyFromRequest(r)
	if err == nil && !w.CanManage() {
		return w, web.Errorf(403, "not allowed")
	}
	return w, err
}

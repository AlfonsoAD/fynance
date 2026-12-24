package contributions

import (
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
	"app/internal/calendar"
	"app/internal/contributions"
	"app/internal/workspaces"
	"app/models"
)

type giftForm struct {
	Key      string          `json:"key"`
	Received bool            `json:"received"`
	Member   string          `json:"member"`
	Amount   numeric.Decimal `json:"amount"`
	Account  string          `json:"account"`
	Fund     string          `json:"fund"`
	Date     date.Date       `json:"date"`
	Memo     string          `json:"memo"`
}

func (f *giftForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Key, rule.Required, rule.UUID),
		rule.Field(&f.Amount, rule.Required, rule.DecimalBetween(0, 2), rule.Between(0, 999999999)),
		rule.Field(&f.Date, rule.Required),
		rule.Field(&f.Memo, rule.Max(200)),
	)
}

type cancelForm struct {
	Key    string `json:"key"`
	Reason string `json:"reason"`
}

func (f *cancelForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Key, rule.Required, rule.UUID), rule.Field(&f.Reason, rule.Max(200)))
}

func Index(r *web.Request) *web.Response {
	w, err := workspaces.FamilyFromRequest(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := contributions.Refresh(r, w.ID); err != nil {
		return web.Fail(err)
	}
	statuses, err := contributions.Statuses(r, w.ID)
	if err != nil {
		return web.Fail(err)
	}
	recent, err := contributions.Recent(r, models.CurrentUser(r).ID, w.CanManage(), w.ID, 50)
	if err != nil {
		return web.Fail(err)
	}
	plan, err := contributions.ActivePlan(r, w.ID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Contributions/Index", inertia.Props{
		"workspace": w, "statuses": statuses, "recent": recent, "plan": plan, "canManage": w.CanManage(),
		"today": calendar.Today(r), "requestKey": uuid.New(),
	})
}

func Create(r *web.Request) *web.Response {
	w, err := workspaces.FamilyFromRequest(r)
	if err != nil {
		return web.Fail(err)
	}
	received := r.URL.Query().Get("received") == "1"
	if received && !w.CanManage() {
		return web.Fail(web.Errorf(403, "not allowed"))
	}
	funds, err := accounts.List(r, w.ID)
	if err != nil {
		return web.Fail(err)
	}
	props := inertia.Props{
		"workspace": w, "received": received, "funds": funds, "today": calendar.Today(r), "requestKey": uuid.New(),
	}
	if received {
		if props["members"], err = workspaces.Members(r, w.ID); err != nil {
			return web.Fail(err)
		}
		return inertia.Render("Contributions/Form", props)
	}
	personal, err := workspaces.Personal(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}
	if props["accounts"], err = accounts.List(r, personal.ID); err != nil {
		return web.Fail(err)
	}
	props["personalId"] = personal.ID
	return inertia.Render("Contributions/Form", props)
}

func Store(r *web.Request) *web.Response {
	w, err := workspaces.FamilyFromRequest(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[giftForm]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	gift := contributions.Gift{Amount: form.Amount, FundID: parseID(form.Fund), Date: form.Date, Memo: form.Memo}
	if form.Received {
		if !w.CanManage() {
			return web.Fail(web.Errorf(403, "not allowed"))
		}
		gift.MemberID = parseID(form.Member)
	} else {
		personal, err := workspaces.Personal(r, user.ID)
		if err != nil {
			return web.Fail(err)
		}
		member, err := workspaces.MemberOf(r, w.ID, user.ID)
		if err != nil {
			return web.Fail(err)
		}
		gift.MemberID = member.ID
		gift.Origin = &contributions.Origin{WorkspaceID: personal.ID, AccountID: parseID(form.Account)}
	}
	if _, err := contributions.Give(r, user.ID, w.ID, parseID(form.Key), gift); err != nil {
		return fail(r, err)
	}
	inertia.Flash(r, "toast", lang.Get(r, "Contribution recorded."))
	return web.Redirect("/w/" + w.ID.String() + "/contributions")
}

func Cancel(r *web.Request) *web.Response {
	w, err := workspaces.FamilyFromRequest(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[cancelForm]()
	if err != nil {
		return web.Fail(err)
	}
	err = contributions.Cancel(r, models.CurrentUser(r).ID, w.CanManage(), w.ID, parseID(form.Key), parseID(r.PathValue("contribution")), form.Reason)
	if err != nil {
		return fail(r, err)
	}
	inertia.Flash(r, "toast", lang.Get(r, "Contribution canceled."))
	return web.Redirect("/w/" + w.ID.String() + "/contributions")
}

func fail(r *web.Request, err error) *web.Response {
	for _, e := range []struct {
		err            error
		field, message string
	}{
		{contributions.ErrAmount, "amount", "The amount must be greater than zero."},
		{contributions.ErrDate, "date", "Choose today or an earlier date."},
		{contributions.ErrAccount, "account", "Choose an account."},
		{contributions.ErrMember, "member", "Choose who gave it."},
		{contributions.ErrClosed, "contribution", "This contribution was already canceled."},
		{contributions.ErrOwner, "contribution", "Only the person who gave it can cancel it."},
	} {
		if errors.Is(err, e.err) {
			return web.Invalid(e.field, lang.Get(r, e.message))
		}
	}
	return web.Fail(err)
}

func parseID(s string) uuid.UUID {
	id, err := uuid.Parse(s)
	if err != nil {
		return uuid.Nil()
	}
	return id
}

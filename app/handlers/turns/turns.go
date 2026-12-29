package turns

import (
	"errors"
	"uuid"

	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/internal/calendar"
	"app/internal/chores"
	"app/internal/workspaces"
	"app/models"
)

type statusForm struct {
	Status string `json:"status"`
	From   string `json:"from"`
}

func (f *statusForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Status, rule.Required, rule.In(chores.Done, chores.Skipped, chores.Open)))
}

func Show(r *web.Request) *web.Response {
	w, me, id, err := Target(r)
	if err != nil {
		return web.Fail(err)
	}
	t, err := chores.FindTurn(r, w.ID, id)
	if err != nil {
		return web.Fail(err)
	}
	members, err := workspaces.Members(r, w.ID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Chores/Turn", inertia.Props{
		"workspace": w, "me": me.ID, "turn": t, "members": members, "canManage": w.CanManage(), "today": calendar.Today(r),
	})
}

func Update(r *web.Request) *web.Response {
	w, me, id, err := Target(r)
	if err != nil {
		return web.Fail(err)
	}
	f, err := r.Validate[statusForm]()
	if err != nil {
		return web.Fail(err)
	}
	messages := map[string]string{chores.Done: "Chore done.", chores.Skipped: "Turn skipped.", chores.Open: "The turn is pending again."}
	err = chores.SetStatus(r, w.ID, id, me, f.Status)
	response := Respond(r, w, err, messages[f.Status])
	if err == nil && f.From == "home" {
		return web.Redirect("/w/" + w.ID.String())
	}
	return response
}

// Target finds the household, the person acting, and the turn in the URL.
func Target(r *web.Request) (workspaces.Workspace, workspaces.Member, uuid.UUID, error) {
	id, err := uuid.Parse(r.PathValue("turn"))
	if err != nil {
		return workspaces.Workspace{}, workspaces.Member{}, id, web.Errorf(404, "turn not found")
	}
	w, err := workspaces.FamilyFromRequest(r)
	if err != nil {
		return w, workspaces.Member{}, id, err
	}
	me, err := workspaces.MemberOf(r, w.ID, models.CurrentUser(r).ID)
	return w, me, id, err
}

func Respond(r *web.Request, w workspaces.Workspace, err error, message string) *web.Response {
	switch {
	case errors.Is(err, chores.ErrForbidden):
		return web.Fail(web.Errorf(403, "not allowed"))
	case errors.Is(err, chores.ErrSettled):
		return web.Invalid("turn", lang.Get(r, "Someone already did or skipped it."))
	case errors.Is(err, chores.ErrNotAsked):
		return web.Invalid("turn", lang.Get(r, "They no longer need you to take it."))
	case errors.Is(err, chores.ErrMember):
		return web.Invalid("member", lang.Get(r, "Choose someone else from the household."))
	case err != nil:
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", lang.Get(r, message))
	return web.Redirect("/w/" + w.ID.String() + "/chores")
}

package invitations

import (
	"errors"
	"uuid"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/internal/audit"
	"app/internal/workspaces"
	"app/models"
)

type register struct {
	Name     string `json:"name"`
	Password string `json:"password"`
}

func (f *register) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(60)),
		rule.Field(&f.Password, rule.Required, rule.Min(10), hash.Password),
	)
}

func Show(r *web.Request) *web.Response {
	inv, err := workspaces.FindInvitation(r, r.PathValue("token"))
	if errors.Is(err, workspaces.ErrInvitationInvalid) {
		return inertia.Render("Invitations/Show", inertia.Props{"invitation": nil})
	}
	if err != nil {
		return web.Fail(err)
	}
	registered, err := db.SelectOne[bool](r, `select exists (select 1 from users where email = ?)`, inv.Email)
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	if user == nil && registered {
		r.Session().Put("invitation_token", r.PathValue("token"))
		inertia.Flash(r, "toast", lang.Get(r, "Log in to accept the invitation."))
		return web.Redirect("/login")
	}
	return inertia.Render("Invitations/Show", inertia.Props{
		"invitation": inv, "token": r.PathValue("token"), "wrongAccount": user != nil && user.Email != inv.Email,
	})
}

func Store(r *web.Request) *web.Response {
	token := r.PathValue("token")
	if user := models.CurrentUser(r); user != nil {
		id, err := workspaces.AcceptInvitation(r, token, *user)
		if err != nil {
			return fail(r, err)
		}
		if err := joined(r, user.ID, id); err != nil {
			return web.Fail(err)
		}
		return web.Redirect("/w/" + id.String())
	}
	form, err := r.Validate[register]()
	if err != nil {
		return web.Fail(err)
	}
	user, id, err := workspaces.RegisterInvited(r, token, form.Name, form.Password)
	if err != nil {
		return fail(r, err)
	}
	if err := joined(r, user.ID, id); err != nil {
		return web.Fail(err)
	}
	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/w/" + id.String())
}

func joined(r *web.Request, user int64, workspace uuid.UUID) error {
	return audit.Record(r, audit.Event{Actor: user, Workspace: workspace, Action: "member.join"})
}

func fail(r *web.Request, err error) *web.Response {
	switch {
	case errors.Is(err, workspaces.ErrInvitationInvalid):
		return web.Invalid("invitation", lang.Get(r, "This invitation is no longer valid."))
	case errors.Is(err, workspaces.ErrAlreadyInFamily):
		return web.Invalid("invitation", lang.Get(r, "You already belong to a family."))
	case db.FailureOf(err) == db.UniqueViolation:
		return web.Invalid("invitation", lang.Get(r, "Log in to accept the invitation."))
	}
	return web.Fail(err)
}

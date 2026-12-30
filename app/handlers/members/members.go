package members

import (
	"context"
	"errors"
	"uuid"

	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/internal/audit"
	"app/internal/workspaces"
	"app/models"
)

type invite struct {
	Email string `json:"email" transform:"lowercase"`
	Role  string `json:"role"`
}

func (f *invite) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Role, rule.Required, rule.In("member", "admin")),
	)
}

func Index(r *web.Request) *web.Response {
	w, err := family(r, workspaces.FromRequest)
	if err != nil {
		return web.Fail(err)
	}
	members, err := workspaces.Members(r, w.ID)
	if err != nil {
		return web.Fail(err)
	}
	invitations := []workspaces.Invitation{}
	if w.CanManage() {
		if invitations, err = workspaces.PendingInvitations(r, w.ID); err != nil {
			return web.Fail(err)
		}
	}
	return inertia.Render("Members/Index", inertia.Props{
		"workspace": w, "members": members, "invitations": invitations, "canManage": w.CanManage(),
	})
}

func Destroy(r *web.Request) *web.Response {
	w, err := family(r, workspaces.ManagedFromRequest)
	if err != nil {
		return web.Fail(err)
	}
	id, err := uuid.Parse(r.PathValue("member"))
	if err != nil {
		return web.Abort(404)
	}
	if err := audit.Do(r, audit.Event{Actor: models.CurrentUser(r).ID, Workspace: w.ID, Action: "member.remove", Entity: id}, func(ctx context.Context) error {
		return workspaces.RemoveMember(ctx, w.ID, id)
	}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", lang.Get(r, "Member removed."))
	if _, err := workspaces.Find(r, models.CurrentUser(r).ID, w.ID); err != nil {
		return web.Redirect("/")
	}
	return web.Redirect("/w/" + w.ID.String() + "/members")
}

func Invite(r *web.Request) *web.Response {
	w, err := family(r, workspaces.ManagedFromRequest)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[invite]()
	if err != nil {
		return web.Fail(err)
	}
	var token string
	err = audit.Do(r, audit.Event{Actor: models.CurrentUser(r).ID, Workspace: w.ID, Action: "invitation.create"}, func(ctx context.Context) (err error) {
		token, err = workspaces.Invite(ctx, w.ID, models.CurrentUser(r).ID, form.Email, form.Role)
		return err
	})
	if errors.Is(err, workspaces.ErrAlreadyMember) {
		return web.Invalid("email", lang.Get(r, "That person is already in the household."))
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "invitationUrl", config.From(r).App.URL+"/invitations/"+token)
	return web.Back()
}

func RevokeInvitation(r *web.Request) *web.Response {
	w, err := family(r, workspaces.ManagedFromRequest)
	if err != nil {
		return web.Fail(err)
	}
	id, err := uuid.Parse(r.PathValue("invitation"))
	if err != nil {
		return web.Abort(404)
	}
	if err := audit.Do(r, audit.Event{Actor: models.CurrentUser(r).ID, Workspace: w.ID, Action: "invitation.revoke", Entity: id}, func(ctx context.Context) error {
		return workspaces.RevokeInvitation(ctx, w.ID, id)
	}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", lang.Get(r, "Invitation canceled."))
	return web.Back()
}

func family(r *web.Request, load func(*web.Request) (workspaces.Workspace, error)) (workspaces.Workspace, error) {
	w, err := load(r)
	if err == nil && !w.IsFamily() {
		return w, web.Errorf(404, "not a family workspace")
	}
	return w, err
}

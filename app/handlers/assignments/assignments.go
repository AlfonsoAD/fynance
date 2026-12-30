// Package assignments changes who takes a turn of a chore.
package assignments

import (
	"context"
	"uuid"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/turns"
	"app/internal/chores"
	"app/internal/reminders"
)

type assignmentForm struct {
	Member string `json:"member"`
}

func (f *assignmentForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Member, rule.Required, rule.UUID))
}

func Store(r *web.Request) *web.Response {
	w, me, id, err := turns.Target(r)
	if err != nil {
		return web.Fail(err)
	}
	f, err := r.Validate[assignmentForm]()
	if err != nil {
		return web.Fail(err)
	}
	member, err := uuid.Parse(f.Member)
	if err != nil {
		return web.Fail(err)
	}
	err = chores.Assign(r, w.ID, id, me, member)
	if err == nil {
		r.Background(func(ctx context.Context) error { return reminders.Asked(ctx, w.ID, id, member) })
	}
	return turns.Respond(r, w, err, "Turn updated.")
}

func Update(r *web.Request) *web.Response {
	w, me, id, err := turns.Target(r)
	if err != nil {
		return web.Fail(err)
	}
	return turns.Respond(r, w, chores.Accept(r, w.ID, id, me), "It's your turn now.")
}

func Destroy(r *web.Request) *web.Response {
	w, me, id, err := turns.Target(r)
	if err != nil {
		return web.Fail(err)
	}
	return turns.Respond(r, w, chores.Dismiss(r, w.ID, id, me), "Turn updated.")
}

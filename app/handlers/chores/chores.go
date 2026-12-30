package chores

import (
	"context"
	"errors"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/internal/audit"
	"app/internal/calendar"
	"app/internal/chores"
	"app/internal/workspaces"
	"app/models"
)

type choreForm struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Effort     int64     `json:"effort"`
	Frequency  string    `json:"frequency"`
	Days       []int64   `json:"days"`
	StartsOn   date.Date `json:"starts_on"`
	Assignment string    `json:"assignment"`
	Members    []string  `json:"members"`
}

func (f *choreForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ID, rule.Required, rule.UUID),
		rule.Field(&f.Name, rule.Required, rule.Max(60)),
		rule.Field(&f.Effort, rule.Required, rule.Between(1, 3)),
		rule.Field(&f.Frequency, rule.Required, rule.In("daily", "weekdays", "weekly", "biweekly", "monthly")),
		rule.Field(&f.Days, rule.Max(7)),
		rule.Field(&f.StartsOn, rule.Required),
		rule.Field(&f.Assignment, rule.Required, rule.In(chores.Fixed, chores.Rotation, chores.Anyone)),
		rule.Field(&f.Members, rule.Max(50)),
	)
}

func (f *choreForm) terms() chores.Terms {
	t := chores.Terms{Name: f.Name, Effort: f.Effort, Frequency: f.Frequency, Days: f.Days, StartsOn: f.StartsOn, Assignment: f.Assignment, Members: []uuid.UUID{}}
	for _, m := range f.Members {
		t.Members = append(t.Members, parseID(m))
	}
	return t
}

func Index(r *web.Request) *web.Response {
	w, err := workspaces.FamilyFromRequest(r)
	if err != nil {
		return web.Fail(err)
	}
	me, err := workspaces.MemberOf(r, w.ID, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}
	if err := chores.Refresh(r, w.ID); err != nil {
		return web.Fail(err)
	}
	list, err := chores.List(r, w.ID)
	if err != nil {
		return web.Fail(err)
	}
	pending, err := chores.Pending(r, w.ID)
	if err != nil {
		return web.Fail(err)
	}
	members, err := workspaces.Members(r, w.ID)
	if err != nil {
		return web.Fail(err)
	}
	shown := weekFrom(r)
	turns, err := chores.Week(r, w.ID, shown.From)
	if err != nil {
		return web.Fail(err)
	}
	balance, err := chores.Balance(r, w.ID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Chores/Index", inertia.Props{
		"workspace": w, "me": me.ID, "chores": list, "pending": pending, "week": shown, "turns": turns, "members": members, "balance": balance, "balanceDays": chores.BalanceDays,
		"canManage": w.CanManage(), "today": calendar.Today(r),
	})
}

type week struct {
	From     date.Date  `json:"from"`
	Previous *date.Date `json:"previous"`
	Next     *date.Date `json:"next"`
}

const pastWeeks = 4

// weekFrom reads the Monday to show. Turns are only written two weeks ahead, so next week is the last full one.
func weekFrom(r *web.Request) week {
	current := mondayOf(calendar.Today(r))
	first, last := current.AddDays(-7*pastWeeks), current.AddDays(7)
	shown := week{From: current}
	if day, err := date.Parse(r.URL.Query().Get("week")); err == nil {
		shown.From = mondayOf(day)
	}
	if shown.From.Before(first) {
		shown.From = first
	}
	if shown.From.After(last) {
		shown.From = last
	}
	if previous := shown.From.AddDays(-7); !previous.Before(first) {
		shown.Previous = &previous
	}
	if next := shown.From.AddDays(7); !next.After(last) {
		shown.Next = &next
	}
	return shown
}

func mondayOf(d date.Date) date.Date {
	return d.AddDays(-(int(d.Weekday()) + 6) % 7)
}

func Create(r *web.Request) *web.Response {
	w, err := managedFamily(r)
	if err != nil {
		return web.Fail(err)
	}
	return form(r, w, nil)
}

func Edit(r *web.Request) *web.Response {
	w, err := managedFamily(r)
	if err != nil {
		return web.Fail(err)
	}
	c, err := chores.Find(r, w.ID, choreID(r))
	if err != nil {
		return web.Fail(err)
	}
	return form(r, w, &c)
}

func form(r *web.Request, w workspaces.Workspace, c *chores.Chore) *web.Response {
	members, err := workspaces.Members(r, w.ID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Chores/Form", inertia.Props{"workspace": w, "chore": c, "members": members, "today": calendar.Today(r), "newId": uuid.New()})
}

func Store(r *web.Request) *web.Response {
	w, err := managedFamily(r)
	if err != nil {
		return web.Fail(err)
	}
	f, err := r.Validate[choreForm]()
	if err != nil {
		return web.Fail(err)
	}
	return respond(r, w, chores.Create(r, models.CurrentUser(r).ID, w.ID, parseID(f.ID), f.terms()), "Chore saved.")
}

func Update(r *web.Request) *web.Response {
	w, err := managedFamily(r)
	if err != nil {
		return web.Fail(err)
	}
	f, err := r.Validate[choreForm]()
	if err != nil {
		return web.Fail(err)
	}
	id := choreID(r)
	return respond(r, w, audit.Do(r, audit.Event{Actor: models.CurrentUser(r).ID, Workspace: w.ID, Action: "chore.update", Entity: id}, func(ctx context.Context) error {
		return chores.Update(ctx, w.ID, id, f.terms())
	}), "Chore saved.")
}

func Destroy(r *web.Request) *web.Response {
	w, err := managedFamily(r)
	if err != nil {
		return web.Fail(err)
	}
	id := choreID(r)
	return respond(r, w, audit.Do(r, audit.Event{Actor: models.CurrentUser(r).ID, Workspace: w.ID, Action: "chore.archive", Entity: id}, func(ctx context.Context) error {
		return chores.Archive(ctx, w.ID, id)
	}), "Chore removed.")
}

func managedFamily(r *web.Request) (workspaces.Workspace, error) {
	w, err := workspaces.FamilyFromRequest(r)
	if err == nil && !w.CanManage() {
		return w, web.Errorf(403, "not allowed")
	}
	return w, err
}

func choreID(r *web.Request) uuid.UUID { return parseID(r.PathValue("chore")) }

func parseID(s string) uuid.UUID {
	id, err := uuid.Parse(s)
	if err != nil {
		return uuid.Nil()
	}
	return id
}

func respond(r *web.Request, w workspaces.Workspace, err error, message string) *web.Response {
	switch {
	case errors.Is(err, chores.ErrDate):
		return web.Invalid("starts_on", lang.Get(r, "Choose a date from today on."))
	case errors.Is(err, chores.ErrDays):
		return web.Invalid("days", lang.Get(r, "Choose at least one day."))
	case errors.Is(err, chores.ErrMembers):
		return web.Invalid("members", lang.Get(r, "Choose who does it. Taking turns needs at least two people."))
	case errors.Is(err, chores.ErrConflict):
		return web.Invalid("name", lang.Get(r, "Reload the page and try again."))
	case err != nil:
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", lang.Get(r, message))
	return web.Redirect("/w/" + w.ID.String() + "/chores")
}

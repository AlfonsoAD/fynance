// Package chores shares the housework of a family. A chore repeats, and every date it falls on is somebody's turn.
package chores

import (
	"context"
	"errors"
	"slices"
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/internal/calendar"
	"app/internal/recurrence"
)

const (
	Fixed    = "fixed"
	Rotation = "rotation"
	Anyone   = "anyone"
)

const (
	horizonDays = 14
	backlogDays = 31
)

var (
	ErrDate      = errors.New("chores: invalid date")
	ErrDays      = errors.New("chores: choose at least one weekday")
	ErrMembers   = errors.New("chores: wrong members for that assignment")
	ErrConflict  = errors.New("chores: request key already used")
	ErrSettled   = errors.New("chores: the turn is already done or skipped")
	ErrMember    = errors.New("chores: that person can't take the turn")
	ErrNotAsked  = errors.New("chores: nobody is asking anymore")
	ErrForbidden = errors.New("chores: not allowed")
)

type Person struct {
	ChoreID uuid.UUID `json:"-"`
	ID      uuid.UUID `json:"id"`
	Name    string    `json:"name"`
}

type Chore struct {
	ID             uuid.UUID `json:"id"`
	Name           string    `json:"name"`
	Effort         int64     `json:"effort"`
	Frequency      string    `json:"frequency"`
	Weekdays       int64     `json:"-"`
	Days           []int64   `json:"days" db:"-"`
	StartsOn       date.Date `json:"starts_on"`
	Assignment     string    `json:"assignment"`
	Members        []Person  `json:"members" db:"-"`
	NextPosition   int64     `json:"-"`
	GeneratedUntil date.Date `json:"-"`
}

type Terms struct {
	Name       string
	Effort     int64
	Frequency  string
	Days       []int64 // 0 is Sunday; only for "weekdays"
	StartsOn   date.Date
	Assignment string
	Members    []uuid.UUID // in the order they take turns
}

const selectChores = `select id, name, effort, frequency, weekdays, starts_on, assignment, next_position, generated_until
	from chores where workspace_id = ? and archived_at is null`

func List(ctx context.Context, workspace uuid.UUID) ([]Chore, error) {
	list, err := db.Select[Chore](ctx, selectChores+` order by lower(name), id`, workspace)
	if err != nil {
		return nil, err
	}
	return list, load(ctx, list)
}

func Find(ctx context.Context, workspace, id uuid.UUID) (Chore, error) {
	c, err := db.SelectOne[Chore](ctx, selectChores+` and id = ?`, workspace, id)
	if err != nil {
		return c, err
	}
	list := []Chore{c}
	err = load(ctx, list)
	return list[0], err
}

// load adds the weekdays and the people who are still in the family.
func load(ctx context.Context, list []Chore) error {
	ids := make([]uuid.UUID, len(list))
	for i, c := range list {
		ids[i] = c.ID
	}
	people, err := db.Select[Person](ctx, `select c.chore_id, m.id, u.name from chore_members c
		join workspace_members m on m.id = c.member_id and m.revoked_at is null
		join users u on u.id = m.user_id where c.chore_id = any(?::uuid[]) order by c.position`, ids)
	for i := range list {
		c := &list[i]
		c.Days, c.Members = []int64{}, []Person{}
		for day := range int64(7) {
			if c.Weekdays&(1<<day) != 0 {
				c.Days = append(c.Days, day)
			}
		}
		for _, p := range people {
			if p.ChoreID == c.ID {
				c.Members = append(c.Members, p)
			}
		}
	}
	return err
}

// Create takes the ID from the form, so a retry can't create the chore twice.
func Create(ctx context.Context, actor int64, workspace, id uuid.UUID, t Terms) error {
	today := calendar.Today(ctx)
	if t.StartsOn.Before(today) {
		return ErrDate
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := t.check(ctx, workspace); err != nil {
			return err
		}
		created, err := db.Select[uuid.UUID](ctx, `insert into chores
			(id, workspace_id, name, effort, frequency, weekdays, starts_on, assignment, generated_until, created_by)
			values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?) on conflict (id) do nothing returning id`,
			id, workspace, t.Name, t.Effort, t.Frequency, t.weekdays(), t.StartsOn, t.Assignment, today.AddDays(-1), actor)
		if err != nil {
			return err
		}
		if len(created) == 0 {
			if _, err := Find(ctx, workspace, id); err != nil {
				return ErrConflict
			}
			return nil
		}
		if err := saveMembers(ctx, workspace, id, t.Members); err != nil {
			return err
		}
		return Refresh(ctx, workspace)
	})
}

// Update shares the open turns out again only when the dates or the people change.
func Update(ctx context.Context, workspace, id uuid.UUID, t Terms) error {
	today := calendar.Today(ctx)
	return db.TransactionWithAttempts(ctx, 3, func(ctx context.Context) error {
		c, err := lock(ctx, workspace, id)
		if err != nil {
			return err
		}
		if t.StartsOn != c.StartsOn && t.StartsOn.Before(today) {
			return ErrDate
		}
		if err := t.check(ctx, workspace); err != nil {
			return err
		}
		samePeople := t.Assignment == c.Assignment && slices.EqualFunc(t.Members, c.Members, func(id uuid.UUID, p Person) bool { return id == p.ID })
		sameDates := t.Frequency == c.Frequency && t.weekdays() == c.Weekdays && t.StartsOn == c.StartsOn
		if _, err := db.Exec(ctx, `update chores set name = ?, effort = ?, frequency = ?, weekdays = ?, starts_on = ?, assignment = ? where id = ?`,
			t.Name, t.Effort, t.Frequency, t.weekdays(), t.StartsOn, t.Assignment, id); err != nil {
			return err
		}
		if samePeople && sameDates {
			_, err := db.Exec(ctx, `update chore_turns set effort = ? where chore_id = ? and due_on >= ? and done_by is null and skipped_at is null`,
				t.Effort, id, today)
			return err
		}
		dropped, err := dropOpen(ctx, id, today)
		if err != nil {
			return err
		}
		position := int64(0)
		if samePeople {
			position = c.NextPosition - dropped
		}
		if _, err := db.Exec(ctx, `update chores set next_position = ?, generated_until = ? where id = ?`, position, today.AddDays(-1), id); err != nil {
			return err
		}
		if err := saveMembers(ctx, workspace, id, t.Members); err != nil {
			return err
		}
		return Refresh(ctx, workspace)
	})
}

// Archive stops new turns. Finished ones still count in the balance.
func Archive(ctx context.Context, workspace, id uuid.UUID) error {
	return db.TransactionWithAttempts(ctx, 3, func(ctx context.Context) error {
		if _, err := lock(ctx, workspace, id); err != nil {
			return err
		}
		if _, err := dropOpen(ctx, id, calendar.Today(ctx)); err != nil {
			return err
		}
		_, err := db.Exec(ctx, `update chores set archived_at = now() where id = ?`, id)
		return err
	})
}

// Refresh writes down the turns up to the horizon and frees the ones of people who left. Repeating it changes nothing.
func Refresh(ctx context.Context, workspace uuid.UUID) error {
	until := calendar.Today(ctx).AddDays(horizonDays)
	return db.TransactionWithAttempts(ctx, 3, func(ctx context.Context) error {
		list, err := db.Select[Chore](ctx, selectChores+` and generated_until < ? order by id for update`, workspace, until)
		if err != nil {
			return err
		}
		if err := load(ctx, list); err != nil {
			return err
		}
		for _, c := range list {
			if err := c.materialize(ctx, workspace, until); err != nil {
				return err
			}
		}
		_, err = db.Exec(ctx, `update chore_turns t set
				member_id = case when gone.id = t.member_id then null else t.member_id end, asked_id = null
			from workspace_members gone
			where t.workspace_id = ? and t.done_by is null and t.skipped_at is null
				and gone.workspace_id = t.workspace_id and gone.revoked_at is not null and gone.id in (t.member_id, t.asked_id)`, workspace)
		return err
	})
}

func (c Chore) materialize(ctx context.Context, workspace uuid.UUID, until date.Date) error {
	from := c.GeneratedUntil.AddDays(1)
	if oldest := calendar.Today(ctx).AddDays(-backlogDays); from.Before(oldest) {
		from = oldest
	}
	position := c.NextPosition
	for _, day := range c.dates(from, until) {
		created, err := db.Select[uuid.UUID](ctx, `insert into chore_turns (workspace_id, chore_id, due_on, effort, member_id)
			values (?, ?, ?, ?, ?) on conflict (chore_id, due_on) do nothing returning id`, workspace, c.ID, day, c.Effort, c.memberAt(position))
		if err != nil {
			return err
		}
		position += int64(len(created))
	}
	_, err := db.Exec(ctx, `update chores set next_position = ?, generated_until = ? where id = ?`, position, until, c.ID)
	return err
}

func (c Chore) memberAt(position int64) *uuid.UUID {
	n := int64(len(c.Members))
	if n == 0 || c.Assignment == Anyone {
		return nil
	}
	return &c.Members[(position%n+n)%n].ID
}

func (c Chore) dates(from, to date.Date) []date.Date {
	switch c.Frequency {
	case "weekly":
		return recurrence.Rule{Frequency: recurrence.Weekly, Interval: 1, Anchor: c.StartsOn}.Between(from, to)
	case "biweekly":
		return recurrence.Rule{Frequency: recurrence.Weekly, Interval: 2, Anchor: c.StartsOn}.Between(from, to)
	case "monthly":
		return recurrence.Rule{Frequency: recurrence.Monthly, Interval: 1, Anchor: c.StartsOn}.Between(from, to)
	}
	if from.Before(c.StartsOn) {
		from = c.StartsOn
	}
	var out []date.Date
	for d := from; !d.After(to); d = d.AddDays(1) {
		if c.Frequency == "daily" || c.Weekdays&(1<<d.Weekday()) != 0 {
			out = append(out, d)
		}
	}
	return out
}

// lock also writes the turns that passed under the current terms, before anything changes them.
func lock(ctx context.Context, workspace, id uuid.UUID) (Chore, error) {
	if _, err := db.SelectOne[uuid.UUID](ctx, `select id from chores where workspace_id = ? and id = ? and archived_at is null for update`, workspace, id); err != nil {
		return Chore{}, err
	}
	c, err := Find(ctx, workspace, id)
	if err != nil {
		return c, err
	}
	if yesterday := calendar.Today(ctx).AddDays(-1); c.GeneratedUntil.Before(yesterday) {
		if err := c.materialize(ctx, workspace, yesterday); err != nil {
			return c, err
		}
		return Find(ctx, workspace, id)
	}
	return c, nil
}

func dropOpen(ctx context.Context, chore uuid.UUID, from date.Date) (int64, error) {
	dropped, err := db.Select[uuid.UUID](ctx, `delete from chore_turns where chore_id = ? and due_on >= ? and done_by is null and skipped_at is null returning id`,
		chore, from)
	return int64(len(dropped)), err
}

func saveMembers(ctx context.Context, workspace, chore uuid.UUID, members []uuid.UUID) error {
	if _, err := db.Exec(ctx, `delete from chore_members where chore_id = ?`, chore); err != nil {
		return err
	}
	for i, m := range members {
		if _, err := db.Exec(ctx, `insert into chore_members (workspace_id, chore_id, member_id, position) values (?, ?, ?, ?)`, workspace, chore, m, i); err != nil {
			return err
		}
	}
	return nil
}

func (t Terms) weekdays() int64 {
	mask := int64(0)
	if t.Frequency == "weekdays" {
		for _, day := range t.Days {
			mask |= 1 << day
		}
	}
	return mask
}

func (t Terms) check(ctx context.Context, workspace uuid.UUID) error {
	if slices.ContainsFunc(t.Days, func(d int64) bool { return d < int64(time.Sunday) || d > int64(time.Saturday) }) ||
		t.Frequency == "weekdays" && len(t.Days) == 0 {
		return ErrDays
	}
	n := len(t.Members)
	if t.Assignment == Fixed && n != 1 || t.Assignment == Rotation && n < 2 || t.Assignment == Anyone && n != 0 {
		return ErrMembers
	}
	active, err := db.SelectOne[int64](ctx, `select count(*) from workspace_members where workspace_id = ? and id = any(?::uuid[]) and revoked_at is null`,
		workspace, t.Members)
	if err == nil && active != int64(n) {
		err = ErrMembers
	}
	return err
}

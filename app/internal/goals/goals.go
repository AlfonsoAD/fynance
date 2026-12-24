// Package goals tracks money set aside for something. Setting money aside never moves it or counts as spending.
package goals

import (
	"context"
	"errors"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/internal/calendar"
)

var (
	ErrAmount   = errors.New("goals: amount must be positive")
	ErrDate     = errors.New("goals: date must be in the future")
	ErrClosed   = errors.New("goals: goal is closed")
	ErrConflict = errors.New("goals: request key already used")
	ErrAccount  = errors.New("goals: invalid account")
	ErrFree     = errors.New("goals: the account doesn't have that much free")
	ErrHeld     = errors.New("goals: that much isn't set aside")
	ErrGoal     = errors.New("goals: nothing set aside here for that goal")
	ErrCardPaid = errors.New("goals: the card purchase was already paid, so the refund stays on the card")
	ErrRefunded = errors.New("goals: the purchase has a refund tied to the goal")
	ErrTaken    = errors.New("goals: the goal already used that money")
)

type Goal struct {
	ID       uuid.UUID       `json:"id"`
	Name     string          `json:"name"`
	Target   numeric.Decimal `json:"target" db:"target_amount"`
	TargetOn *date.Date      `json:"target_on"`
	Closed   bool            `json:"closed"`
	Held     numeric.Decimal `json:"held"`
	Used     numeric.Decimal `json:"used"`
	Saved    numeric.Decimal `json:"saved"`
	Missing  numeric.Decimal `json:"missing"`
	Percent  int             `json:"percent"`
	Pace     *Pace           `json:"pace" db:"-"`
}

// Pace is how much to set aside each month, or each week when the date is close.
type Pace struct {
	Amount numeric.Decimal `json:"amount"`
	Every  string          `json:"every"`
}

type Terms struct {
	Name     string
	Target   numeric.Decimal
	TargetOn *date.Date
}

const selectGoals = `
	select g.id, g.name, g.target_amount, g.target_on, g.closed_at is not null as closed, b.held, b.used,
		(b.held + b.used)::numeric(20,2) as saved, greatest(0, g.target_amount - b.held - b.used)::numeric(20,2) as missing,
		least(100, floor((b.held + b.used) * 100 / g.target_amount))::int as percent
	from goals g cross join lateral (select coalesce(sum(held), 0)::numeric(20,2) as held, coalesce(sum(used), 0)::numeric(20,2) as used
		from goal_balances where goal_id = g.id) b
	where g.workspace_id = ?`

func List(ctx context.Context, workspace uuid.UUID) ([]Goal, error) {
	list, err := db.Select[Goal](ctx, selectGoals+` order by g.closed_at desc nulls first, g.target_on nulls last, g.created_at, g.id`, workspace)
	for i := range list {
		list[i].Pace = list[i].pace(calendar.Today(ctx))
	}
	return list, err
}

func Find(ctx context.Context, workspace, id uuid.UUID) (Goal, error) {
	g, err := db.SelectOne[Goal](ctx, selectGoals+` and g.id = ?`, workspace, id)
	g.Pace = g.pace(calendar.Today(ctx))
	return g, err
}

func (g Goal) pace(today date.Date) *Pace {
	if g.Closed || g.TargetOn == nil || !g.TargetOn.After(today) || g.Missing.IsZero() {
		return nil
	}
	every, periods := "week", (today.DaysUntil(*g.TargetOn)+6)/7
	if today.DaysUntil(*g.TargetOn) > 60 {
		every, periods = "month", 1
		for today.AddMonths(periods).Before(*g.TargetOn) {
			periods++
		}
	}
	n := numeric.FromInt(int64(periods))
	amount := g.Missing.Div(n, 2)
	if amount.Mul(n).Cmp(g.Missing) < 0 {
		amount = amount.Add(numeric.MustParse("0.01"))
	}
	return &Pace{Amount: amount, Every: every}
}

func (t Terms) check(ctx context.Context, current *date.Date) error {
	if t.Target.Sign() <= 0 {
		return ErrAmount
	}
	unchanged := current != nil && t.TargetOn != nil && *current == *t.TargetOn
	if t.TargetOn != nil && !unchanged && !t.TargetOn.After(calendar.Today(ctx)) {
		return ErrDate
	}
	return nil
}

func Create(ctx context.Context, actor int64, workspace, id uuid.UUID, t Terms) error {
	if err := t.check(ctx, nil); err != nil {
		return err
	}
	created, err := db.Select[uuid.UUID](ctx, `insert into goals (id, workspace_id, name, target_amount, target_on, created_by)
		values (?, ?, ?, ?, ?, ?) on conflict (id) do nothing returning id`, id, workspace, t.Name, t.Target, t.TargetOn, actor)
	if err != nil || len(created) > 0 {
		return err
	}
	if _, err := Find(ctx, workspace, id); err != nil {
		return ErrConflict
	}
	return nil
}

func Update(ctx context.Context, workspace, id uuid.UUID, t Terms) error {
	g, err := Find(ctx, workspace, id)
	if err != nil {
		return err
	}
	if err := t.check(ctx, g.TargetOn); err != nil {
		return err
	}
	return changed(db.Select[uuid.UUID](ctx, `update goals set name = ?, target_amount = ?, target_on = ?
		where id = ? and workspace_id = ? and closed_at is null returning id`, t.Name, t.Target, t.TargetOn, id, workspace))
}

// Close frees whatever is still set aside, because closed goals hold nothing.
func Close(ctx context.Context, workspace, id uuid.UUID) error {
	return changed(db.Select[uuid.UUID](ctx, `update goals set closed_at = now()
		where id = ? and workspace_id = ? and closed_at is null returning id`, id, workspace))
}

func changed(ids []uuid.UUID, err error) error {
	if err == nil && len(ids) == 0 {
		return ErrClosed
	}
	return err
}

// Share is what one person, or the household fund, has put into a goal.
type Share struct {
	Name  string          `json:"name"`
	Fund  bool            `json:"fund"`
	Saved numeric.Decimal `json:"saved"`
}

func Shares(ctx context.Context, workspace, goal uuid.UUID) ([]Share, error) {
	return db.Select[Share](ctx, `select u.name, b.account_workspace_id = b.workspace_id as fund, sum(b.held + b.used)::numeric(20,2) as saved
		from goal_balances b join workspaces o on o.id = b.account_workspace_id join users u on u.id = o.owner_id
		where b.workspace_id = ? and b.goal_id = ? group by u.name, o.id, fund having sum(b.held + b.used) > 0
		order by saved desc, o.id`, workspace, goal)
}

type Entry struct {
	ID         uuid.UUID       `json:"id"`
	Kind       string          `json:"kind"`
	Amount     numeric.Decimal `json:"amount"`
	OccurredOn date.Date       `json:"occurred_on"`
	Author     string          `json:"author"`
	Account    string          `json:"account"` // empty when it belongs to someone else
}

func Entries(ctx context.Context, viewer int64, workspace, goal uuid.UUID) ([]Entry, error) {
	return db.Select[Entry](ctx, `select e.id, e.kind, e.amount, e.occurred_on, u.name as author,
			case when e.account_workspace_id = e.workspace_id or o.owner_id = ? then a.name else '' end as account
		from goal_entries e join users u on u.id = e.created_by join workspaces o on o.id = e.account_workspace_id
		join accounts a on a.id = e.account_id
		where e.workspace_id = ? and e.goal_id = ? and e.reversed_at is null and e.kind <> 'move_out'
			and (e.kind <> 'move_in' or e.account_workspace_id = e.workspace_id or o.owner_id = ?)
		order by e.occurred_on desc, e.id desc limit 50`, viewer, workspace, goal, viewer)
}

package chores

import (
	"context"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/internal/calendar"
	"app/internal/workspaces"
)

const (
	Done    = "done"
	Skipped = "skipped"
	Open    = "open"
)

const (
	aheadDays   = 7
	BalanceDays = 30
)

type Turn struct {
	ID         uuid.UUID  `json:"id"`
	ChoreID    uuid.UUID  `json:"chore_id"`
	Name       string     `json:"name"`
	DueOn      date.Date  `json:"due_on"`
	Effort     int64      `json:"effort"`
	MemberID   *uuid.UUID `json:"member_id"`
	Member     string     `json:"member"`
	AskedID    *uuid.UUID `json:"asked_id"`
	Asked      string     `json:"asked"`
	DeclinedID *uuid.UUID `json:"-"`
	Declined   string     `json:"declined"`
	DoneBy     *uuid.UUID `json:"done_by"`
	DoneName   string     `json:"done_name"`
	DoneOn     *date.Date `json:"done_on"`
	Skipped    bool       `json:"skipped"`
}

func (t Turn) open() bool                      { return t.DoneBy == nil && !t.Skipped }
func (t Turn) belongsTo(member uuid.UUID) bool { return t.MemberID != nil && *t.MemberID == member }
func (t Turn) asks(member uuid.UUID) bool      { return t.AskedID != nil && *t.AskedID == member }

// canRelease says who can skip a turn or bring it back.
func (t Turn) canRelease(actor workspaces.Member) bool {
	return t.MemberID == nil || t.belongsTo(actor.ID) || manages(actor)
}

func manages(m workspaces.Member) bool { return m.Role == "owner" || m.Role == "admin" }

const selectTurns = `
	select t.id, t.chore_id, c.name, t.due_on, t.effort, t.member_id, coalesce(mu.name, '') as member, t.asked_id, coalesce(au.name, '') as asked,
		t.declined_id, coalesce(xu.name, '') as declined, t.done_by, coalesce(du.name, '') as done_name, t.done_on, t.skipped_at is not null as skipped
	from chore_turns t
	join chores c on c.id = t.chore_id
	left join workspace_members m on m.id = t.member_id left join users mu on mu.id = m.user_id
	left join workspace_members a on a.id = t.asked_id left join users au on au.id = a.user_id
	left join workspace_members x on x.id = t.declined_id left join users xu on xu.id = x.user_id
	left join workspace_members d on d.id = t.done_by left join users du on du.id = d.user_id
	where t.workspace_id = ?`

// Pending lists the open turns up to a week ahead. A missed turn goes away once the next one of its chore arrives:
// nobody washes last Tuesday's dishes.
func Pending(ctx context.Context, workspace uuid.UUID) ([]Turn, error) {
	today := calendar.Today(ctx)
	return db.Select[Turn](ctx, selectTurns+` and c.archived_at is null and t.done_by is null and t.skipped_at is null and t.due_on <= ?
		and (t.due_on >= ? or not exists (select 1 from chore_turns later where later.chore_id = t.chore_id and later.due_on > t.due_on and later.due_on <= ?))
		order by t.due_on, lower(c.name), t.id`, workspace, today.AddDays(aheadDays), today, today)
}

// Week lists every turn of the seven days from the given one, finished or not. A removed chore only keeps what was done.
func Week(ctx context.Context, workspace uuid.UUID, from date.Date) ([]Turn, error) {
	return db.Select[Turn](ctx, selectTurns+` and t.due_on between ? and ? and (c.archived_at is null or t.done_by is not null)
		order by t.due_on, lower(c.name), t.id`, workspace, from, from.AddDays(6))
}

func FindTurn(ctx context.Context, workspace, id uuid.UUID) (Turn, error) {
	return db.SelectOne[Turn](ctx, selectTurns+` and t.id = ?`, workspace, id)
}

type Load struct {
	MemberID uuid.UUID `json:"member_id"`
	Name     string    `json:"name"`
	Points   int64     `json:"points"`
	Turns    int64     `json:"turns"`
}

// Balance adds up the effort of what each person really did, whoever's turn it was.
func Balance(ctx context.Context, workspace uuid.UUID) ([]Load, error) {
	return db.Select[Load](ctx, `select m.id as member_id, u.name, coalesce(sum(t.effort), 0)::bigint as points, count(t.id) as turns
		from workspace_members m join users u on u.id = m.user_id
		left join chore_turns t on t.workspace_id = m.workspace_id and t.done_by = m.id and t.done_on > ?
		where m.workspace_id = ? and m.revoked_at is null
		group by m.id, u.name order by points desc, m.joined_at, m.id`, calendar.Today(ctx).AddDays(-BalanceDays), workspace)
}

type Summary struct {
	Me      uuid.UUID `json:"me"`
	Started bool      `json:"started"` // whether the household has any chores
	Mine    []Turn    `json:"mine"`
	Open    []Turn    `json:"open"` // for whoever can
	Asked   int       `json:"asked"`
}

// Today is what one person should know when opening the app.
func Today(ctx context.Context, workspace, member uuid.UUID) (Summary, error) {
	s := Summary{Me: member, Mine: []Turn{}, Open: []Turn{}}
	var err error
	if s.Started, err = db.SelectOne[bool](ctx, `select exists (select 1 from chores where workspace_id = ? and archived_at is null)`, workspace); err != nil {
		return s, err
	}
	list, err := Pending(ctx, workspace)
	for _, t := range list {
		if t.asks(member) {
			s.Asked++
		}
		if t.DueOn.After(calendar.Today(ctx)) {
			continue
		}
		if t.MemberID == nil {
			s.Open = append(s.Open, t)
		} else if t.belongsTo(member) {
			s.Mine = append(s.Mine, t)
		}
	}
	return s, err
}

// SetStatus lets anyone finish a turn, and credits whoever did it.
func SetStatus(ctx context.Context, workspace, id uuid.UUID, actor workspaces.Member, status string) error {
	return change(ctx, workspace, id, func(ctx context.Context, t Turn) error {
		switch status {
		case Done:
			if t.DoneBy != nil && *t.DoneBy == actor.ID {
				return nil
			}
			if !t.open() {
				return ErrSettled
			}
			_, err := db.Exec(ctx, `update chore_turns set done_by = ?, done_on = ?, asked_id = null where id = ?`, actor.ID, calendar.Today(ctx), id)
			return err
		case Skipped:
			if !t.canRelease(actor) {
				return ErrForbidden
			}
			if t.DoneBy != nil {
				return ErrSettled
			}
			_, err := db.Exec(ctx, `update chore_turns set skipped_at = coalesce(skipped_at, now()), asked_id = null where id = ?`, id)
			return err
		}
		if t.DoneBy != nil && *t.DoneBy != actor.ID && !manages(actor) || t.Skipped && !t.canRelease(actor) {
			return ErrForbidden
		}
		_, err := db.Exec(ctx, `update chore_turns set done_by = null, done_on = null, skipped_at = null where id = ?`, id)
		return err
	})
}

// Assign asks somebody to take the actor's own turn. Other turns change hands at once: people can claim a free one,
// and whoever manages the household can give any to anyone.
func Assign(ctx context.Context, workspace, id uuid.UUID, actor workspaces.Member, member uuid.UUID) error {
	return change(ctx, workspace, id, func(ctx context.Context, t Turn) error {
		if !t.open() {
			return ErrSettled
		}
		active, err := db.SelectOne[bool](ctx, `select exists (select 1 from workspace_members where workspace_id = ? and id = ? and revoked_at is null)`, workspace, member)
		if err != nil {
			return err
		}
		if !active || t.belongsTo(member) {
			return ErrMember
		}
		if t.belongsTo(actor.ID) {
			_, err := db.Exec(ctx, `update chore_turns set asked_id = ?, declined_id = null where id = ?`, member, id)
			return err
		}
		if !manages(actor) && (t.MemberID != nil || member != actor.ID) {
			return ErrForbidden
		}
		return give(ctx, id, member)
	})
}

func Accept(ctx context.Context, workspace, id uuid.UUID, actor workspaces.Member) error {
	return change(ctx, workspace, id, func(ctx context.Context, t Turn) error {
		if t.belongsTo(actor.ID) {
			return nil
		}
		if !t.asks(actor.ID) {
			return ErrNotAsked
		}
		return give(ctx, id, actor.ID)
	})
}

// Dismiss ends a request: the person asked says no, or whoever asked takes it back.
func Dismiss(ctx context.Context, workspace, id uuid.UUID, actor workspaces.Member) error {
	return change(ctx, workspace, id, func(ctx context.Context, t Turn) error {
		switch {
		case t.asks(actor.ID):
			_, err := db.Exec(ctx, `update chore_turns set declined_id = asked_id, asked_id = null where id = ?`, id)
			return err
		case t.AskedID == nil:
			return nil
		case !t.belongsTo(actor.ID):
			return ErrForbidden
		}
		_, err := db.Exec(ctx, `update chore_turns set asked_id = null where id = ?`, id)
		return err
	})
}

func give(ctx context.Context, id, member uuid.UUID) error {
	_, err := db.Exec(ctx, `update chore_turns set member_id = ?, asked_id = null, declined_id = null where id = ?`, member, id)
	return err
}

func change(ctx context.Context, workspace, id uuid.UUID, apply func(context.Context, Turn) error) error {
	return db.TransactionWithAttempts(ctx, 3, func(ctx context.Context) error {
		if _, err := db.SelectOne[uuid.UUID](ctx, `select id from chore_turns where workspace_id = ? and id = ? for update`, workspace, id); err != nil {
			return err
		}
		t, err := FindTurn(ctx, workspace, id)
		if err != nil {
			return err
		}
		return apply(ctx, t)
	})
}

package goals

import (
	"context"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"
)

// Movement is an expense, refund, or transfer tied to a goal.
type Movement struct {
	ID         uuid.UUID
	Kind       string
	AccountID  uuid.UUID
	ToID       uuid.UUID
	Amount     numeric.Decimal
	Date       date.Date
	Correcting bool // the movement already belonged to this goal, even if it closed later
}

// source is where money comes from: an account that holds it, or an earlier purchase being refunded.
type source struct {
	GoalWorkspaceID uuid.UUID `db:"workspace_id"`
	AccountID       uuid.UUID
	Amount          numeric.Decimal
	SpendID         *uuid.UUID
}

// Attach applies a movement to a goal, up to what the goal holds or has used. The caller holds the goal's lock.
func Attach(ctx context.Context, actor int64, workspace, goal uuid.UUID, m Movement) error {
	repeated, err := UsedBy(ctx, workspace, m.ID)
	if err != nil || repeated != uuid.Nil() {
		return err
	}
	sources, err := m.sources(ctx, workspace, goal)
	if err != nil {
		return err
	}
	left := m.Amount
	for _, s := range sources {
		amount := s.Amount
		if left.Cmp(amount) < 0 {
			amount = left
		}
		if amount.Sign() <= 0 {
			break
		}
		for _, e := range m.entries(s) {
			if _, err := db.Exec(ctx, `insert into goal_entries
				(workspace_id, goal_id, account_workspace_id, account_id, kind, amount, occurred_on, transaction_id, refunded_entry_id, created_by)
				values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				s.GoalWorkspaceID, goal, workspace, e.account, e.kind, amount, m.Date, m.ID, s.SpendID, actor); err != nil {
				return err
			}
		}
		left = left.Sub(amount)
	}
	return nil
}

type entry struct {
	kind    string
	account uuid.UUID
}

func (m Movement) entries(s source) []entry {
	switch m.Kind {
	case "refund":
		return []entry{{"refund", s.AccountID}}
	case "transfer":
		return []entry{{"move_out", s.AccountID}, {"move_in", m.ToID}}
	}
	return []entry{{"spend", s.AccountID}}
}

func (m Movement) sources(ctx context.Context, workspace, goal uuid.UUID) ([]source, error) {
	if m.Kind == "refund" {
		return m.purchases(ctx, workspace, goal)
	}
	// Any account of the goal can back a purchase, but a transfer only moves what its own account holds.
	list, err := db.Select[source](ctx, `select workspace_id, account_id, held as amount, null::uuid as spend_id from goal_balances
		where goal_id = ? and account_workspace_id = ? and held > 0 and (not closed or ?) and (? or account_id = ?)
		order by account_id = ? desc, account_id`, goal, workspace, m.Correcting, m.Kind != "transfer", m.AccountID, m.AccountID)
	if err == nil && len(list) == 0 {
		err = ErrGoal
	}
	return list, err
}

// purchases lists what can be refunded, latest first. Money returned to an account stays there for the goal.
// Money returned to a card only frees what was kept to pay it: past that, it is credit on the card.
func (m Movement) purchases(ctx context.Context, workspace, goal uuid.UUID) ([]source, error) {
	isCard, err := db.SelectOne[bool](ctx, `select kind = 'liability' from accounts where id = ? and workspace_id = ?`, m.AccountID, workspace)
	if err != nil {
		return nil, err
	}
	list, err := db.Select[source](ctx, `
		select e.workspace_id, case when ? then e.account_id else ?::uuid end as account_id, e.id as spend_id,
			(case when ? then least(p.pending, d.amount, d.debt + ?::numeric - d.later) else p.pending end)::numeric(20,2) as amount
		from goal_entries e join goals g on g.id = e.goal_id
		cross join lateral (select e.amount - coalesce(sum(r.amount), 0) as pending from goal_entries r
			where r.refunded_entry_id = e.id and r.reversed_at is null) p
		left join goal_card_debts d on d.entry_id = e.id and d.card_id = ?
		where e.goal_id = ? and e.account_workspace_id = ? and e.kind = 'spend' and e.reversed_at is null
			and (g.closed_at is null or ?) and p.pending > 0
			and (not ? or least(d.amount, d.debt + ?::numeric - d.later) > 0)
		order by e.occurred_on desc, e.id desc`,
		isCard, m.AccountID, isCard, m.Amount, m.AccountID, goal, workspace, m.Correcting, isCard, m.Amount)
	if err == nil && len(list) == 0 {
		err = ErrGoal
		if isCard {
			err = ErrCardPaid
		}
	}
	return list, err
}

// Restore undoes what a canceled movement did to its goal.
func Restore(ctx context.Context, workspace, movement uuid.UUID) error {
	refunded, err := db.SelectOne[bool](ctx, `select exists (select 1 from goal_entries e join goal_entries r on r.refunded_entry_id = e.id and r.reversed_at is null
		where e.account_workspace_id = ? and e.transaction_id = ? and e.reversed_at is null)`, workspace, movement)
	if err != nil {
		return err
	}
	if refunded {
		return ErrRefunded
	}
	_, err = db.Exec(ctx, `update goal_entries set reversed_at = now()
		where account_workspace_id = ? and transaction_id = ? and reversed_at is null`, workspace, movement)
	return err
}

// CheckNotTaken fails when undoing a refund or transfer would take back money the goal has already used.
func CheckNotTaken(ctx context.Context, workspace, goal uuid.UUID) error {
	taken, err := db.SelectOne[bool](ctx, `select exists (select 1 from goal_entries
		where goal_id = ? and account_workspace_id = ? and reversed_at is null group by account_id
		having sum(case when kind in ('reserve','refund','move_in') then amount else -amount end) < 0)`, goal, workspace)
	if err == nil && taken {
		err = ErrTaken
	}
	return err
}

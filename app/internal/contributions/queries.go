package contributions

import (
	"context"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/internal/calendar"
)

// Status sums up a member: Owed is what is due by today, Next is the first open due after it.
type Status struct {
	MemberID   uuid.UUID        `json:"member_id"`
	UserID     int64            `json:"user_id"`
	Name       string           `json:"name"`
	Owed       numeric.Decimal  `json:"owed"`
	OwedSince  *date.Date       `json:"owed_since"`
	NextAmount *numeric.Decimal `json:"next_amount"`
	NextOn     *date.Date       `json:"next_on"`
	Credit     numeric.Decimal  `json:"credit"`
}

func Statuses(ctx context.Context, workspace uuid.UUID) ([]Status, error) {
	today := calendar.Today(ctx)
	return db.Select[Status](ctx, `
		with open as (
			select d.member_id, d.due_on, d.expected_amount - coalesce((select sum(a.amount) from contribution_allocations a
				where a.due_id = d.id and a.reversed_at is null), 0) as pending
			from contribution_dues d where d.workspace_id = ? and d.cancelled_at is null
		), credit as (
			select c.member_id, sum(c.amount - coalesce((select sum(a.amount) from contribution_allocations a
				where a.contribution_id = c.id and a.reversed_at is null), 0)) as amount
			from contributions c where c.workspace_id = ? and c.reversed_at is null group by c.member_id
		)
		select m.id as member_id, m.user_id, u.name,
			coalesce((select sum(pending) from open where member_id = m.id and due_on <= ?), 0)::numeric(20,2) as owed,
			(select min(due_on) from open where member_id = m.id and pending > 0 and due_on <= ?) as owed_since,
			n.pending::numeric(20,2) as next_amount, n.due_on as next_on,
			coalesce(credit.amount, 0)::numeric(20,2) as credit
		from workspace_members m join users u on u.id = m.user_id
		left join credit on credit.member_id = m.id
		left join lateral (select pending, due_on from open where member_id = m.id and pending > 0 and due_on > ? order by due_on limit 1) n on true
		where m.workspace_id = ? and m.revoked_at is null order by m.joined_at, m.id`,
		workspace, workspace, today, today, today, workspace)
}

// StatusOf is nil when the user isn't a member.
func StatusOf(ctx context.Context, workspace uuid.UUID, user int64) (*Status, error) {
	if err := Refresh(ctx, workspace); err != nil {
		return nil, err
	}
	list, err := Statuses(ctx, workspace)
	if err != nil {
		return nil, err
	}
	for i := range list {
		if list[i].UserID == user {
			return &list[i], nil
		}
	}
	return nil, nil
}

type Contribution struct {
	ID         uuid.UUID       `json:"id"`
	Name       string          `json:"name"`
	UserID     int64           `json:"-"`
	Amount     numeric.Decimal `json:"amount"`
	OccurredOn date.Date       `json:"occurred_on"`
	Fund       string          `json:"fund"`
	Received   bool            `json:"received"`
	Canceled   bool            `json:"canceled"`
	CanCancel  bool            `json:"can_cancel" db:"-"`
}

// Recent never includes the personal account the money came from.
func Recent(ctx context.Context, actor int64, canManage bool, workspace uuid.UUID, limit int) ([]Contribution, error) {
	list, err := db.Select[Contribution](ctx, `
		select c.id, u.name, m.user_id, c.amount, c.occurred_on, f.name as fund,
			c.personal_transaction_id is null as received, c.reversed_at is not null as canceled
		from contributions c
		join workspace_members m on m.id = c.member_id join users u on u.id = m.user_id
		join transaction_entries e on e.transaction_id = c.family_transaction_id and e.debit > 0
		join accounts f on f.id = e.account_id
		where c.workspace_id = ? order by c.occurred_on desc, c.id desc limit ?`, workspace, limit)
	for i := range list {
		c := &list[i]
		c.CanCancel = !c.Canceled && (c.Received && canManage || !c.Received && c.UserID == actor)
	}
	return list, err
}

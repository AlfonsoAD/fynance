// Package contributions manages what each member agreed to give to the household and what they gave.
package contributions

import (
	"context"
	"errors"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/internal/calendar"
	"app/internal/recurrence"
)

const (
	horizonDays = 35
	maxWeight   = 1000
)

var (
	ErrDate    = errors.New("contributions: invalid date")
	ErrShares  = errors.New("contributions: invalid shares")
	ErrMember  = errors.New("contributions: invalid member")
	ErrAccount = errors.New("contributions: invalid account")
	ErrAmount  = errors.New("contributions: amount must be positive")
	ErrClosed  = errors.New("contributions: already canceled")
	ErrOwner   = errors.New("contributions: only its contributor can cancel it")
)

type Share struct {
	MemberID uuid.UUID       `json:"member_id"`
	Name     string          `json:"name"`
	Amount   numeric.Decimal `json:"amount"`
	Weight   *int64          `json:"weight"`
}

type Plan struct {
	ID          uuid.UUID        `json:"id"`
	Method      string           `json:"method"`
	Frequency   string           `json:"frequency"`
	AnchorOn    date.Date        `json:"anchor_on"`
	TotalTarget *numeric.Decimal `json:"total_target"`
	Shares      []Share          `json:"shares" db:"-"`
}

type Agreement struct {
	Method    string
	Frequency string
	StartsOn  date.Date
	Total     numeric.Decimal
	Shares    []Share
}

func ActivePlan(ctx context.Context, workspace uuid.UUID) (*Plan, error) {
	return activePlan(ctx, workspace, "")
}

func activePlan(ctx context.Context, workspace uuid.UUID, lock string) (*Plan, error) {
	plans, err := db.Select[Plan](ctx, `select id, method, frequency, anchor_on, total_target from contribution_plans
		where workspace_id = ? and active_until is null `+lock, workspace)
	if err != nil || len(plans) == 0 {
		return nil, err
	}
	plan := plans[0]
	plan.Shares, err = db.Select[Share](ctx, `select s.member_id, u.name, s.amount, s.weight from contribution_plan_members s
		join workspace_members m on m.id = s.member_id and m.revoked_at is null join users u on u.id = m.user_id
		where s.plan_id = ? order by m.joined_at, m.id`, plan.ID)
	return &plan, err
}

// Agree replaces the current plan. Dues before the new start stay as they were.
func Agree(ctx context.Context, actor int64, workspace uuid.UUID, a Agreement) error {
	if a.StartsOn.Before(calendar.Today(ctx)) || a.StartsOn.After(calendar.Today(ctx).AddMonths(12)) {
		return ErrDate
	}
	shares, err := resolve(a)
	if err != nil {
		return err
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := closePlan(ctx, workspace, a.StartsOn); err != nil {
			return err
		}
		var total *numeric.Decimal
		if a.Method == "weighted" {
			total = &a.Total
		}
		plan, err := db.SelectOne[uuid.UUID](ctx, `insert into contribution_plans (workspace_id, method, frequency, anchor_on, total_target, created_by)
			values (?, ?, ?, ?, ?, ?) returning id`, workspace, a.Method, a.Frequency, a.StartsOn, total, actor)
		if err != nil {
			return err
		}
		for _, s := range shares {
			added, err := db.Select[uuid.UUID](ctx, `insert into contribution_plan_members (workspace_id, plan_id, member_id, amount, weight)
				select workspace_id, ?, id, ?, ? from workspace_members where id = ? and workspace_id = ? and revoked_at is null
				on conflict do nothing returning member_id`, plan, s.Amount, s.Weight, s.MemberID, workspace)
			if err != nil {
				return err
			}
			if len(added) == 0 {
				return ErrMember
			}
		}
		return Refresh(ctx, workspace)
	})
}

// End stops the agreement from today on; dues that are already late stay open.
func End(ctx context.Context, workspace uuid.UUID) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		return closePlan(ctx, workspace, calendar.Today(ctx))
	})
}

func closePlan(ctx context.Context, workspace uuid.UUID, from date.Date) error {
	if _, err := db.SelectOne[uuid.UUID](ctx, `select id from workspaces where id = ? for update`, workspace); err != nil {
		return err
	}
	if err := LockPlan(ctx, workspace); err != nil {
		return err
	}
	if err := materialize(ctx, workspace, from.AddDays(-1)); err != nil {
		return err
	}
	members, err := lockMembers(ctx, workspace)
	if err != nil {
		return err
	}
	if _, err := db.Exec(ctx, `update contribution_allocations a set reversed_at = now() from contribution_dues d
		where d.id = a.due_id and d.workspace_id = ? and d.due_on >= ? and a.reversed_at is null`, workspace, from); err != nil {
		return err
	}
	if _, err := db.Exec(ctx, `update contribution_dues set cancelled_at = now()
		where workspace_id = ? and due_on >= ? and cancelled_at is null`, workspace, from); err != nil {
		return err
	}
	if _, err := db.Exec(ctx, `update contribution_plans set active_until = ? where workspace_id = ? and active_until is null`,
		from.AddDays(-1), workspace); err != nil {
		return err
	}
	for _, m := range members {
		if err := allocate(ctx, workspace, m); err != nil {
			return err
		}
	}
	return nil
}

// LockPlan comes before any change to who is a member, so dues are never created for someone who is leaving.
func LockPlan(ctx context.Context, workspace uuid.UUID) error {
	_, err := db.Select[uuid.UUID](ctx, `select id from contribution_plans where workspace_id = ? and active_until is null for update`, workspace)
	return err
}

// Leave cancels what a member would owe from today on. Late dues stay, and money already applied to later ones becomes credit.
// The caller holds the locks of the plan and the member.
func Leave(ctx context.Context, workspace, member uuid.UUID) error {
	today := calendar.Today(ctx)
	if _, err := db.Exec(ctx, `update contribution_allocations a set reversed_at = now() from contribution_dues d
		where d.id = a.due_id and d.workspace_id = ? and d.member_id = ? and d.due_on >= ? and a.reversed_at is null`, workspace, member, today); err != nil {
		return err
	}
	if _, err := db.Exec(ctx, `update contribution_dues set cancelled_at = now()
		where workspace_id = ? and member_id = ? and due_on >= ? and cancelled_at is null`, workspace, member, today); err != nil {
		return err
	}
	return allocate(ctx, workspace, member)
}

// Return gives someone who is back in the current agreement the dues from today on that were already created for it.
// The caller holds the locks of the plan and the member.
func Return(ctx context.Context, workspace, member uuid.UUID) error {
	if _, err := db.Exec(ctx, `insert into contribution_dues (workspace_id, plan_id, member_id, due_on, expected_amount)
		select distinct p.workspace_id, p.id, s.member_id, d.due_on, s.amount from contribution_plans p
		join contribution_plan_members s on s.plan_id = p.id join contribution_dues d on d.plan_id = p.id
		where p.workspace_id = ? and p.active_until is null and s.member_id = ? and d.due_on >= ?
		on conflict (plan_id, member_id, due_on) do update set cancelled_at = null`, workspace, member, calendar.Today(ctx)); err != nil {
		return err
	}
	return allocate(ctx, workspace, member)
}

func resolve(a Agreement) ([]Share, error) {
	if len(a.Shares) == 0 {
		return nil, ErrShares
	}
	shares := make([]Share, len(a.Shares))
	copy(shares, a.Shares)
	if a.Method != "weighted" {
		for i, s := range shares {
			if s.Amount.Sign() <= 0 || s.Amount.Scale() > 2 || (a.Method == "equal" && !s.Amount.Equal(shares[0].Amount)) {
				return nil, ErrShares
			}
			shares[i].Weight = nil
		}
		return shares, nil
	}
	if a.Total.Sign() <= 0 || a.Total.Scale() > 2 {
		return nil, ErrShares
	}
	weights := make([]int64, len(shares))
	for i, s := range shares {
		if s.Weight == nil || *s.Weight < 1 || *s.Weight > maxWeight {
			return nil, ErrShares
		}
		weights[i] = *s.Weight
	}
	amounts, err := split(a.Total, weights)
	if err != nil {
		return nil, err
	}
	for i, amount := range amounts {
		if amount.Sign() <= 0 {
			return nil, ErrShares
		}
		shares[i].Amount = amount
	}
	return shares, nil
}

// Refresh creates the dues for the coming weeks. It never records money and is safe to repeat.
func Refresh(ctx context.Context, workspace uuid.UUID) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		return materialize(ctx, workspace, calendar.Today(ctx).AddDays(horizonDays))
	})
}

func materialize(ctx context.Context, workspace uuid.UUID, until date.Date) error {
	plan, err := activePlan(ctx, workspace, "for share")
	if err != nil || plan == nil {
		return err
	}
	last, err := db.SelectOne[*date.Date](ctx, `select max(due_on) from contribution_dues where plan_id = ?`, plan.ID)
	if err != nil {
		return err
	}
	from := plan.AnchorOn
	if last != nil {
		from = last.AddDays(1)
	}
	dates := recurrence.Rule{Frequency: plan.Frequency, Interval: 1, Anchor: plan.AnchorOn}.Between(from, until)
	if len(dates) == 0 {
		return nil
	}
	members, err := lockMembers(ctx, workspace)
	if err != nil {
		return err
	}
	for _, s := range plan.Shares {
		for _, d := range dates {
			if _, err := db.Exec(ctx, `insert into contribution_dues (workspace_id, plan_id, member_id, due_on, expected_amount)
				values (?, ?, ?, ?, ?) on conflict do nothing`, workspace, plan.ID, s.MemberID, d, s.Amount); err != nil {
				return err
			}
		}
	}
	for _, m := range members {
		if err := allocate(ctx, workspace, m); err != nil {
			return err
		}
	}
	return nil
}

// Every flow locks the plan, then members, then accounts, so two of them never wait for each other.
func lockMembers(ctx context.Context, workspace uuid.UUID) ([]uuid.UUID, error) {
	return db.Select[uuid.UUID](ctx, `select id from workspace_members where workspace_id = ? order by id for update`, workspace)
}

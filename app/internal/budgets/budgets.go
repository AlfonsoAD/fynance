// Package budgets compares monthly limits with what was actually spent.
package budgets

import (
	"context"
	"errors"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/internal/calendar"
)

const monthsAhead = 12

var (
	ErrMonth    = errors.New("budgets: month can't be edited")
	ErrCategory = errors.New("budgets: invalid category")
	ErrLimit    = errors.New("budgets: invalid limit")
)

type Line struct {
	ID        uuid.UUID        `json:"id"`
	Name      string           `json:"name"`
	Limit     *numeric.Decimal `json:"limit" db:"limit_amount"`
	Previous  *numeric.Decimal `json:"previous" db:"previous_amount"`
	Spent     numeric.Decimal  `json:"spent"`
	Percent   int              `json:"percent"`
	Remaining *numeric.Decimal `json:"remaining" db:"-"`
}

// Budget totals only cover categories with a limit; everything else adds up in Unplanned.
type Budget struct {
	Month     string          `json:"month"`
	Lines     []Line          `json:"lines"`
	Planned   bool            `json:"planned"`
	Limit     numeric.Decimal `json:"limit"`
	Spent     numeric.Decimal `json:"spent"`
	Remaining numeric.Decimal `json:"remaining"`
	Unplanned numeric.Decimal `json:"unplanned"`
}

type Item struct {
	CategoryID uuid.UUID
	Limit      numeric.Decimal
}

func Find(ctx context.Context, workspace uuid.UUID, month date.Date) (Budget, error) {
	month = calendar.MonthOf(month)
	lines, err := db.Select[Line](ctx, `
		select a.id, a.name, i.limit_amount, p.limit_amount as previous_amount, coalesce(s.spent, 0)::numeric(20,2) as spent,
			(case when i.limit_amount > 0 then least(100, greatest(0, floor(coalesce(s.spent, 0) * 100 / i.limit_amount))) else 0 end)::int as percent
		from accounts a
		left join budget_items i on i.account_id = a.id
			and i.budget_id = (select id from budgets where workspace_id = a.workspace_id and month_start = ?)
		left join budget_items p on p.account_id = a.id
			and p.budget_id = (select id from budgets where workspace_id = a.workspace_id and month_start = ?)
		left join (
			select e.account_id, sum(e.debit - e.credit) as spent
			from transaction_entries e join transactions t on t.workspace_id = e.workspace_id and t.id = e.transaction_id
			where e.workspace_id = ? and t.status = 'posted' and t.occurred_on >= ? and t.occurred_on < ?
			group by e.account_id) s on s.account_id = a.id
		where a.workspace_id = ? and a.kind = 'expense'
			and (a.archived_at is null or i.limit_amount is not null or coalesce(s.spent, 0) <> 0)
		order by a.display_order, a.created_at, a.id`,
		month, month.AddMonths(-1), workspace, month, month.AddMonths(1), workspace)
	zero := numeric.MustParse("0.00")
	b := Budget{Month: month.String()[:7], Lines: lines, Limit: zero, Spent: zero, Remaining: zero, Unplanned: zero}
	for i := range lines {
		l := &lines[i]
		if l.Limit == nil {
			b.Unplanned = b.Unplanned.Add(l.Spent)
			continue
		}
		remaining := l.Limit.Sub(l.Spent)
		l.Remaining = &remaining
		b.Planned = true
		b.Limit, b.Spent = b.Limit.Add(*l.Limit), b.Spent.Add(l.Spent)
	}
	b.Remaining = b.Limit.Sub(b.Spent)
	return b, err
}

// Editable allows the current month and the next twelve; past budgets stay as they were.
func Editable(ctx context.Context, month date.Date) bool {
	current := calendar.MonthOf(calendar.Today(ctx))
	return !month.Before(current) && !month.After(current.AddMonths(monthsAhead))
}

// Save replaces every limit of the month.
func Save(ctx context.Context, actor int64, workspace uuid.UUID, month date.Date, items []Item) error {
	month = calendar.MonthOf(month)
	if !Editable(ctx, month) {
		return ErrMonth
	}
	highest := numeric.FromInt(999_999_999)
	for _, item := range items {
		if item.Limit.Sign() < 0 || item.Limit.Scale() > 2 || item.Limit.Cmp(highest) > 0 {
			return ErrLimit
		}
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		budget, err := db.SelectOne[uuid.UUID](ctx, `insert into budgets (workspace_id, month_start, updated_by) values (?, ?, ?)
			on conflict (workspace_id, month_start) do update set updated_by = excluded.updated_by, updated_at = now() returning id`,
			workspace, month, actor)
		if err != nil {
			return err
		}
		if _, err := db.Exec(ctx, `delete from budget_items where budget_id = ?`, budget); err != nil {
			return err
		}
		for _, item := range items {
			saved, err := db.Select[uuid.UUID](ctx, `insert into budget_items (budget_id, workspace_id, account_id, limit_amount)
				select ?, workspace_id, id, ? from accounts where id = ? and workspace_id = ? and kind = 'expense'
				on conflict do nothing returning account_id`, budget, item.Limit, item.CategoryID, workspace)
			if err != nil {
				return err
			}
			if len(saved) == 0 {
				return ErrCategory
			}
		}
		return nil
	})
}

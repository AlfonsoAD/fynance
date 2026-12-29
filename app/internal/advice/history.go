package advice

import (
	"context"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"
)

const historyMonths = 3

// history splits the spending of a category. Planned is this month's bills, debt interest, and goal purchases;
// the other amounts leave those out.
type history struct {
	CategoryID uuid.UUID
	Planned    numeric.Decimal
	Current    numeric.Decimal
	Past       numeric.Decimal
	Months     int64 // past months with spending
}

func findHistory(ctx context.Context, workspace uuid.UUID, month date.Date) (map[uuid.UUID]history, error) {
	list, err := db.Select[history](ctx, `
		with monthly as (
			select e.account_id, date_trunc('month', t.occurred_on)::date as month,
				coalesce(sum(e.debit - e.credit) filter (where p.planned), 0) as planned,
				coalesce(sum(e.debit - e.credit) filter (where not p.planned), 0) as chosen
			from transaction_entries e
			join transactions t on t.workspace_id = e.workspace_id and t.id = e.transaction_id
			join accounts a on a.workspace_id = e.workspace_id and a.id = e.account_id
			cross join lateral (select exists (select 1 from occurrence_payments o where o.transaction_id = t.id and o.reversed_at is null)
				or exists (select 1 from debt_payments d where d.interest_transaction_id = t.id and d.reversed_at is null)
				or exists (select 1 from goal_entries g where g.transaction_id = t.id and g.reversed_at is null) as planned) p
			where e.workspace_id = ? and a.kind = 'expense' and t.status = 'posted' and t.occurred_on >= ? and t.occurred_on < ?
			group by e.account_id, date_trunc('month', t.occurred_on)),
		split as (select account_id, planned, chosen, month = ? as current from monthly)
		select account_id as category_id,
			coalesce(sum(planned) filter (where current), 0)::numeric(20,2) as planned,
			coalesce(sum(chosen) filter (where current), 0)::numeric(20,2) as current,
			coalesce(sum(chosen) filter (where not current), 0)::numeric(20,2) as past,
			count(*) filter (where not current and chosen > 0) as months
		from split group by account_id`,
		workspace, month.AddMonths(-historyMonths), month.AddMonths(1), month)
	byCategory := make(map[uuid.UUID]history, len(list))
	for _, h := range list {
		byCategory[h.CategoryID] = h
	}
	return byCategory, err
}

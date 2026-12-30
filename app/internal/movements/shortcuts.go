package movements

import (
	"context"
	"uuid"

	"go.laravel.com/db"

	"app/internal/calendar"
)

type Frequent struct {
	CategoryID uuid.UUID  `json:"category_id"`
	ConceptID  *uuid.UUID `json:"concept_id"`
	AccountID  uuid.UUID  `json:"account_id"`
}

type Note struct {
	CategoryID uuid.UUID `json:"category_id"`
	Text       string    `json:"text"`
}

// Shortcuts come only from what this person recorded, so nobody is offered someone else's notes.
type Shortcuts struct {
	Frequent []Frequent `json:"frequent"`
	Notes    []Note     `json:"notes"`
}

const selectOwn = `
	with own as (
		select t.id, t.concept_id, trim(coalesce(t.memo, '')) as memo, t.occurred_on,
			case when t.kind = 'income' then c.account_id else d.account_id end as category_id,
			case when t.kind = 'income' then d.account_id else c.account_id end as account_id
		from transactions t
		join transaction_entries d on d.workspace_id = t.workspace_id and d.transaction_id = t.id and d.debit > 0
		join transaction_entries c on c.workspace_id = t.workspace_id and c.transaction_id = t.id and c.credit > 0
		where t.workspace_id = ? and t.created_by = ? and t.kind = ? and t.status = 'posted' and t.occurred_on > ?
			and not exists (select 1 from transactions r where r.workspace_id = t.workspace_id and r.reversal_of_id = t.id)
			and not exists (select 1 from occurrence_payments p where p.transaction_id = t.id and p.reversed_at is null)
	)`

func FormShortcuts(ctx context.Context, actor int64, workspace uuid.UUID, kind string) (Shortcuts, error) {
	s := Shortcuts{Frequent: []Frequent{}, Notes: []Note{}}
	if kind != Expense && kind != Income {
		return s, nil
	}
	today := calendar.Today(ctx)
	var err error
	if s.Frequent, err = db.Select[Frequent](ctx, selectOwn+`
		select o.category_id, o.concept_id, o.account_id from own o
		join accounts g on g.id = o.category_id and g.archived_at is null
		join accounts a on a.id = o.account_id and a.archived_at is null
		left join concepts k on k.id = o.concept_id
		where k.archived_at is null
		group by o.category_id, o.concept_id, o.account_id having count(*) > 1
		order by count(*) desc, max(o.id::text) desc limit 4`, workspace, actor, kind, today.AddDays(-60)); err != nil {
		return s, err
	}
	s.Notes, err = db.Select[Note](ctx, selectOwn+`
		select category_id, memo as text from own where memo <> ''
		group by category_id, memo order by count(*) desc, max(id::text) desc limit 100`, workspace, actor, kind, today.AddDays(-180))
	return s, err
}

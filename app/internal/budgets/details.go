package budgets

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/internal/calendar"
)

var ErrDetail = errors.New("budgets: invalid or repeated detail")

// Detail is a named part of a category, such as one subscription. It keeps its identity from month to month.
type Detail struct {
	ID         uuid.UUID        `json:"id"`
	CategoryID uuid.UUID        `json:"-"`
	Name       string           `json:"name"`
	Limit      *numeric.Decimal `json:"limit" db:"limit_amount"`
	Previous   *numeric.Decimal `json:"previous" db:"previous_amount"`
	Spent      numeric.Decimal  `json:"spent"`
	Remaining  *numeric.Decimal `json:"remaining" db:"-"`
}

type DetailItem struct {
	ConceptID  uuid.UUID // empty for a new one
	Name       string
	Limit      numeric.Decimal
	ScheduleID uuid.UUID // the scheduled payment it came from, if any
}

func findDetails(ctx context.Context, workspace uuid.UUID, month date.Date) (map[uuid.UUID][]Detail, error) {
	list, err := db.Select[Detail](ctx, `
		select c.id, c.category_id, c.name, d.limit_amount, p.limit_amount as previous_amount, coalesce(s.spent, 0)::numeric(20,2) as spent
		from concepts c
		left join budget_details d on d.concept_id = c.id
			and d.budget_id = (select id from budgets where workspace_id = c.workspace_id and month_start = ?)
		left join budget_details p on p.concept_id = c.id
			and p.budget_id = (select id from budgets where workspace_id = c.workspace_id and month_start = ?)
		left join (
			select t.concept_id, sum(e.debit - e.credit) as spent
			from transactions t join transaction_entries e on e.workspace_id = t.workspace_id and e.transaction_id = t.id
			join accounts a on a.id = e.account_id and a.kind = 'expense'
			where t.workspace_id = ? and t.concept_id is not null and t.status = 'posted' and t.occurred_on >= ? and t.occurred_on < ?
			group by t.concept_id) s on s.concept_id = c.id
		where c.workspace_id = ? and (d.limit_amount is not null or p.limit_amount is not null or coalesce(s.spent, 0) <> 0)
		order by c.created_at, c.id`,
		month, month.AddMonths(-1), workspace, month, month.AddMonths(1), workspace)
	byCategory := map[uuid.UUID][]Detail{}
	for _, d := range list {
		if d.Limit != nil {
			remaining := d.Limit.Sub(d.Spent)
			d.Remaining = &remaining
		}
		byCategory[d.CategoryID] = append(byCategory[d.CategoryID], d)
	}
	return byCategory, err
}

func checkDetails(items []DetailItem) error {
	seen := map[string]bool{}
	for _, d := range items {
		name := strings.ToLower(strings.TrimSpace(d.Name))
		if name == "" || utf8.RuneCountInString(name) > 60 || seen[name] {
			return ErrDetail
		}
		seen[name] = true
		if !validLimit(d.Limit) {
			return ErrLimit
		}
	}
	return nil
}

func saveDetails(ctx context.Context, workspace, budget, category uuid.UUID, items []DetailItem) error {
	for _, d := range items {
		concept, err := saveConcept(ctx, workspace, category, d)
		if err != nil {
			return err
		}
		if _, err := db.Exec(ctx, `insert into budget_details (budget_id, workspace_id, concept_id, limit_amount) values (?, ?, ?, ?)`,
			budget, workspace, concept, d.Limit); err != nil {
			if db.FailureOf(err) == db.UniqueViolation {
				return ErrDetail
			}
			return err
		}
		if d.ScheduleID != uuid.Nil() {
			if _, err := db.Exec(ctx, `update schedules set concept_id = ? where id = ? and workspace_id = ? and category_id = ?`,
				concept, d.ScheduleID, workspace, category); err != nil {
				return err
			}
		}
	}
	return nil
}

// saveConcept renames by ID. A new line reuses the concept that already has its name, even an archived one.
func saveConcept(ctx context.Context, workspace, category uuid.UUID, d DetailItem) (uuid.UUID, error) {
	name := strings.TrimSpace(d.Name)
	var ids []uuid.UUID
	var err error
	if d.ConceptID != uuid.Nil() {
		ids, err = db.Select[uuid.UUID](ctx, `update concepts set name = ?, archived_at = null
			where id = ? and workspace_id = ? and category_id = ? returning id`, name, d.ConceptID, workspace, category)
	} else {
		ids, err = db.Select[uuid.UUID](ctx, `insert into concepts (workspace_id, category_id, name)
			select workspace_id, id, ? from accounts where id = ? and workspace_id = ? and subtype = 'category' and kind = 'expense'
			on conflict (category_id, lower(name)) do update set name = excluded.name, archived_at = null returning id`, name, category, workspace)
	}
	if err != nil && db.FailureOf(err) == db.UniqueViolation {
		return uuid.Nil(), ErrDetail
	}
	if err != nil {
		return uuid.Nil(), err
	}
	if len(ids) == 0 {
		return uuid.Nil(), ErrCategory
	}
	return ids[0], nil
}

// retire stops offering details that left every budget from this month on. What was spent on them stays.
func retire(ctx context.Context, workspace uuid.UUID, dropped []uuid.UUID) error {
	_, err := db.Exec(ctx, `update concepts c set archived_at = now() where c.workspace_id = ? and c.id = any(?::uuid[]) and c.archived_at is null
		and not exists (select 1 from budget_details d join budgets b on b.id = d.budget_id where d.concept_id = c.id and b.month_start >= ?)`,
		workspace, dropped, calendar.MonthOf(calendar.Today(ctx)))
	return err
}

func validLimit(n numeric.Decimal) bool {
	return n.Sign() >= 0 && n.Scale() <= 2 && n.Cmp(numeric.FromInt(999_999_999)) <= 0
}

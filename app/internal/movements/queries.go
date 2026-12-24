package movements

import (
	"context"
	"strings"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/internal/calendar"
	"app/internal/goals"
)

type Movement struct {
	ID           uuid.UUID       `json:"id"`
	Kind         string          `json:"kind"`
	OccurredOn   date.Date       `json:"occurred_on"`
	Memo         string          `json:"memo"`
	AuthorID     int64           `json:"-"`
	Author       string          `json:"author"`
	Amount       numeric.Decimal `json:"amount"`
	DebitID      uuid.UUID       `json:"debit_id"`
	DebitName    string          `json:"debit_name"`
	CreditID     uuid.UUID       `json:"credit_id"`
	CreditName   string          `json:"credit_name"`
	ConceptID    *uuid.UUID      `json:"concept_id"`
	Concept      string          `json:"concept"`
	GoalID       *uuid.UUID      `json:"goal_id"`
	Goal         string          `json:"goal"`
	Canceled     bool            `json:"canceled"`
	CancelReason string          `json:"cancel_reason"`
	Corrected    bool            `json:"corrected"`
	Replaces     *uuid.UUID      `json:"replaces"`
	Contributor  string          `json:"contributor"`
	HouseholdID  *uuid.UUID      `json:"household_id"`
	ReplacedBy   *uuid.UUID      `json:"replaced_by"`
	DebtID       *uuid.UUID      `json:"debt_id"`
}

// Type returns the form that can edit the movement, or "" when it can't be edited by hand.
func (m Movement) Type() string {
	switch m.Kind {
	case "card_payment":
		return Transfer
	case Expense, Income, Transfer, Refund:
		return m.Kind
	}
	return ""
}

type Filter struct {
	Search    string
	Direction string
	Month     string
	Account   uuid.UUID
	From, To  *date.Date
	Unlinked  bool // expenses still in force that aren't tied to a due payment
	All       bool // includes versions replaced by a correction
	Limit     int
	Offset    int
}

const selectMovements = `
	select t.id, t.kind, t.occurred_on, coalesce(t.memo, '') as memo, t.created_by as author_id, u.name as author,
		d.debit as amount, da.id as debit_id, da.name as debit_name, ca.id as credit_id, ca.name as credit_name,
		exists (select 1 from transactions r where r.workspace_id = t.workspace_id and r.reversal_of_id = t.id) as canceled,
		coalesce((select r.memo from transactions r where r.workspace_id = t.workspace_id and r.reversal_of_id = t.id), '') as cancel_reason,
		t.replaces_id is not null as corrected, t.replaces_id as replaces,
		(select p.id from transactions p where p.workspace_id = t.workspace_id and p.replaces_id = t.id) as replaced_by,
		t.concept_id, coalesce(k.name, '') as concept, gl.id as goal_id, coalesce(gl.name, '') as goal,
		coalesce(cu.name, '') as contributor, c1.workspace_id as household_id,
		coalesce((select x.id from debts x where x.account_id in (da.id, ca.id)), (select p.debt_id from debt_payments p where p.interest_transaction_id = t.id)) as debt_id
	from transactions t
	left join concepts k on k.id = t.concept_id
	left join goals gl on t.kind in ('expense','refund','transfer') and gl.id = (select ge.goal_id from goal_entries ge where ge.transaction_id = t.id and ge.reversed_at is null limit 1)
	left join contributions c1 on t.kind = 'contribution' and t.id in (c1.family_transaction_id, c1.personal_transaction_id)
	left join workspace_members cm on cm.id = c1.member_id
	left join users cu on cu.id = cm.user_id
	join users u on u.id = t.created_by
	join transaction_entries d on d.workspace_id = t.workspace_id and d.transaction_id = t.id and d.debit > 0
	join transaction_entries c on c.workspace_id = t.workspace_id and c.transaction_id = t.id and c.credit > 0
	join accounts da on da.workspace_id = d.workspace_id and da.id = d.account_id
	join accounts ca on ca.workspace_id = c.workspace_id and ca.id = c.account_id
	where t.workspace_id = ? and t.status = 'posted' and t.kind <> 'reversal'`

const notReplaced = ` and not exists (select 1 from transactions p where p.workspace_id = t.workspace_id and p.replaces_id = t.id)`

func Find(ctx context.Context, workspace, id uuid.UUID) (Movement, error) {
	return db.SelectOne[Movement](ctx, selectMovements+` and t.id = ?`, workspace, id)
}

func List(ctx context.Context, workspace uuid.UUID, f Filter) ([]Movement, error) {
	query, args := selectMovements, []any{workspace}
	if !f.All {
		query += notReplaced
	}
	if f.Unlinked {
		query += ` and t.kind = 'expense' and not exists (select 1 from transactions r where r.workspace_id = t.workspace_id and r.reversal_of_id = t.id)
			and not exists (select 1 from occurrence_payments p where p.transaction_id = t.id and p.reversed_at is null)`
	}
	if f.From != nil {
		query += ` and t.occurred_on >= ?`
		args = append(args, *f.From)
	}
	if f.To != nil {
		query += ` and t.occurred_on <= ?`
		args = append(args, *f.To)
	}
	switch f.Direction {
	case "out":
		query += ` and da.kind = 'expense'`
	case "in":
		query += ` and (ca.kind = 'income' or t.kind = 'refund')`
	}
	if f.Account != uuid.Nil() {
		query += ` and ? in (da.id, ca.id)`
		args = append(args, f.Account)
	}
	if first, err := date.Parse(f.Month + "-01"); err == nil {
		query += ` and t.occurred_on >= ? and t.occurred_on < ?`
		args = append(args, first, first.AddMonths(1))
	}
	if f.Search != "" {
		query += ` and strpos(translate(lower(concat_ws(' ', da.name, ca.name, t.memo, k.name, u.name, cu.name)), 'áéíóúü', 'aeiouu'), translate(lower(?), 'áéíóúü', 'aeiouu')) > 0`
		args = append(args, strings.TrimSpace(f.Search))
	}
	return db.Select[Movement](ctx, query+` order by t.occurred_on desc, t.id desc limit nullif(?, 0) offset ?`, append(args, f.Limit, f.Offset)...)
}

func Months(ctx context.Context, workspace uuid.UUID) ([]string, error) {
	return db.Select[string](ctx, `select distinct to_char(occurred_on, 'YYYY-MM') as month from transactions
		where workspace_id = ? and status = 'posted' order by month desc`, workspace)
}

type MonthSummary struct {
	In        numeric.Decimal `json:"in"`
	Out       numeric.Decimal `json:"out"`
	Debts     numeric.Decimal `json:"debts"` // principal paid, which isn't spending
	SpentDays []int64         `json:"spent_days"`
}

func Month(ctx context.Context, workspace uuid.UUID) (MonthSummary, error) {
	today := calendar.Today(ctx)
	first := date.Date{Year: today.Year, Month: today.Month, Day: 1}
	type day struct {
		Day   int64
		In    numeric.Decimal
		Out   numeric.Decimal
		Debts numeric.Decimal
	}
	days, err := db.Select[day](ctx, `
		select extract(day from t.occurred_on)::bigint as day,
			coalesce(sum(e.credit - e.debit) filter (where a.kind = 'income'), 0)::numeric(20,2) as "in",
			coalesce(sum(e.debit - e.credit) filter (where a.kind = 'expense'), 0)::numeric(20,2) as out,
			coalesce(sum(e.debit - e.credit) filter (where a.subtype = 'debt' and coalesce(o.kind, t.kind) = 'debt_payment'), 0)::numeric(20,2) as debts
		from transactions t
		left join transactions o on o.workspace_id = t.workspace_id and o.id = t.reversal_of_id
		join transaction_entries e on e.workspace_id = t.workspace_id and e.transaction_id = t.id
		join accounts a on a.workspace_id = e.workspace_id and a.id = e.account_id
		where t.workspace_id = ? and t.status = 'posted' and t.occurred_on >= ? and t.occurred_on <= ?
		group by t.occurred_on order by t.occurred_on`, workspace, first, today)
	summary := MonthSummary{In: numeric.MustParse("0.00"), Out: numeric.MustParse("0.00"), Debts: numeric.MustParse("0.00"), SpentDays: []int64{}}
	for _, d := range days {
		summary.In, summary.Out = summary.In.Add(d.In), summary.Out.Add(d.Out)
		summary.Debts = summary.Debts.Add(d.Debts)
		if d.Out.Sign() > 0 {
			summary.SpentDays = append(summary.SpentDays, d.Day)
		}
	}
	return summary, err
}

type Option struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	Kind string    `json:"kind"`
}

type ConceptOption struct {
	ID         uuid.UUID `json:"id"`
	Name       string    `json:"name"`
	CategoryID uuid.UUID `json:"category_id"`
}

// GoalOption is an open goal that holds or has used money of this workspace.
type GoalOption struct {
	ID   uuid.UUID       `json:"id"`
	Name string          `json:"name"`
	Held numeric.Decimal `json:"held"`
	Used numeric.Decimal `json:"used"`
}

type Options struct {
	Accounts   []Option        `json:"accounts"`
	Categories []Option        `json:"categories"`
	Concepts   []ConceptOption `json:"concepts"`
	Goals      []GoalOption    `json:"goals"`
	Holdings   []goals.Holding `json:"holdings"`
	LastUsed   *uuid.UUID      `json:"last_used"`
}

// FormOptions lists what the form offers: most used categories first, and the account this person used last.
func FormOptions(ctx context.Context, actor int64, workspace uuid.UUID) (Options, error) {
	var o Options
	var err error
	if o.Accounts, err = db.Select[Option](ctx, `select id, name, kind from accounts where workspace_id = ? and subtype in ('cash','bank','savings','credit')
		and archived_at is null order by is_liquid desc, display_order, created_at, id`, workspace); err != nil {
		return o, err
	}
	if o.Categories, err = db.Select[Option](ctx, `
		select a.id, a.name, a.kind from accounts a
		left join (select e.account_id, count(*) as uses from transaction_entries e
			join transactions t on t.workspace_id = e.workspace_id and t.id = e.transaction_id
			where e.workspace_id = ? and t.kind in ('expense','income') and t.occurred_on > ?
			group by e.account_id) used on used.account_id = a.id
		where a.workspace_id = ? and a.subtype = 'category' and a.archived_at is null
		order by coalesce(used.uses, 0) desc, a.display_order, a.created_at, a.id`,
		workspace, calendar.Today(ctx).AddDays(-60), workspace); err != nil {
		return o, err
	}
	if o.Concepts, err = db.Select[ConceptOption](ctx, `select id, name, category_id from concepts
		where workspace_id = ? and archived_at is null order by lower(name), id`, workspace); err != nil {
		return o, err
	}
	if o.Goals, err = db.Select[GoalOption](ctx, `select g.id, g.name, sum(b.held)::numeric(20,2) as held, sum(b.used)::numeric(20,2) as used from goal_balances b join goals g on g.id = b.goal_id
		where b.account_workspace_id = ? and not b.closed group by g.id having sum(b.held) > 0 or sum(b.used) > 0 order by g.target_on nulls last, g.id`, workspace); err != nil {
		return o, err
	}
	if o.Holdings, err = goals.Holdings(ctx, workspace); err != nil {
		return o, err
	}
	last, err := db.Select[uuid.UUID](ctx, `
		select a.id from transactions t
		join transaction_entries e on e.workspace_id = t.workspace_id and e.transaction_id = t.id and e.credit > 0
		join accounts a on a.workspace_id = e.workspace_id and a.id = e.account_id
		where t.workspace_id = ? and t.created_by = ? and t.kind = 'expense' and a.archived_at is null
		order by t.id desc limit 1`, workspace, actor)
	if len(last) > 0 {
		o.LastUsed = &last[0]
	}
	return o, err
}

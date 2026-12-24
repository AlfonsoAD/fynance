package bills

import (
	"context"
	"strings"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/internal/calendar"
	"app/internal/movements"
)

type Occurrence struct {
	ID         uuid.UUID       `json:"id"`
	ScheduleID uuid.UUID       `json:"schedule_id"`
	Name       string          `json:"name"`
	DueOn      date.Date       `json:"due_on"`
	Currency   string          `json:"currency"`
	Amount     numeric.Decimal `json:"amount"`
	Paid       numeric.Decimal `json:"paid"`
	Remaining  numeric.Decimal `json:"remaining"`
	PaidOn     *date.Date      `json:"paid_on"`
	CategoryID uuid.UUID       `json:"-"`
	DebtID     *uuid.UUID      `json:"debt_id"`
	ConceptID  *uuid.UUID      `json:"-"`
	Concept    string          `json:"-"`
	Skipped    bool            `json:"skipped"`
}

const selectOccurrences = `
	select o.id, o.schedule_id, s.name, o.due_on, o.currency, o.expected_amount as amount, p.paid,
		(o.expected_amount - p.paid)::numeric(20,2) as remaining, p.paid_on, s.category_id, s.debt_id, k.id as concept_id, coalesce(k.name, '') as concept, o.cancelled_at is not null as skipped
	from scheduled_occurrences o
	join schedules s on s.id = o.schedule_id
	left join concepts k on k.id = s.concept_id and k.archived_at is null
	cross join lateral (select coalesce(sum(p.applied_amount), 0)::numeric(20,2) as paid, max(t.occurred_on) as paid_on
		from occurrence_payments p join transactions t on t.id = p.transaction_id
		where p.occurrence_id = o.id and p.reversed_at is null) p
	where o.workspace_id = ?`

// Open lists what is still owed, overdue first, up to the horizon.
func Open(ctx context.Context, workspace uuid.UUID) ([]Occurrence, error) {
	return db.Select[Occurrence](ctx, selectOccurrences+stillOwed+` and o.cancelled_at is null and p.paid < o.expected_amount and o.due_on <= ?
		order by o.due_on, lower(s.name), o.id`, workspace, calendar.Today(ctx).AddDays(horizonDays))
}

func RecentlyPaid(ctx context.Context, workspace uuid.UUID) ([]Occurrence, error) {
	return db.Select[Occurrence](ctx, selectOccurrences+` and p.paid >= o.expected_amount and p.paid_on >= ?
		order by p.paid_on desc, o.id desc limit 30`, workspace, calendar.Today(ctx).AddDays(-31))
}

func Find(ctx context.Context, workspace, id uuid.UUID) (Occurrence, error) {
	return db.SelectOne[Occurrence](ctx, selectOccurrences+` and o.id = ?`, workspace, id)
}

type Payment struct {
	ID         uuid.UUID       `json:"id"`
	MovementID uuid.UUID       `json:"movement_id"`
	OccurredOn date.Date       `json:"occurred_on"`
	Account    string          `json:"account"`
	Amount     numeric.Decimal `json:"amount"`
	Applied    numeric.Decimal `json:"applied"`
}

func Payments(ctx context.Context, workspace, occurrence uuid.UUID) ([]Payment, error) {
	return db.Select[Payment](ctx, `select p.id, t.id as movement_id, t.occurred_on, a.name as account, e.credit as amount, p.applied_amount as applied
		from occurrence_payments p join transactions t on t.id = p.transaction_id
		join transaction_entries e on e.transaction_id = t.id and e.credit > 0 join accounts a on a.id = e.account_id
		where p.workspace_id = ? and p.occurrence_id = ? and p.reversed_at is null order by t.occurred_on, p.id`, workspace, occurrence)
}

// Candidates are recent expenses not yet tied to a due payment.
func Candidates(ctx context.Context, workspace uuid.UUID) ([]movements.Movement, error) {
	list, err := movements.List(ctx, workspace, movements.Filter{Direction: "out", Unlinked: true, Limit: 30})
	return list, err
}

// Settlement says how much of the due payment is covered, in its own currency.
// Settles closes it even when the real bill came out lower. Applied is required for dollars.
type Settlement struct {
	Settles bool
	Applied numeric.Decimal
}

type Expense struct {
	Amount    numeric.Decimal
	AccountID uuid.UUID
	GoalID    uuid.UUID
	Date      date.Date
}

func Pay(ctx context.Context, actor int64, workspace, key, occurrence uuid.UUID, e Expense, s Settlement) error {
	return db.TransactionWithAttempts(ctx, 3, func(ctx context.Context) error {
		o, err := lock(ctx, workspace, occurrence)
		if err != nil {
			return err
		}
		if o.DebtID != nil {
			return ErrDebt
		}
		in := movements.Input{Type: movements.Expense, Amount: e.Amount, AccountID: e.AccountID, CategoryID: o.CategoryID, GoalID: e.GoalID, Date: e.Date, Memo: o.Name}
		if o.ConceptID != nil {
			in.ConceptID = *o.ConceptID
			if strings.EqualFold(o.Concept, o.Name) {
				in.Memo = ""
			}
		}
		id, err := movements.Record(ctx, actor, workspace, key, in)
		if err != nil {
			return err
		}
		repeated, err := db.SelectOne[bool](ctx, `select exists (select 1 from occurrence_payments where transaction_id = ? and occurrence_id = ?)`, id, o.ID)
		if err != nil || repeated {
			return err
		}
		return o.settle(ctx, workspace, id, e.Amount, s)
	})
}

// Link ties an expense that was already recorded, so the money isn't counted twice.
func Link(ctx context.Context, workspace, occurrence, movement uuid.UUID, s Settlement) error {
	return db.TransactionWithAttempts(ctx, 3, func(ctx context.Context) error {
		o, err := lock(ctx, workspace, occurrence)
		if err != nil {
			return err
		}
		if o.DebtID != nil {
			return ErrDebt
		}
		if _, err := db.Select[uuid.UUID](ctx, `select id from transactions where id = ? and workspace_id = ? for update`, movement, workspace); err != nil {
			return err
		}
		amount, err := db.Select[numeric.Decimal](ctx, `select e.credit from transactions t
			join transaction_entries e on e.transaction_id = t.id and e.credit > 0
			where t.id = ? and t.workspace_id = ? and t.kind = 'expense' and t.status = 'posted'
			and not exists (select 1 from transactions r where r.workspace_id = t.workspace_id and r.reversal_of_id = t.id)
			and not exists (select 1 from occurrence_payments p where p.transaction_id = t.id and p.reversed_at is null)`, movement, workspace)
		if err != nil {
			return err
		}
		if len(amount) != 1 {
			return ErrMovement
		}
		return o.settle(ctx, workspace, movement, amount[0], s)
	})
}

// Unlink frees the due payment and leaves the expense as it was.
func Unlink(ctx context.Context, workspace, occurrence, payment uuid.UUID) error {
	_, err := db.SelectOne[uuid.UUID](ctx, `update occurrence_payments set reversed_at = now()
		where id = ? and occurrence_id = ? and workspace_id = ? and reversed_at is null
		and not exists (select 1 from scheduled_occurrences o join schedules s on s.id = o.schedule_id where o.id = occurrence_id and s.debt_id is not null) returning id`, payment, occurrence, workspace)
	return err
}

func Skip(ctx context.Context, workspace, occurrence uuid.UUID) error {
	return db.TransactionWithAttempts(ctx, 3, func(ctx context.Context) error {
		o, err := lock(ctx, workspace, occurrence)
		if err != nil {
			return err
		}
		if o.Paid.Sign() > 0 {
			return ErrPaid
		}
		_, err = db.Exec(ctx, `update scheduled_occurrences set cancelled_at = now() where id = ?`, o.ID)
		return err
	})
}

func (o Occurrence) settle(ctx context.Context, workspace, movement uuid.UUID, amount numeric.Decimal, s Settlement) error {
	if o.Skipped || o.Remaining.Sign() <= 0 {
		return ErrSettled
	}
	applied := s.Applied
	if o.Currency == "MXN" {
		applied = amount
		if s.Settles || applied.Cmp(o.Remaining) > 0 {
			applied = o.Remaining
		}
	}
	if applied.Sign() <= 0 {
		return ErrAmount
	}
	if applied.Cmp(o.Remaining) > 0 {
		return ErrApplied
	}
	_, err := db.Exec(ctx, `insert into occurrence_payments (workspace_id, occurrence_id, transaction_id, applied_amount) values (?, ?, ?, ?)`,
		workspace, o.ID, movement, applied)
	return err
}

func lock(ctx context.Context, workspace, id uuid.UUID) (Occurrence, error) {
	if _, err := db.SelectOne[uuid.UUID](ctx, `select id from scheduled_occurrences where id = ? and workspace_id = ? for update`, id, workspace); err != nil {
		return Occurrence{}, err
	}
	return Find(ctx, workspace, id)
}

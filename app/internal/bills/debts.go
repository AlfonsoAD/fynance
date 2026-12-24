package bills

import (
	"context"
	"slices"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"
)

// Installments of a debt are due payments too, but only the debt knows how to pay them.
// Lock order: debt, due payment, accounts.

const stillOwed = ` and (s.debt_id is null or exists (select 1 from debt_balances b where b.debt_id = s.debt_id and b.balance > 0))`

// OpenForDebt lists the installments that a payment can cover, oldest first.
func OpenForDebt(ctx context.Context, workspace, debt uuid.UUID) ([]Occurrence, error) {
	open, err := Open(ctx, workspace)
	list := []Occurrence{}
	for _, o := range open {
		if o.DebtID != nil && *o.DebtID == debt {
			list = append(list, o)
		}
	}
	return list, err
}

func LockDebtDue(ctx context.Context, workspace, debt, occurrence uuid.UUID) error {
	o, err := lock(ctx, workspace, occurrence)
	if err == nil && (o.DebtID == nil || *o.DebtID != debt) {
		err = ErrMovement
	}
	return err
}

func SettleDebt(ctx context.Context, workspace, occurrence, movement uuid.UUID, amount numeric.Decimal) error {
	o, err := Find(ctx, workspace, occurrence)
	if err != nil {
		return err
	}
	if amount.Cmp(o.Remaining) > 0 {
		amount = o.Remaining
	}
	return o.settle(ctx, workspace, movement, amount, Settlement{Applied: amount})
}

func MoveDebtPayment(ctx context.Context, workspace, from, to uuid.UUID) error {
	_, err := db.Exec(ctx, `update occurrence_payments set transaction_id = ? where workspace_id = ? and transaction_id = ? and reversed_at is null`, to, workspace, from)
	return err
}

func ReleaseDebtPayment(ctx context.Context, workspace, movement uuid.UUID) error {
	_, err := db.Exec(ctx, `update occurrence_payments set reversed_at = now() where workspace_id = ? and transaction_id = ? and reversed_at is null`, workspace, movement)
	return err
}

// NextUnpaid is the next date someone still has to pay, skipping the ones paid ahead of time.
func (s Schedule) NextUnpaid(ctx context.Context) (*date.Date, error) {
	settled, err := db.Select[date.Date](ctx, `select o.due_on from scheduled_occurrences o where o.schedule_id = ? and (o.cancelled_at is not null
		or o.expected_amount <= (select coalesce(sum(p.applied_amount), 0) from occurrence_payments p where p.occurrence_id = o.id and p.reversed_at is null))`, s.ID)
	next := s.NextOn
	for next != nil && slices.Contains(settled, *next) {
		next = s.next(next.AddDays(1))
	}
	return next, err
}

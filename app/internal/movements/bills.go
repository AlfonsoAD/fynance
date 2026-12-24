package movements

import (
	"context"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/numeric"
)

// lockBill takes the due payment before the accounts, the same order used when paying it.
func lockBill(ctx context.Context, workspace, movement uuid.UUID) error {
	_, err := db.Select[uuid.UUID](ctx, `select o.id from scheduled_occurrences o join occurrence_payments p on p.occurrence_id = o.id
		where p.workspace_id = ? and p.transaction_id = ? and p.reversed_at is null for update of o`, workspace, movement)
	return err
}

// releaseBill makes a due payment pending again when its expense is canceled.
func releaseBill(ctx context.Context, workspace, movement uuid.UUID) (*billPayment, error) {
	released, err := db.Select[billPayment](ctx, `update occurrence_payments set reversed_at = now()
		where workspace_id = ? and transaction_id = ? and reversed_at is null returning occurrence_id, applied_amount as applied`, workspace, movement)
	if err != nil || len(released) == 0 {
		return nil, err
	}
	return &released[0], nil
}

type billPayment struct {
	OccurrenceID uuid.UUID
	Applied      numeric.Decimal
}

// moveBill carries the payment to the corrected expense. If it covered exactly what was spent, it follows the new amount.
func moveBill(ctx context.Context, workspace uuid.UUID, original Movement, replacement uuid.UUID, in Input) error {
	payment, err := releaseBill(ctx, workspace, original.ID)
	if err != nil || payment == nil || in.Type != Expense {
		return err
	}
	_, err = db.Exec(ctx, `insert into occurrence_payments (workspace_id, occurrence_id, transaction_id, applied_amount)
		select o.workspace_id, o.id, ?::uuid, case when o.currency = 'MXN' and ?::numeric = ?::numeric then least(?::numeric, pending.amount) else ?::numeric end
		from scheduled_occurrences o cross join lateral (select o.expected_amount - coalesce(sum(p.applied_amount), 0) as amount
			from occurrence_payments p where p.occurrence_id = o.id and p.reversed_at is null) pending
		where o.id = ? and pending.amount > 0`,
		replacement, payment.Applied, original.Amount, in.Amount, payment.Applied, payment.OccurrenceID)
	return err
}

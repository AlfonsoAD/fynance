// Package reconciliations compares an account with the real balance and explains any difference with an adjustment.
package reconciliations

import (
	"context"
	"errors"
	"strings"
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/internal/calendar"
	"app/internal/ledger"
)

var (
	ErrDate    = errors.New("reconciliations: invalid date")
	ErrReason  = errors.New("reconciliations: a difference needs a reason")
	ErrChanged = errors.New("reconciliations: the balance changed meanwhile")
)

type Reconciliation struct {
	ID        uuid.UUID       `json:"id"`
	AsOf      date.Date       `json:"as_of"`
	Book      numeric.Decimal `json:"book" db:"book_balance_before"`
	Observed  numeric.Decimal `json:"observed" db:"observed_balance"`
	Note      string          `json:"note"`
	Author    string          `json:"author"`
	CreatedAt time.Time       `json:"-"`
}

type Check struct {
	AccountID uuid.UUID
	AsOf      date.Date
	Observed  numeric.Decimal
	Book      numeric.Decimal // the balance the person was looking at
	Note      string
}

func Recent(ctx context.Context, workspace, account uuid.UUID) ([]Reconciliation, error) {
	return db.Select[Reconciliation](ctx, `select r.id, r.as_of, r.book_balance_before, r.observed_balance, coalesce(r.note, '') as note, u.name as author, r.created_at
		from reconciliations r join users u on u.id = r.reconciled_by
		where r.workspace_id = ? and r.account_id = ? order by r.created_at desc, r.id desc limit 24`, workspace, account)
}

// Since is the first day the account has a balance to compare.
func Since(ctx context.Context, workspace, account uuid.UUID) (date.Date, error) {
	return db.SelectOne[date.Date](ctx, `select coalesce(min(t.occurred_on), ?::date) from transaction_entries e
		join transactions t on t.id = e.transaction_id where e.workspace_id = ? and e.account_id = ?`, calendar.Today(ctx), workspace, account)
}

func Record(ctx context.Context, actor int64, workspace, key uuid.UUID, c Check) error {
	return db.TransactionWithAttempts(ctx, 3, func(ctx context.Context) error {
		kind, err := db.SelectOne[string](ctx, `select kind from accounts where id = ? and workspace_id = ? and subtype in ('cash','bank','savings','credit')
			and archived_at is null for update`, c.AccountID, workspace)
		if err != nil {
			return err
		}
		repeated, err := db.SelectOne[bool](ctx, `select exists (select 1 from reconciliations where reconciled_by = ? and request_key = ? and account_id = ?)`,
			actor, key, c.AccountID)
		if err != nil || repeated {
			return err
		}
		since, err := Since(ctx, workspace, c.AccountID)
		if err != nil {
			return err
		}
		if c.AsOf.Before(since) || c.AsOf.After(calendar.Today(ctx)) {
			return ErrDate
		}
		book, err := ledger.Balance(ctx, workspace, c.AccountID, c.AsOf)
		if err != nil {
			return err
		}
		if !book.Equal(c.Book) {
			return ErrChanged
		}
		adjustment, err := adjust(ctx, actor, workspace, key, kind, book, c)
		if err != nil {
			return err
		}
		_, err = db.Exec(ctx, `insert into reconciliations (workspace_id, account_id, request_key, as_of, book_balance_before, observed_balance, adjustment_tx_id, note, reconciled_by)
			values (?, ?, ?, ?, ?, ?, ?, nullif(?, ''), ?)`, workspace, c.AccountID, key, c.AsOf, book, c.Observed, adjustment, strings.TrimSpace(c.Note), actor)
		return err
	})
}

func adjust(ctx context.Context, actor int64, workspace, key uuid.UUID, kind string, book numeric.Decimal, c Check) (*uuid.UUID, error) {
	difference := c.Observed.Sub(book)
	if difference.IsZero() {
		return nil, nil
	}
	if strings.TrimSpace(c.Note) == "" {
		return nil, ErrReason
	}
	equity, err := db.SelectOne[uuid.UUID](ctx, `select id from accounts where workspace_id = ? and subtype = 'adjustment'`, workspace)
	if err != nil {
		return nil, err
	}
	debit, credit := c.AccountID, equity
	if (kind == "liability") != (difference.Sign() < 0) {
		debit, credit = credit, debit
	}
	ids, err := ledger.Post(ctx, actor, key, "account.adjust", ledger.Movement{
		WorkspaceID: workspace, Kind: "adjustment", OccurredOn: c.AsOf, Memo: strings.TrimSpace(c.Note),
		Lines: []ledger.Line{ledger.Debit(debit, difference.Abs()), ledger.Credit(credit, difference.Abs())},
	})
	if err != nil {
		return nil, err
	}
	return &ids[0], nil
}

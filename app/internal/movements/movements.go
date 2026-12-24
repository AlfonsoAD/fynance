// Package movements records and corrects the expenses, income, and transfers people enter.
package movements

import (
	"context"
	"errors"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/internal/calendar"
	"app/internal/goals"
	"app/internal/ledger"
)

const (
	Expense  = "expense"
	Income   = "income"
	Transfer = "transfer"
	Refund   = "refund"
)

var (
	ErrAmount      = errors.New("movements: amount must be positive")
	ErrDate        = errors.New("movements: date is in the future")
	ErrAccount     = errors.New("movements: invalid account")
	ErrCategory    = errors.New("movements: invalid category")
	ErrConcept     = errors.New("movements: invalid detail")
	ErrSameAccount = errors.New("movements: accounts must differ")
	ErrClosed      = errors.New("movements: already corrected or canceled")
	ErrNotEditable = errors.New("movements: this kind can't be changed here")
	ErrArchived    = errors.New("movements: an account is archived")
)

type Input struct {
	Type       string
	Amount     numeric.Decimal
	AccountID  uuid.UUID
	CategoryID uuid.UUID
	ConceptID  uuid.UUID // optional part of the category
	GoalID     uuid.UUID // optional goal whose money is used, returned, or moved
	ToID       uuid.UUID
	Date       date.Date
	Memo       string
}

func Record(ctx context.Context, actor int64, workspace, key uuid.UUID, in Input) (uuid.UUID, error) {
	movement, err := build(ctx, workspace, in)
	if err != nil {
		return uuid.Nil(), err
	}
	goal := in.goal(movement.Kind)
	if goal == uuid.Nil() {
		ids, err := ledger.Post(ctx, actor, key, "movement.record", movement)
		if err != nil {
			return uuid.Nil(), err
		}
		return ids[0], nil
	}
	return db.TransactionValueWithAttempts(ctx, 3, func(ctx context.Context) (uuid.UUID, error) {
		if err := goals.Lock(ctx, goal); err != nil {
			return uuid.Nil(), err
		}
		ids, err := ledger.Post(ctx, actor, key, "movement.record:"+goal.String(), movement)
		if err != nil {
			return uuid.Nil(), err
		}
		return ids[0], goals.Attach(ctx, actor, workspace, goal, in.tie(movement.Kind, ids[0]))
	})
}

// Correct reverses the original on its own date and posts the replacement in the same transaction.
func Correct(ctx context.Context, actor int64, workspace, key uuid.UUID, original Movement, in Input) (uuid.UUID, error) {
	reversal, err := reverse(workspace, original, "")
	if err != nil {
		return uuid.Nil(), err
	}
	replacement, err := build(ctx, workspace, in)
	if err != nil {
		return uuid.Nil(), err
	}
	replacement.Replaces = &original.ID
	goal := in.goal(replacement.Kind)
	id, err := db.TransactionValueWithAttempts(ctx, 3, func(ctx context.Context) (uuid.UUID, error) {
		if err := lockBill(ctx, workspace, original.ID); err != nil {
			return uuid.Nil(), err
		}
		used, err := goals.UsedBy(ctx, workspace, original.ID)
		if err != nil {
			return uuid.Nil(), err
		}
		if err := goals.Lock(ctx, used, goal); err != nil {
			return uuid.Nil(), err
		}
		operation := "movement.correct"
		if goal != uuid.Nil() {
			operation += ":" + goal.String()
		}
		ids, err := ledger.Post(ctx, actor, key, operation, reversal, replacement)
		if err != nil {
			return uuid.Nil(), err
		}
		id, err := db.SelectOne[uuid.UUID](ctx, `select id from transactions where workspace_id = ? and replaces_id = ? and id in (?, ?)`,
			workspace, original.ID, ids[0], ids[1])
		if err != nil {
			return id, err
		}
		if err := goals.Restore(ctx, workspace, original.ID); err != nil {
			return id, err
		}
		if goal != uuid.Nil() {
			tie := in.tie(replacement.Kind, id)
			tie.Correcting = used == goal
			if err := goals.Attach(ctx, actor, workspace, goal, tie); err != nil {
				return id, err
			}
		}
		if err := goals.CheckNotTaken(ctx, workspace, used); err != nil {
			return id, err
		}
		return id, moveBill(ctx, workspace, original, id, in)
	})
	return id, closedError(err)
}

func Cancel(ctx context.Context, actor int64, workspace, key uuid.UUID, original Movement, reason string) error {
	reversal, err := reverse(workspace, original, reason)
	if err != nil {
		return err
	}
	return closedError(db.TransactionWithAttempts(ctx, 3, func(ctx context.Context) error {
		if err := lockBill(ctx, workspace, original.ID); err != nil {
			return err
		}
		used, err := goals.UsedBy(ctx, workspace, original.ID)
		if err != nil {
			return err
		}
		if err := goals.Lock(ctx, used); err != nil {
			return err
		}
		if _, err := ledger.Post(ctx, actor, key, "movement.cancel", reversal); err != nil {
			return err
		}
		if err := goals.Restore(ctx, workspace, original.ID); err != nil {
			return err
		}
		if err := goals.CheckNotTaken(ctx, workspace, used); err != nil {
			return err
		}
		_, err = releaseBill(ctx, workspace, original.ID)
		return err
	}))
}

// goal ignores the choice for income and card payments, which never change what is set aside.
func (in Input) goal(kind string) uuid.UUID {
	if kind != Expense && kind != Refund && kind != Transfer {
		return uuid.Nil()
	}
	return in.GoalID
}

func (in Input) tie(kind string, movement uuid.UUID) goals.Movement {
	return goals.Movement{ID: movement, Kind: kind, AccountID: in.AccountID, ToID: in.ToID, Amount: in.Amount, Date: in.Date}
}

func build(ctx context.Context, workspace uuid.UUID, in Input) (ledger.Movement, error) {
	m := ledger.Movement{WorkspaceID: workspace, Kind: in.Type, OccurredOn: in.Date, Memo: in.Memo}
	if in.Amount.Sign() <= 0 {
		return m, ErrAmount
	}
	if in.Date.After(calendar.Today(ctx)) {
		return m, ErrDate
	}
	account, err := kindOf(ctx, workspace, in.AccountID)
	if err != nil {
		return m, err
	}
	acceptsCard := in.Type == Expense || in.Type == Refund
	if account != "asset" && (account != "liability" || !acceptsCard) {
		return m, ErrAccount
	}

	debit, credit := in.CategoryID, in.AccountID
	switch in.Type {
	case Expense, Income, Refund:
		category, err := kindOf(ctx, workspace, in.CategoryID)
		if err != nil {
			return m, err
		}
		want := in.Type
		if in.Type == Refund {
			want = Expense
		}
		if category != want {
			return m, ErrCategory
		}
		if in.ConceptID != uuid.Nil() {
			valid, err := db.SelectOne[bool](ctx, `select exists (select 1 from concepts where id = ? and workspace_id = ? and category_id = ?)`,
				in.ConceptID, workspace, in.CategoryID)
			if err != nil {
				return m, err
			}
			if !valid {
				return m, ErrConcept
			}
			m.Concept = &in.ConceptID
		}
		if in.Type != Expense {
			debit, credit = credit, debit
		}
	case Transfer:
		if in.ToID == in.AccountID {
			return m, ErrSameAccount
		}
		to, err := kindOf(ctx, workspace, in.ToID)
		if err != nil {
			return m, err
		}
		if to != "asset" && to != "liability" {
			return m, ErrAccount
		}
		if to == "liability" {
			m.Kind = "card_payment"
		}
		debit = in.ToID
	default:
		return m, ErrNotEditable
	}
	m.Lines = []ledger.Line{ledger.Debit(debit, in.Amount), ledger.Credit(credit, in.Amount)}
	return m, nil
}

// kindOf returns "" for accounts people can't pick, such as archived or system ones.
func kindOf(ctx context.Context, workspace, id uuid.UUID) (string, error) {
	kinds, err := db.Select[string](ctx, `select kind from accounts where id = ? and workspace_id = ? and archived_at is null
		and subtype in ('cash','bank','savings','credit','category')`, id, workspace)
	if err != nil || len(kinds) == 0 {
		return "", err
	}
	return kinds[0], nil
}

func reverse(workspace uuid.UUID, original Movement, reason string) (ledger.Movement, error) {
	if original.Type() == "" {
		return ledger.Movement{}, ErrNotEditable
	}
	return ledger.Movement{
		WorkspaceID: workspace, Kind: "reversal", OccurredOn: original.OccurredOn, Memo: reason, ReversalOf: &original.ID, Concept: original.ConceptID,
		Lines: []ledger.Line{ledger.Debit(original.CreditID, original.Amount), ledger.Credit(original.DebitID, original.Amount)},
	}, nil
}

func closedError(err error) error {
	switch {
	case err == nil:
		return nil
	case db.FailureOf(err) == db.UniqueViolation:
		return ErrClosed
	case errors.Is(err, ledger.ErrInvalidLine):
		return ErrArchived
	}
	return err
}

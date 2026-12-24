package goals

import (
	"context"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/internal/calendar"
	"app/internal/ledger"
)

const (
	Reserve = "reserve"
	Release = "release"
)

// Holding is money in one account set aside for one open goal.
type Holding struct {
	GoalID          uuid.UUID       `json:"goal_id"`
	GoalWorkspaceID uuid.UUID       `json:"goal_workspace_id" db:"workspace_id"`
	Goal            string          `json:"goal"`
	AccountID       uuid.UUID       `json:"account_id"`
	Amount          numeric.Decimal `json:"amount" db:"held"`
}

// Holdings covers every goal the accounts of a workspace save for, including family goals.
func Holdings(ctx context.Context, workspace uuid.UUID) ([]Holding, error) {
	return db.Select[Holding](ctx, `select b.goal_id, b.workspace_id, g.name as goal, b.account_id, b.held
		from goal_balances b join goals g on g.id = b.goal_id
		where b.account_workspace_id = ? and not b.closed and b.held > 0 order by g.target_on nulls last, g.created_at, g.id, b.account_id`, workspace)
}

// CardHold is money kept to pay a card, because a goal already bought something with it.
type CardHold struct {
	CardID    uuid.UUID       `json:"card_id"`
	Card      string          `json:"card"`
	AccountID uuid.UUID       `json:"account_id"`
	Amount    numeric.Decimal `json:"amount"`
}

func CardHolds(ctx context.Context, workspace uuid.UUID) ([]CardHold, error) {
	return db.Select[CardHold](ctx, `select h.card_id, a.name as card, h.account_id, sum(h.amount)::numeric(20,2) as amount
		from goal_card_holds h join accounts a on a.id = h.card_id
		where h.account_workspace_id = ? group by h.card_id, a.name, h.account_id order by a.name, h.card_id, h.account_id`, workspace)
}

type Change struct {
	ID                 uuid.UUID // chosen by the form, so a retry can't apply it twice
	Kind               string
	AccountWorkspaceID uuid.UUID
	AccountID          uuid.UUID
	Amount             numeric.Decimal
}

// Apply sets money aside or frees it. The caller checks that the actor may use the account.
// Locks go from the goal to the account, the same order used when an expense uses the goal.
func Apply(ctx context.Context, actor int64, workspace, goal uuid.UUID, c Change) error {
	if c.Amount.Sign() <= 0 {
		return ErrAmount
	}
	return db.TransactionWithAttempts(ctx, 3, func(ctx context.Context) error {
		if err := Lock(ctx, goal); err != nil {
			return err
		}
		g, err := Find(ctx, workspace, goal)
		if err != nil {
			return err
		}
		repeated, err := db.Select[bool](ctx, `select goal_id = ? and kind = ? and amount = ? and account_id = ? and created_by = ?
			from goal_entries where id = ?`, goal, c.Kind, c.Amount, c.AccountID, actor, c.ID)
		if err != nil {
			return err
		}
		if len(repeated) > 0 {
			if !repeated[0] {
				return ErrConflict
			}
			return nil
		}
		if g.Closed {
			return ErrClosed
		}
		if c.Kind == Reserve {
			err = checkFree(ctx, c)
		} else {
			err = checkHeld(ctx, goal, c)
		}
		if err != nil {
			return err
		}
		_, err = db.Exec(ctx, `insert into goal_entries (id, workspace_id, goal_id, account_workspace_id, account_id, kind, amount, occurred_on, created_by)
			values (?, ?, ?, ?, ?, ?, ?, ?, ?)`, c.ID, workspace, goal, c.AccountWorkspaceID, c.AccountID, c.Kind, c.Amount, calendar.Today(ctx), actor)
		return err
	})
}

func checkFree(ctx context.Context, c Change) error {
	found, err := db.Select[uuid.UUID](ctx, `select id from accounts where id = ? and workspace_id = ? and subtype in ('cash','bank','savings') and archived_at is null for update`,
		c.AccountID, c.AccountWorkspaceID)
	if err != nil {
		return err
	}
	if len(found) == 0 {
		return ErrAccount
	}
	balance, err := ledger.Balance(ctx, c.AccountWorkspaceID, c.AccountID, calendar.Today(ctx))
	if err != nil {
		return err
	}
	held, err := db.SelectOne[numeric.Decimal](ctx, `select coalesce(sum(held), 0)::numeric(20,2) from goal_balances
		where account_workspace_id = ? and account_id = ? and not closed`, c.AccountWorkspaceID, c.AccountID)
	if err != nil {
		return err
	}
	owed, err := db.SelectOne[numeric.Decimal](ctx, `select coalesce(sum(amount), 0)::numeric(20,2) from goal_card_holds
		where account_workspace_id = ? and account_id = ?`, c.AccountWorkspaceID, c.AccountID)
	if err == nil && c.Amount.Cmp(balance.Sub(held).Sub(owed)) > 0 {
		err = ErrFree
	}
	return err
}

func checkHeld(ctx context.Context, goal uuid.UUID, c Change) error {
	held, err := db.SelectOne[numeric.Decimal](ctx, `select coalesce(sum(held), 0)::numeric(20,2) from goal_balances
		where goal_id = ? and account_workspace_id = ? and account_id = ?`, goal, c.AccountWorkspaceID, c.AccountID)
	if err == nil && c.Amount.Cmp(held) > 0 {
		err = ErrHeld
	}
	return err
}

// Lock takes the goals in a stable order. Empty IDs are ignored.
func Lock(ctx context.Context, ids ...uuid.UUID) error {
	_, err := db.Select[uuid.UUID](ctx, `select id from goals where id = any(?::uuid[]) order by id for update`, ids)
	return err
}

// UsedBy returns the goal a movement is tied to, or an empty ID.
func UsedBy(ctx context.Context, workspace, movement uuid.UUID) (uuid.UUID, error) {
	ids, err := db.Select[uuid.UUID](ctx, `select goal_id from goal_entries
		where account_workspace_id = ? and transaction_id = ? and reversed_at is null limit 1`, workspace, movement)
	if err != nil || len(ids) == 0 {
		return uuid.Nil(), err
	}
	return ids[0], nil
}

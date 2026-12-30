package contributions

import (
	"context"
	"errors"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/internal/calendar"
	"app/internal/ledger"
)

// Gift is money a member hands to the household. Origin is empty when an admin records money received:
// that never touches the member's personal space.
type Gift struct {
	MemberID uuid.UUID
	Amount   numeric.Decimal
	Origin   *Origin
	FundID   uuid.UUID
	Date     date.Date
	Memo     string
}

type Origin struct {
	WorkspaceID uuid.UUID
	AccountID   uuid.UUID
}

func Give(ctx context.Context, actor int64, workspace, key uuid.UUID, g Gift) (uuid.UUID, error) {
	if g.Amount.Sign() <= 0 {
		return uuid.Nil(), ErrAmount
	}
	if g.Date.After(calendar.Today(ctx)) {
		return uuid.Nil(), ErrDate
	}
	if _, err := asset(ctx, workspace, g.FundID); err != nil {
		return uuid.Nil(), err
	}
	received, err := category(ctx, workspace)
	if err != nil {
		return uuid.Nil(), err
	}
	posts := []ledger.Movement{{
		WorkspaceID: workspace, Kind: "contribution", OccurredOn: g.Date, Memo: g.Memo,
		Lines: []ledger.Line{ledger.Debit(g.FundID, g.Amount), ledger.Credit(received, g.Amount)},
	}}
	if g.Origin != nil {
		if _, err := asset(ctx, g.Origin.WorkspaceID, g.Origin.AccountID); err != nil {
			return uuid.Nil(), err
		}
		given, err := category(ctx, g.Origin.WorkspaceID)
		if err != nil {
			return uuid.Nil(), err
		}
		posts = append(posts, ledger.Movement{
			WorkspaceID: g.Origin.WorkspaceID, Kind: "contribution", OccurredOn: g.Date, Memo: g.Memo,
			Lines: []ledger.Line{ledger.Debit(given, g.Amount), ledger.Credit(g.Origin.AccountID, g.Amount)},
		})
	}

	// The member is part of the operation, so reusing a key for someone else is a conflict.
	operation := "contribution.give:" + g.MemberID.String()
	return db.TransactionValueWithAttempts(ctx, 3, func(ctx context.Context) (uuid.UUID, error) {
		if _, err := db.SelectOne[uuid.UUID](ctx, `select id from workspace_members where id = ? and workspace_id = ? and revoked_at is null for update`,
			g.MemberID, workspace); err != nil {
			return uuid.Nil(), ErrMember
		}
		ids, err := ledger.Post(ctx, actor, key, operation, posts...)
		if err != nil {
			return uuid.Nil(), err
		}
		created, err := db.Select[uuid.UUID](ctx, `
			insert into contributions (workspace_id, member_id, origin_workspace_id, personal_transaction_id, family_transaction_id, amount, occurred_on, recorded_by)
			select f.workspace_id, ?, p.workspace_id, p.id, f.id, ?, ?, ?
			from transactions f left join transactions p on p.request_id = f.request_id and p.workspace_id <> f.workspace_id
			where f.workspace_id = ? and f.id = any(?::uuid[])
			on conflict (family_transaction_id) do nothing returning id`,
			g.MemberID, g.Amount, g.Date, actor, workspace, ids)
		if err != nil {
			return uuid.Nil(), err
		}
		if len(created) == 0 {
			return db.SelectOne[uuid.UUID](ctx, `select id from contributions where workspace_id = ? and family_transaction_id = any(?::uuid[])`, workspace, ids)
		}
		return created[0], allocate(ctx, workspace, g.MemberID)
	})
}

// Cancel reverses both sides together. Only its contributor may undo one that left their personal space.
func Cancel(ctx context.Context, actor int64, canManage bool, workspace, key, id uuid.UUID, reason string) error {
	type row struct {
		MemberID   uuid.UUID
		UserID     int64
		Personal   *uuid.UUID `db:"personal_transaction_id"`
		Family     uuid.UUID  `db:"family_transaction_id"`
		OriginID   *uuid.UUID `db:"origin_workspace_id"`
		OccurredOn date.Date
		Reversed   bool
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		c, err := db.SelectOne[row](ctx, `select c.member_id, m.user_id, c.personal_transaction_id, c.family_transaction_id, c.origin_workspace_id,
			c.occurred_on, c.reversed_at is not null as reversed
			from contributions c join workspace_members m on m.id = c.member_id
			where c.id = ? and c.workspace_id = ? for update of c, m`, id, workspace)
		if err != nil {
			return err
		}
		if c.Personal != nil && c.UserID != actor || c.Personal == nil && !canManage {
			return ErrOwner
		}
		if c.Reversed {
			return ErrClosed
		}
		family, err := opposite(ctx, workspace, c.Family, c.OccurredOn, reason)
		if err != nil {
			return err
		}
		posts := []ledger.Movement{family}
		if c.Personal != nil {
			personal, err := opposite(ctx, *c.OriginID, *c.Personal, c.OccurredOn, reason)
			if err != nil {
				return err
			}
			posts = append(posts, personal)
		}
		if _, err := ledger.Post(ctx, actor, key, "contribution.cancel", posts...); err != nil {
			if errors.Is(err, ledger.ErrInvalidLine) {
				return ErrAccount
			}
			return err
		}
		if _, err := db.Exec(ctx, `update contributions set reversed_at = now() where id = ?`, id); err != nil {
			return err
		}
		if _, err := db.Exec(ctx, `update contribution_allocations set reversed_at = now() where contribution_id = ? and reversed_at is null`, id); err != nil {
			return err
		}
		return allocate(ctx, workspace, c.MemberID)
	})
}

func opposite(ctx context.Context, workspace, transaction uuid.UUID, on date.Date, reason string) (ledger.Movement, error) {
	lines, err := db.Select[ledger.Line](ctx, `select account_id, credit as debit, debit as credit from transaction_entries
		where workspace_id = ? and transaction_id = ? order by id`, workspace, transaction)
	return ledger.Movement{WorkspaceID: workspace, Kind: "reversal", OccurredOn: on, Memo: reason, ReversalOf: &transaction, Lines: lines}, err
}

// allocate applies unused money to open dues, oldest first. The caller holds the member's lock.
func allocate(ctx context.Context, workspace, member uuid.UUID) error {
	type pending struct {
		ID   uuid.UUID
		Left numeric.Decimal
	}
	gifts, err := db.Select[pending](ctx, `select c.id, (c.amount - coalesce((select sum(amount) from contribution_allocations
			where contribution_id = c.id and reversed_at is null), 0))::numeric(20,2) as left
		from contributions c where c.workspace_id = ? and c.member_id = ? and c.reversed_at is null order by c.occurred_on, c.id`, workspace, member)
	if err != nil {
		return err
	}
	dues, err := db.Select[pending](ctx, `select d.id, (d.expected_amount - coalesce((select sum(amount) from contribution_allocations
			where due_id = d.id and reversed_at is null), 0))::numeric(20,2) as left
		from contribution_dues d where d.workspace_id = ? and d.member_id = ? and d.cancelled_at is null order by d.due_on, d.id`, workspace, member)
	if err != nil {
		return err
	}
	i := 0
	for _, g := range gifts {
		for g.Left.Sign() > 0 && i < len(dues) {
			if dues[i].Left.Sign() <= 0 {
				i++
				continue
			}
			amount := g.Left
			if dues[i].Left.Cmp(amount) < 0 {
				amount = dues[i].Left
			}
			if _, err := db.Exec(ctx, `insert into contribution_allocations (workspace_id, contribution_id, due_id, amount) values (?, ?, ?, ?)
				on conflict (contribution_id, due_id) where reversed_at is null do update set amount = contribution_allocations.amount + excluded.amount`,
				workspace, g.ID, dues[i].ID, amount); err != nil {
				return err
			}
			g.Left, dues[i].Left = g.Left.Sub(amount), dues[i].Left.Sub(amount)
		}
	}
	return nil
}

func asset(ctx context.Context, workspace, account uuid.UUID) (uuid.UUID, error) {
	return found(db.Select[uuid.UUID](ctx, `select id from accounts where id = ? and workspace_id = ?
		and subtype in ('cash','bank','savings') and archived_at is null`, account, workspace))
}

func category(ctx context.Context, workspace uuid.UUID) (uuid.UUID, error) {
	return found(db.Select[uuid.UUID](ctx, `select id from accounts where workspace_id = ? and subtype = 'contribution'`, workspace))
}

func found(ids []uuid.UUID, err error) (uuid.UUID, error) {
	if err != nil {
		return uuid.Nil(), err
	}
	if len(ids) == 0 {
		return uuid.Nil(), ErrAccount
	}
	return ids[0], nil
}

// Package ledger posts double-entry transactions. It is the only write path to the journal.
package ledger

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"slices"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"
)

var (
	ErrForbidden   = errors.New("ledger: no access to workspace")
	ErrKeyReused   = errors.New("ledger: idempotency key reused with different data")
	ErrUnbalanced  = errors.New("ledger: debits and credits differ")
	ErrInvalidLine = errors.New("ledger: invalid line")
)

type Line struct {
	AccountID uuid.UUID       `json:"account_id"`
	Debit     numeric.Decimal `json:"debit"`
	Credit    numeric.Decimal `json:"credit"`
}

type Movement struct {
	WorkspaceID uuid.UUID  `json:"workspace_id"`
	Kind        string     `json:"kind"`
	OccurredOn  date.Date  `json:"occurred_on"`
	Memo        string     `json:"memo"`
	Lines       []Line     `json:"lines"`
	ReversalOf  *uuid.UUID `json:"reversal_of"`
	Replaces    *uuid.UUID `json:"replaces"`
	Concept     *uuid.UUID `json:"concept,omitempty"`
}

func Debit(account uuid.UUID, amount numeric.Decimal) Line {
	return Line{AccountID: account, Debit: amount}
}

func Credit(account uuid.UUID, amount numeric.Decimal) Line {
	return Line{AccountID: account, Credit: amount}
}

// Post writes every movement or none. Repeating a key with the same data returns the original IDs.
func Post(ctx context.Context, actor int64, key uuid.UUID, operation string, movements ...Movement) ([]uuid.UUID, error) {
	movements, err := normalize(movements)
	if err != nil {
		return nil, err
	}
	payload, err := json.Marshal(movements)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(append([]byte(operation+"\n"), payload...))
	hash := hex.EncodeToString(sum[:])

	return db.TransactionValueWithAttempts(ctx, 3, func(ctx context.Context) ([]uuid.UUID, error) {
		for _, m := range movements {
			allowed, err := db.SelectOne[bool](ctx, `select exists (
				select 1 from workspace_members m join workspaces w on w.id = m.workspace_id
				where m.workspace_id = ? and m.user_id = ? and m.revoked_at is null and w.archived_at is null)`, m.WorkspaceID, actor)
			if err != nil {
				return nil, err
			}
			if !allowed {
				return nil, ErrForbidden
			}
		}

		claimed, err := db.Select[uuid.UUID](ctx, `insert into idempotency_requests (actor_id, key, operation, request_hash)
			values (?, ?, ?, ?) on conflict (actor_id, key) do nothing returning id`, actor, key, operation, hash)
		if err != nil {
			return nil, err
		}
		if len(claimed) == 0 {
			return previous(ctx, actor, key, hash)
		}

		if err := lockAccounts(ctx, movements); err != nil {
			return nil, err
		}
		ids := make([]uuid.UUID, 0, len(movements))
		for _, m := range movements {
			id, err := insert(ctx, actor, claimed[0], m)
			if err != nil {
				return nil, err
			}
			ids = append(ids, id)
		}
		return ids, nil
	})
}

func Balance(ctx context.Context, workspace, account uuid.UUID, until date.Date) (numeric.Decimal, error) {
	return db.SelectOne[numeric.Decimal](ctx, `
		select coalesce(sum(case when a.kind in ('asset','expense') then e.debit - e.credit else e.credit - e.debit end)
		         filter (where t.id is not null), 0)::numeric(20,2)
		from accounts a
		left join transaction_entries e on e.workspace_id = a.workspace_id and e.account_id = a.id
		left join transactions t on t.workspace_id = e.workspace_id and t.id = e.transaction_id
		     and t.status = 'posted' and t.occurred_on <= ?
		where a.workspace_id = ? and a.id = ?
		group by a.id`, until, workspace, account)
}

func normalize(movements []Movement) ([]Movement, error) {
	if len(movements) == 0 {
		return nil, ErrInvalidLine
	}
	cents := numeric.MustParse("0.00")
	out := make([]Movement, len(movements))
	for i, m := range movements {
		m.Lines = slices.Clone(m.Lines)
		debit, credit := cents, cents
		for j, l := range m.Lines {
			if l.Debit.Scale() > 2 || l.Credit.Scale() > 2 || l.Debit.Sign() < 0 || l.Credit.Sign() < 0 ||
				l.Debit.IsZero() == l.Credit.IsZero() {
				return nil, ErrInvalidLine
			}
			l.Debit, l.Credit = l.Debit.Add(cents), l.Credit.Add(cents)
			debit, credit = debit.Add(l.Debit), credit.Add(l.Credit)
			m.Lines[j] = l
		}
		if len(m.Lines) < 2 || !debit.Equal(credit) {
			return nil, ErrUnbalanced
		}
		out[i] = m
	}
	return out, nil
}

func previous(ctx context.Context, actor int64, key uuid.UUID, hash string) ([]uuid.UUID, error) {
	stored, err := db.SelectOne[string](ctx, `select request_hash from idempotency_requests where actor_id = ? and key = ?`, actor, key)
	if err != nil {
		return nil, err
	}
	if stored != hash {
		return nil, ErrKeyReused
	}
	return db.Select[uuid.UUID](ctx, `select t.id from transactions t join idempotency_requests r on r.id = t.request_id
		where r.actor_id = ? and r.key = ? order by t.id`, actor, key)
}

func lockAccounts(ctx context.Context, movements []Movement) error {
	type ref struct {
		account, workspace uuid.UUID
		reversal           bool
	}
	var refs []ref
	for _, m := range movements {
		for _, l := range m.Lines {
			refs = append(refs, ref{l.AccountID, m.WorkspaceID, m.ReversalOf != nil})
		}
	}
	slices.SortFunc(refs, func(a, b ref) int { return slices.Compare(a.account[:], b.account[:]) })
	for _, r := range slices.Compact(refs) {
		found, err := db.Select[uuid.UUID](ctx, `select id from accounts
			where id = ? and workspace_id = ? and (archived_at is null or (? and kind in ('income','expense'))) for update`,
			r.account, r.workspace, r.reversal)
		if err != nil {
			return err
		}
		if len(found) == 0 {
			return ErrInvalidLine
		}
	}
	return nil
}

func insert(ctx context.Context, actor int64, request uuid.UUID, m Movement) (uuid.UUID, error) {
	id, err := db.SelectOne[uuid.UUID](ctx, `insert into transactions (workspace_id, request_id, kind, occurred_on, memo, created_by, reversal_of_id, replaces_id, concept_id)
		values (?, ?, ?, ?, nullif(?, ''), ?, ?, ?, ?) returning id`,
		m.WorkspaceID, request, m.Kind, m.OccurredOn, m.Memo, actor, m.ReversalOf, m.Replaces, m.Concept)
	if err != nil {
		return id, err
	}
	for _, l := range m.Lines {
		if _, err := db.Exec(ctx, `insert into transaction_entries (workspace_id, transaction_id, account_id, debit, credit)
			values (?, ?, ?, ?, ?)`, m.WorkspaceID, id, l.AccountID, l.Debit, l.Credit); err != nil {
			return id, err
		}
	}
	_, err = db.Exec(ctx, `update transactions set status = 'posted', posted_at = now() where id = ?`, id)
	return id, err
}

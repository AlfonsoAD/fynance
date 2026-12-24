// Package accounts manages the accounts people see: cash, banks, cards, and categories.
package accounts

import (
	"context"
	"errors"
	"slices"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/internal/calendar"
	"app/internal/ledger"
)

var (
	ErrNameTaken  = errors.New("accounts: name already in use")
	ErrHasBalance = errors.New("accounts: balance is not zero")
	ErrReserved   = errors.New("accounts: money is set aside for a goal")
	ErrConflict   = errors.New("accounts: request key already used")
)

type Account struct {
	ID       uuid.UUID       `json:"id"`
	Name     string          `json:"name"`
	Subtype  string          `json:"subtype"`
	IsLiquid bool            `json:"is_liquid"`
	Balance  numeric.Decimal `json:"balance"`
}

type Category struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Direction string    `json:"direction"`
}

func List(ctx context.Context, workspace uuid.UUID) ([]Account, error) {
	return db.Select[Account](ctx, `
		select a.id, a.name, a.subtype, a.is_liquid,
			coalesce(sum(case when a.kind = 'asset' then e.debit - e.credit else e.credit - e.debit end)
				filter (where t.id is not null), 0)::numeric(20,2) as balance
		from accounts a
		left join transaction_entries e on e.workspace_id = a.workspace_id and e.account_id = a.id
		left join transactions t on t.workspace_id = e.workspace_id and t.id = e.transaction_id
			and t.status = 'posted' and t.occurred_on <= ?
		where a.workspace_id = ? and a.subtype in ('cash','bank','savings','credit') and a.archived_at is null
		group by a.id order by a.is_liquid desc, a.display_order, a.created_at, a.id`, calendar.Today(ctx), workspace)
}

// Cash lists the accounts money can come out of or go into, without cards.
func Cash(ctx context.Context, workspace uuid.UUID) ([]Account, error) {
	list, err := List(ctx, workspace)
	return slices.DeleteFunc(list, func(a Account) bool { return a.Subtype == "credit" }), err
}

func Available(list []Account) numeric.Decimal {
	total := numeric.MustParse("0.00")
	for _, a := range list {
		if a.IsLiquid {
			total = total.Add(a.Balance)
		}
	}
	return total
}

type Opening struct {
	ID      uuid.UUID
	Name    string
	Subtype string
	Balance numeric.Decimal
}

// Open creates an account and posts its opening balance. The form supplies the ID, so a retry can't create it twice.
func Open(ctx context.Context, actor int64, workspace uuid.UUID, o Opening) error {
	kind := "asset"
	if o.Subtype == "credit" {
		kind = "liability"
	}
	err := db.Transaction(ctx, func(ctx context.Context) error {
		created, err := db.Select[uuid.UUID](ctx, `insert into accounts (id, workspace_id, name, kind, subtype, is_liquid, display_order)
			values (?, ?, ?, ?, ?, ?, 100) on conflict (id) do nothing returning id`,
			o.ID, workspace, o.Name, kind, o.Subtype, slices.Contains([]string{"cash", "bank"}, o.Subtype))
		if err != nil {
			return err
		}
		if len(created) == 0 {
			same, err := db.SelectOne[bool](ctx, `select exists (select 1 from accounts where id = ? and workspace_id = ? and subtype = ?)`,
				o.ID, workspace, o.Subtype)
			if err == nil && !same {
				err = ErrConflict
			}
			return err
		}
		if o.Balance.IsZero() {
			return nil
		}
		equity, err := db.SelectOne[uuid.UUID](ctx, `select id from accounts where workspace_id = ? and subtype = 'opening'`, workspace)
		if err != nil {
			return err
		}
		debit, credit := o.ID, equity
		if (kind == "liability") != (o.Balance.Sign() < 0) {
			debit, credit = credit, debit
		}
		amount := o.Balance.Abs()
		_, err = ledger.Post(ctx, actor, o.ID, "account.opening", ledger.Movement{
			WorkspaceID: workspace, Kind: "opening", OccurredOn: calendar.Today(ctx),
			Lines: []ledger.Line{ledger.Debit(debit, amount), ledger.Credit(credit, amount)},
		})
		return err
	})
	return nameError(err)
}

func Rename(ctx context.Context, workspace, id uuid.UUID, name string) error {
	return rename(ctx, workspace, id, name, `subtype in ('cash','bank','savings','credit')`)
}

func Archive(ctx context.Context, workspace, id uuid.UUID) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.SelectOne[uuid.UUID](ctx, `select id from accounts where id = ? and workspace_id = ?
			and subtype in ('cash','bank','savings','credit') and archived_at is null for update`, id, workspace); err != nil {
			return err
		}
		pending, err := db.SelectOne[bool](ctx, `select coalesce(sum(debit - credit), 0) <> 0
			from transaction_entries where workspace_id = ? and account_id = ?`, workspace, id)
		if err != nil {
			return err
		}
		if pending {
			return ErrHasBalance
		}
		reserved, err := db.SelectOne[bool](ctx, `select exists (select 1 from goal_balances where account_workspace_id = ? and account_id = ? and not closed and held > 0)
			or exists (select 1 from goal_card_holds where account_workspace_id = ? and account_id = ?)`, workspace, id, workspace, id)
		if err != nil {
			return err
		}
		if reserved {
			return ErrReserved
		}
		_, err = db.Exec(ctx, `update accounts set archived_at = now() where id = ?`, id)
		return err
	})
}

func Categories(ctx context.Context, workspace uuid.UUID) ([]Category, error) {
	return db.Select[Category](ctx, `select id, name, kind as direction from accounts
		where workspace_id = ? and subtype = 'category' and archived_at is null order by kind, display_order, created_at, id`, workspace)
}

func AddCategory(ctx context.Context, workspace uuid.UUID, name, direction string) error {
	_, err := db.Exec(ctx, `insert into accounts (workspace_id, name, kind, subtype, display_order) values (?, ?, ?, 'category', 100)`,
		workspace, name, direction)
	return nameError(err)
}

func RenameCategory(ctx context.Context, workspace, id uuid.UUID, name string) error {
	return rename(ctx, workspace, id, name, `subtype = 'category'`)
}

func ArchiveCategory(ctx context.Context, workspace, id uuid.UUID) error {
	_, err := db.SelectOne[uuid.UUID](ctx, `update accounts set archived_at = now()
		where id = ? and workspace_id = ? and subtype = 'category' and archived_at is null returning id`, id, workspace)
	return err
}

func rename(ctx context.Context, workspace, id uuid.UUID, name, filter string) error {
	_, err := db.SelectOne[uuid.UUID](ctx, `update accounts set name = ?
		where id = ? and workspace_id = ? and archived_at is null and `+filter+` returning id`, name, id, workspace)
	return nameError(err)
}

func nameError(err error) error {
	if err != nil && db.FailureOf(err) == db.UniqueViolation {
		return ErrNameTaken
	}
	return err
}

// Package debts tracks what is owed and what was lent. Each balance is in the debt's own currency and only the principal lowers it.
package debts

import (
	"context"
	"errors"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/internal/bills"
	"app/internal/calendar"
	"app/internal/ledger"
)

const (
	Owed = "owed"
	Lent = "lent"
)

var (
	ErrAmount      = errors.New("debts: amount must be positive")
	ErrPesos       = errors.New("debts: missing the pesos that moved")
	ErrDate        = errors.New("debts: invalid date")
	ErrAccount     = errors.New("debts: invalid account")
	ErrNameTaken   = errors.New("debts: name already in use")
	ErrConflict    = errors.New("debts: request key already used")
	ErrInterest    = errors.New("debts: more interest than was paid")
	ErrOver        = errors.New("debts: more principal than what is owed")
	ErrClosed      = errors.New("debts: already canceled")
	ErrHasPayments = errors.New("debts: it has payments")
	ErrArchived    = errors.New("debts: an account is archived")
)

type Debt struct {
	ID          uuid.UUID       `json:"id"`
	Name        string          `json:"name"`
	Direction   string          `json:"direction"`
	Currency    string          `json:"currency"`
	Principal   numeric.Decimal `json:"principal"`
	Balance     numeric.Decimal `json:"balance"`
	Interest    numeric.Decimal `json:"interest"`
	Payments    int64           `json:"payments"`
	Pending     int64           `json:"pending"`
	Percent     int64           `json:"percent"`
	StartedOn   date.Date       `json:"started_on"`
	Canceled    bool            `json:"canceled"`
	AccountID   uuid.UUID       `json:"-"`
	Transaction *uuid.UUID      `json:"-" db:"transaction_id"`
	Installment *bills.Schedule `json:"installment" db:"-"`
	NextDue     *date.Date      `json:"next_due" db:"-"`
}

const selectDebts = `
	select d.id, a.name, d.direction, d.currency, d.principal, b.balance, b.interest, b.payments, b.pending,
		floor((d.principal - b.balance) * 100 / d.principal)::bigint as percent,
		d.started_on, d.canceled_at is not null as canceled, d.account_id, d.transaction_id
	from debts d join accounts a on a.id = d.account_id join debt_balances b on b.debt_id = d.id
	where d.workspace_id = ?`

// List returns the debts still owed first. Canceled ones only show in the history.
func List(ctx context.Context, workspace uuid.UUID) ([]Debt, error) {
	list, err := db.Select[Debt](ctx, selectDebts+` and d.canceled_at is null order by b.balance = 0, d.created_at, d.id`, workspace)
	if err != nil {
		return nil, err
	}
	schedules, err := bills.Schedules(ctx, workspace)
	for i := range list {
		if err == nil {
			err = list[i].attach(ctx, schedules)
		}
	}
	return list, err
}

func Find(ctx context.Context, workspace, id uuid.UUID) (Debt, error) {
	d, err := db.SelectOne[Debt](ctx, selectDebts+` and d.id = ?`, workspace, id)
	if err != nil {
		return d, err
	}
	schedules, err := bills.Schedules(ctx, workspace)
	if err != nil {
		return d, err
	}
	return d, d.attach(ctx, schedules)
}

func (d *Debt) attach(ctx context.Context, schedules []bills.Schedule) (err error) {
	for i, s := range schedules {
		if s.DebtID != nil && *s.DebtID == d.ID {
			d.Installment = &schedules[i]
			d.NextDue, err = s.NextUnpaid(ctx)
		}
	}
	return err
}

type Installment struct {
	Amount    numeric.Decimal
	Frequency string
	Interval  int
	NextOn    date.Date
}

// Opening starts a debt. AccountID is set only when the money moved now, and Pesos is what moved for a debt in dollars.
type Opening struct {
	ID          uuid.UUID
	Name        string
	Direction   string
	Currency    string
	Amount      numeric.Decimal
	AccountID   uuid.UUID
	Pesos       numeric.Decimal
	Date        date.Date
	Installment *Installment
}

// Create takes the ID from the form, so a retry can't create the debt twice.
func Create(ctx context.Context, actor int64, workspace uuid.UUID, o Opening) error {
	if o.Amount.Sign() <= 0 {
		return ErrAmount
	}
	if o.Date.After(calendar.Today(ctx)) {
		return ErrDate
	}
	return failure(db.TransactionWithAttempts(ctx, 3, func(ctx context.Context) error {
		kind, subtype := "liability", "debt"
		if o.Direction == Lent {
			kind, subtype = "asset", "receivable"
		}
		created, err := db.Select[uuid.UUID](ctx, `insert into accounts (id, workspace_id, name, kind, subtype, display_order)
			values (?, ?, ?, ?, ?, 100) on conflict (id) do nothing returning id`, o.ID, workspace, o.Name, kind, subtype)
		if err != nil {
			return err
		}
		if len(created) == 0 {
			if _, err := Find(ctx, workspace, o.ID); err != nil {
				return ErrConflict
			}
			return nil
		}
		movement, err := o.movement(ctx, workspace)
		if err != nil {
			return err
		}
		var transaction *uuid.UUID
		if movement != nil {
			ids, err := ledger.Post(ctx, actor, o.ID, "debt.open", *movement)
			if err != nil {
				return err
			}
			transaction = &ids[0]
		}
		if _, err := db.Exec(ctx, `insert into debts (id, workspace_id, account_id, direction, currency, principal, started_on, transaction_id, created_by)
			values (?, ?, ?, ?, ?, ?, ?, ?, ?)`, o.ID, workspace, o.ID, o.Direction, o.Currency, o.Amount, o.Date, transaction, actor); err != nil {
			return err
		}
		return saveInstallment(ctx, actor, workspace, Debt{ID: o.ID, Name: o.Name, Direction: o.Direction, Currency: o.Currency}, o.Installment)
	}))
}

// movement is nil for a debt in dollars that already existed: no pesos moved, and its value in pesos isn't known.
func (o Opening) movement(ctx context.Context, workspace uuid.UUID) (*ledger.Movement, error) {
	m := ledger.Movement{WorkspaceID: workspace, Kind: "opening", OccurredOn: o.Date}
	pesos, other := o.Amount, o.AccountID
	if o.AccountID == uuid.Nil() {
		if o.Currency != "MXN" {
			return nil, nil
		}
		equity, err := db.SelectOne[uuid.UUID](ctx, `select id from accounts where workspace_id = ? and subtype = 'opening'`, workspace)
		if err != nil {
			return nil, err
		}
		other = equity
	} else {
		if err := checkCash(ctx, workspace, o.AccountID); err != nil {
			return nil, err
		}
		if o.Currency != "MXN" {
			if pesos = o.Pesos; pesos.Sign() <= 0 {
				return nil, ErrPesos
			}
		}
		m.Kind = "loan_received"
		if o.Direction == Lent {
			m.Kind = "loan_given"
		}
	}
	debit, credit := other, o.ID
	if o.Direction == Lent {
		debit, credit = credit, debit
	}
	m.Lines = []ledger.Line{ledger.Debit(debit, pesos), ledger.Credit(credit, pesos)}
	return &m, nil
}

// Update changes the name and the installment. A nil installment stops the reminders.
func Update(ctx context.Context, actor int64, workspace, id uuid.UUID, name string, installment *Installment) error {
	return failure(db.TransactionWithAttempts(ctx, 3, func(ctx context.Context) error {
		d, err := lock(ctx, workspace, id)
		if err != nil {
			return err
		}
		if _, err := db.Exec(ctx, `update accounts set name = ? where id = ?`, name, d.AccountID); err != nil {
			return err
		}
		d.Name = name
		return saveInstallment(ctx, actor, workspace, d, installment)
	}))
}

func saveInstallment(ctx context.Context, actor int64, workspace uuid.UUID, d Debt, in *Installment) error {
	found, err := db.Select[uuid.UUID](ctx, `select id from schedules where debt_id = ? and archived_at is null`, d.ID)
	if err != nil {
		return err
	}
	if in == nil || d.Direction == Lent {
		if len(found) > 0 {
			return bills.Archive(ctx, workspace, found[0])
		}
		return nil
	}
	category, err := interestCategory(ctx, workspace, d.Direction)
	if err != nil {
		return err
	}
	terms := bills.Terms{Name: d.Name, Amount: in.Amount, Currency: d.Currency, Frequency: in.Frequency, Interval: in.Interval,
		NextOn: in.NextOn, CategoryID: category, DebtID: &d.ID}
	if len(found) == 0 {
		return bills.Create(ctx, actor, workspace, uuid.New(), terms)
	}
	current, err := bills.FindSchedule(ctx, workspace, found[0])
	if err != nil {
		return err
	}
	if current.Amount.Equal(in.Amount) && current.Frequency == in.Frequency && int(current.Interval) == in.Interval &&
		(current.NextOn == nil || *current.NextOn == in.NextOn) {
		_, err := db.Exec(ctx, `update schedules set name = ? where id = ?`, d.Name, current.ID)
		return err
	}
	return bills.Update(ctx, workspace, current.ID, terms)
}

// Cancel undoes a debt entered by mistake. Its payments have to be canceled first.
func Cancel(ctx context.Context, actor int64, workspace, id uuid.UUID) error {
	return failure(db.TransactionWithAttempts(ctx, 3, func(ctx context.Context) error {
		d, err := lock(ctx, workspace, id)
		if err != nil {
			return err
		}
		if d.Payments > 0 {
			return ErrHasPayments
		}
		if d.Transaction != nil {
			reversal, err := reverse(ctx, workspace, *d.Transaction)
			if err != nil {
				return err
			}
			if _, err := ledger.Post(ctx, actor, uuid.New(), "debt.cancel", reversal); err != nil {
				return err
			}
		}
		if err := saveInstallment(ctx, actor, workspace, d, nil); err != nil {
			return err
		}
		if _, err := db.Exec(ctx, `update debts set canceled_at = now() where id = ?`, id); err != nil {
			return err
		}
		_, err = db.Exec(ctx, `update accounts set archived_at = now() where id = ?`, d.AccountID)
		return err
	}))
}

func lock(ctx context.Context, workspace, id uuid.UUID) (Debt, error) {
	if _, err := db.SelectOne[uuid.UUID](ctx, `select id from debts where id = ? and workspace_id = ? for update`, id, workspace); err != nil {
		return Debt{}, err
	}
	d, err := Find(ctx, workspace, id)
	if err == nil && d.Canceled {
		err = ErrClosed
	}
	return d, err
}

func checkCash(ctx context.Context, workspace, account uuid.UUID) error {
	valid, err := db.SelectOne[bool](ctx, `select exists (select 1 from accounts where id = ? and workspace_id = ?
		and subtype in ('cash','bank','savings') and archived_at is null)`, account, workspace)
	if err == nil && !valid {
		err = ErrAccount
	}
	return err
}

// interestCategory is created the first time it is needed, so people without debts never see it.
func interestCategory(ctx context.Context, workspace uuid.UUID, direction string) (uuid.UUID, error) {
	kind := "expense"
	if direction == Lent {
		kind = "income"
	}
	if _, err := db.Exec(ctx, `insert into accounts (workspace_id, name, kind, subtype, display_order)
		values (?, 'Intereses', ?, 'category', 100) on conflict do nothing`, workspace, kind); err != nil {
		return uuid.Nil(), err
	}
	return db.SelectOne[uuid.UUID](ctx, `select id from accounts where workspace_id = ? and kind = ? and subtype = 'category'
		and lower(btrim(name)) = 'intereses' and archived_at is null`, workspace, kind)
}

func reverse(ctx context.Context, workspace, transaction uuid.UUID) (ledger.Movement, error) {
	type row struct {
		AccountID     uuid.UUID
		Debit, Credit numeric.Decimal
		OccurredOn    date.Date
	}
	rows, err := db.Select[row](ctx, `select e.account_id, e.debit, e.credit, t.occurred_on from transaction_entries e
		join transactions t on t.id = e.transaction_id where t.id = ? and t.workspace_id = ? order by e.id`, transaction, workspace)
	m := ledger.Movement{WorkspaceID: workspace, Kind: "reversal", ReversalOf: &transaction}
	for _, r := range rows {
		m.OccurredOn = r.OccurredOn
		m.Lines = append(m.Lines, ledger.Line{AccountID: r.AccountID, Debit: r.Credit, Credit: r.Debit})
	}
	return m, err
}

func failure(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, ledger.ErrInvalidLine):
		return ErrArchived
	case db.FailureOf(err) == db.UniqueViolation:
		return ErrNameTaken
	}
	return err
}

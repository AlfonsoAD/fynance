package debts

import (
	"context"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/internal/bills"
	"app/internal/calendar"
	"app/internal/ledger"
)

// Payment is empty in Principal and Interest until someone knows how it splits. Meanwhile the balance stays as it was.
type Payment struct {
	ID         uuid.UUID        `json:"id"`
	OccurredOn date.Date        `json:"occurred_on"`
	Account    string           `json:"account"`
	Pesos      numeric.Decimal  `json:"pesos"`
	Total      numeric.Decimal  `json:"total"`
	Principal  *numeric.Decimal `json:"principal"`
	Interest   *numeric.Decimal `json:"interest"`
	Rate       *numeric.Decimal `json:"rate"`
	Author     string           `json:"author"`
	AuthorID   int64            `json:"author_id"`
	AccountID  uuid.UUID        `json:"-"`
	PrincipalT *uuid.UUID       `json:"-" db:"principal_transaction_id"`
	InterestT  *uuid.UUID       `json:"-" db:"interest_transaction_id"`
	Reversed   bool             `json:"-"`
}

const selectPayments = `
	select p.id, p.occurred_on, a.name as account, p.pesos, p.total, p.principal, p.interest,
		case when d.currency <> 'MXN' then round(p.pesos / p.total, 2) end as rate, u.name as author, p.created_by as author_id,
		p.account_id, p.principal_transaction_id, p.interest_transaction_id, p.reversed_at is not null as reversed
	from debt_payments p join debts d on d.id = p.debt_id join accounts a on a.id = p.account_id join users u on u.id = p.created_by
	where p.workspace_id = ? and p.debt_id = ?`

func Payments(ctx context.Context, workspace, debt uuid.UUID) ([]Payment, error) {
	return db.Select[Payment](ctx, selectPayments+` and p.reversed_at is null order by p.occurred_on desc, p.id desc`, workspace, debt)
}

func FindPayment(ctx context.Context, workspace, debt, id uuid.UUID) (Payment, error) {
	return db.SelectOne[Payment](ctx, selectPayments+` and p.id = ?`, workspace, debt, id)
}

// Entry is a payment as someone types it. Total is what it covered in the debt's currency.
type Entry struct {
	Key       uuid.UUID
	AccountID uuid.UUID
	DueID     uuid.UUID // the installment it covers, if any
	Pesos     numeric.Decimal
	Total     numeric.Decimal
	Interest  *numeric.Decimal // nil while the split isn't known
	Date      date.Date
}

func Pay(ctx context.Context, actor int64, workspace, debt uuid.UUID, e Entry) error {
	return failure(db.TransactionWithAttempts(ctx, 3, func(ctx context.Context) error {
		d, err := lock(ctx, workspace, debt)
		if err != nil {
			return err
		}
		if d.Currency == "MXN" {
			e.Total = e.Pesos
		}
		if e.Pesos.Sign() <= 0 {
			return ErrAmount
		}
		if e.Total.Sign() <= 0 {
			return ErrPesos
		}
		if e.Date.After(calendar.Today(ctx)) || e.Date.Before(d.StartedOn) {
			return ErrDate
		}
		if err := checkCash(ctx, workspace, e.AccountID); err != nil {
			return err
		}
		if e.DueID != uuid.Nil() {
			if err := bills.LockDebtDue(ctx, workspace, debt, e.DueID); err != nil {
				return err
			}
		}
		p := Payment{ID: e.Key, AccountID: e.AccountID, OccurredOn: e.Date, Pesos: e.Pesos, Total: e.Total}
		s, err := d.split(ctx, workspace, p, e.Interest)
		if err != nil {
			return err
		}
		ids, err := ledger.Post(ctx, actor, e.Key, "debt.pay:"+debt.String()+":"+e.DueID.String()+":"+e.Total.String()+":"+text(e.Interest), s.movements...)
		if err != nil {
			return err
		}
		repeated, err := db.SelectOne[bool](ctx, `select exists (select 1 from debt_payments where id = ? and created_by = ?)`, e.Key, actor)
		if err != nil || repeated {
			return err
		}
		principalT, interestT := s.identify(ids)
		if _, err := db.Exec(ctx, `insert into debt_payments
			(id, workspace_id, debt_id, account_id, occurred_on, pesos, total, principal, interest, principal_transaction_id, interest_transaction_id, created_by)
			values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			e.Key, workspace, debt, e.AccountID, e.Date, e.Pesos, e.Total, s.principal, s.interest, principalT, interestT, actor); err != nil {
			return err
		}
		if err := checkBalance(ctx, debt); err != nil {
			return err
		}
		if e.DueID == uuid.Nil() {
			return nil
		}
		return bills.SettleDebt(ctx, workspace, e.DueID, ids[0], e.Total)
	}))
}

// Split records how much of a payment was interest, or corrects it. The journal keeps the earlier version.
func Split(ctx context.Context, actor int64, workspace, debt, payment uuid.UUID, interest numeric.Decimal) error {
	return failure(db.TransactionWithAttempts(ctx, 3, func(ctx context.Context) error {
		d, err := lock(ctx, workspace, debt)
		if err != nil {
			return err
		}
		p, err := FindPayment(ctx, workspace, debt, payment)
		if err != nil {
			return err
		}
		if p.Reversed {
			return ErrClosed
		}
		if p.Interest != nil && p.Interest.Equal(interest) {
			return nil
		}
		s, err := d.split(ctx, workspace, p, &interest)
		if err != nil {
			return err
		}
		posted, err := p.reversals(ctx, workspace)
		if err != nil {
			return err
		}
		reversals := len(posted)
		for i := range s.movements {
			if i < reversals {
				s.movements[i].Replaces = posted[i].ReversalOf
			}
		}
		ids, err := ledger.Post(ctx, actor, uuid.New(), "debt.split", append(posted, s.movements...)...)
		if err != nil {
			return err
		}
		ids = ids[reversals:]
		principalT, interestT := s.identify(ids)
		if _, err := db.Exec(ctx, `update debt_payments set principal = ?, interest = ?, principal_transaction_id = ?, interest_transaction_id = ? where id = ?`,
			s.principal, s.interest, principalT, interestT, p.ID); err != nil {
			return err
		}
		if err := checkBalance(ctx, debt); err != nil {
			return err
		}
		return bills.MoveDebtPayment(ctx, workspace, p.transactions()[0], ids[0])
	}))
}

func CancelPayment(ctx context.Context, actor int64, workspace, debt, payment uuid.UUID) error {
	return failure(db.TransactionWithAttempts(ctx, 3, func(ctx context.Context) error {
		if _, err := lock(ctx, workspace, debt); err != nil {
			return err
		}
		p, err := FindPayment(ctx, workspace, debt, payment)
		if err != nil || p.Reversed {
			return err
		}
		reversals, err := p.reversals(ctx, workspace)
		if err != nil {
			return err
		}
		if _, err := ledger.Post(ctx, actor, uuid.New(), "debt.payment.cancel", reversals...); err != nil {
			return err
		}
		if err := bills.ReleaseDebtPayment(ctx, workspace, p.transactions()[0]); err != nil {
			return err
		}
		_, err = db.Exec(ctx, `update debt_payments set reversed_at = now() where id = ?`, p.ID)
		return err
	}))
}

// split holds one movement for the principal and one for the interest, because only the interest is spending.
type split struct {
	principal, interest *numeric.Decimal
	movements           []ledger.Movement
}

func (d Debt) split(ctx context.Context, workspace uuid.UUID, p Payment, interest *numeric.Decimal) (split, error) {
	s := split{interest: interest}
	principalPesos, interestPesos := p.Pesos, numeric.MustParse("0.00")
	if interest != nil {
		if interest.Sign() < 0 || interest.Cmp(p.Total) > 0 {
			return s, ErrInterest
		}
		principal := p.Total.Sub(*interest)
		s.principal = &principal
		interestPesos = p.Pesos.Mul(*interest).Div(p.Total, 2)
		principalPesos = p.Pesos.Sub(interestPesos)
	}
	principalKind, interestKind := "debt_payment", "interest_paid"
	if d.Direction == Lent {
		principalKind, interestKind = "debt_collection", "interest_earned"
	}
	add := func(kind string, account uuid.UUID, amount numeric.Decimal, memo string) {
		debit, credit := account, p.AccountID
		if d.Direction == Lent {
			debit, credit = credit, debit
		}
		s.movements = append(s.movements, ledger.Movement{WorkspaceID: workspace, Kind: kind, OccurredOn: p.OccurredOn, Memo: memo,
			Lines: []ledger.Line{ledger.Debit(debit, amount), ledger.Credit(credit, amount)}})
	}
	if principalPesos.Sign() > 0 {
		add(principalKind, d.AccountID, principalPesos, "")
	}
	if interestPesos.Sign() > 0 {
		category, err := interestCategory(ctx, workspace, d.Direction)
		if err != nil {
			return s, err
		}
		add(interestKind, category, interestPesos, d.Name)
	}
	return s, nil
}

func (s split) identify(ids []uuid.UUID) (principal, interest *uuid.UUID) {
	for i, m := range s.movements {
		if m.Kind == "debt_payment" || m.Kind == "debt_collection" {
			principal = &ids[i]
		} else {
			interest = &ids[i]
		}
	}
	return principal, interest
}

func (p Payment) transactions() []uuid.UUID {
	list := []uuid.UUID{}
	for _, id := range []*uuid.UUID{p.PrincipalT, p.InterestT} {
		if id != nil {
			list = append(list, *id)
		}
	}
	return list
}

func (p Payment) reversals(ctx context.Context, workspace uuid.UUID) ([]ledger.Movement, error) {
	list := []ledger.Movement{}
	for _, id := range p.transactions() {
		m, err := reverse(ctx, workspace, id)
		if err != nil {
			return nil, err
		}
		list = append(list, m)
	}
	return list, nil
}

func checkBalance(ctx context.Context, debt uuid.UUID) error {
	balance, err := db.SelectOne[numeric.Decimal](ctx, `select balance from debt_balances where debt_id = ?`, debt)
	if err == nil && balance.Sign() < 0 {
		err = ErrOver
	}
	return err
}

func text(d *numeric.Decimal) string {
	if d == nil {
		return "unknown"
	}
	return d.String()
}

// Package cards works out when a credit card is due and how much avoids interest.
package cards

import (
	"context"
	"errors"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/internal/calendar"
)

var ErrStaleStatement = errors.New("cards: that statement is no longer the current one")

type Settings struct {
	ClosingDay  int `json:"closing_day"`
	PaymentDays int `json:"payment_days"`
}

type Card struct {
	ID       uuid.UUID       `json:"id"`
	Name     string          `json:"name"`
	Balance  numeric.Decimal `json:"balance"`
	Settings *Settings       `json:"settings"`
	Cycle    *Cycle          `json:"cycle"`
}

// Cycle describes the last closed statement. Statement and Remaining are nil when the ledger can't tell the amount.
type Cycle struct {
	ClosedOn     date.Date        `json:"closed_on"`
	DueOn        date.Date        `json:"due_on"`
	NextClosesOn date.Date        `json:"next_closes_on"`
	Statement    *numeric.Decimal `json:"statement"`
	Confirmed    bool             `json:"confirmed"`
	Paid         numeric.Decimal  `json:"paid"`
	Remaining    *numeric.Decimal `json:"remaining"`
	Purchases    numeric.Decimal  `json:"purchases"`
}

func List(ctx context.Context, workspace uuid.UUID) ([]Card, error) {
	ids, err := db.Select[uuid.UUID](ctx, `select id from accounts where workspace_id = ? and subtype = 'credit' and archived_at is null
		order by display_order, created_at, id`, workspace)
	if err != nil {
		return nil, err
	}
	list := make([]Card, 0, len(ids))
	for _, id := range ids {
		card, err := Find(ctx, workspace, id)
		if err != nil {
			return nil, err
		}
		list = append(list, card)
	}
	return list, nil
}

func Find(ctx context.Context, workspace, id uuid.UUID) (Card, error) {
	type row struct {
		Name        string
		Balance     numeric.Decimal
		ClosingDay  int
		PaymentDays int
	}
	r, err := db.SelectOne[row](ctx, `
		select a.name, coalesce(s.closing_day, 0) as closing_day, coalesce(s.payment_days, 0) as payment_days,
			(select coalesce(sum(e.credit - e.debit), 0)::numeric(20,2) from transaction_entries e
				where e.workspace_id = a.workspace_id and e.account_id = a.id) as balance
		from accounts a left join card_settings s on s.account_id = a.id
		where a.id = ? and a.workspace_id = ? and a.subtype = 'credit' and a.archived_at is null`, id, workspace)
	if err != nil {
		return Card{}, err
	}
	card := Card{ID: id, Name: r.Name, Balance: r.Balance}
	if r.ClosingDay == 0 {
		return card, nil
	}
	card.Settings = &Settings{ClosingDay: r.ClosingDay, PaymentDays: r.PaymentDays}
	card.Cycle, err = cycle(ctx, workspace, id, *card.Settings)
	return card, err
}

func SaveSettings(ctx context.Context, workspace, id uuid.UUID, s Settings) error {
	_, err := db.SelectOne[uuid.UUID](ctx, `
		insert into card_settings (account_id, workspace_id, closing_day, payment_days)
		select id, workspace_id, ?, ? from accounts where id = ? and workspace_id = ? and subtype = 'credit' and archived_at is null
		on conflict (account_id) do update set closing_day = excluded.closing_day, payment_days = excluded.payment_days, updated_at = now()
		returning account_id`, s.ClosingDay, s.PaymentDays, id, workspace)
	return err
}

// ConfirmStatement stores the amount the bank printed, which wins over the estimate.
func ConfirmStatement(ctx context.Context, actor int64, workspace, id uuid.UUID, closedOn date.Date, amount numeric.Decimal) error {
	card, err := Find(ctx, workspace, id)
	if err != nil {
		return err
	}
	if card.Cycle == nil || card.Cycle.ClosedOn != closedOn {
		return ErrStaleStatement
	}
	_, err = db.Exec(ctx, `
		insert into card_statements (account_id, workspace_id, closes_on, amount, confirmed_by) values (?, ?, ?, ?, ?)
		on conflict (account_id, closes_on) do update set amount = excluded.amount, confirmed_by = excluded.confirmed_by, updated_at = now()`,
		id, workspace, closedOn, amount, actor)
	return err
}

func cycle(ctx context.Context, workspace, id uuid.UUID, s Settings) (*Cycle, error) {
	closed := LastClosing(calendar.Today(ctx), s.ClosingDay)
	c := &Cycle{ClosedOn: closed, DueOn: closed.AddDays(s.PaymentDays), NextClosesOn: closingIn(firstOfMonth(closed).AddMonths(1), s.ClosingDay)}

	type totals struct {
		Closing     numeric.Decimal
		Paid        numeric.Decimal
		Purchases   numeric.Decimal
		OpenedLater bool
	}
	// A reversal counts as the kind it reverses, so canceling a purchase never looks like a payment.
	t, err := db.SelectOne[totals](ctx, `
		select coalesce(sum(credit - debit) filter (where occurred_on <= ?), 0)::numeric(20,2) as closing,
			coalesce(sum(debit - credit) filter (where occurred_on > ? and kind = 'card_payment'), 0)::numeric(20,2) as paid,
			coalesce(sum(credit - debit) filter (where occurred_on > ? and kind not in ('card_payment','opening')), 0)::numeric(20,2) as purchases,
			coalesce(bool_or(occurred_on > ? and kind = 'opening'), false) as opened_later
		from (select e.debit, e.credit, t.occurred_on, coalesce(o.kind, t.kind) as kind
			from transaction_entries e
			join transactions t on t.workspace_id = e.workspace_id and t.id = e.transaction_id
			left join transactions o on o.workspace_id = t.workspace_id and o.id = t.reversal_of_id
			where e.workspace_id = ? and e.account_id = ? and t.status = 'posted') lines`,
		closed, closed, closed, closed, workspace, id)
	if err != nil {
		return nil, err
	}
	c.Paid, c.Purchases = t.Paid, t.Purchases

	confirmed, err := db.Select[numeric.Decimal](ctx, `select amount from card_statements where workspace_id = ? and account_id = ? and closes_on = ?`,
		workspace, id, closed)
	if err != nil {
		return nil, err
	}
	switch {
	case len(confirmed) > 0:
		c.Statement, c.Confirmed = &confirmed[0], true
	case !t.OpenedLater:
		estimate := notNegative(t.Closing)
		c.Statement = &estimate
	default:
		return c, nil
	}
	remaining := notNegative(c.Statement.Sub(c.Paid))
	c.Remaining = &remaining
	return c, nil
}

// LastClosing is the latest closing day before today: purchases made on the closing day still belong to that statement.
func LastClosing(today date.Date, day int) date.Date {
	month := firstOfMonth(today)
	if c := closingIn(month, day); c.Before(today) {
		return c
	}
	return closingIn(month.AddMonths(-1), day)
}

func closingIn(month date.Date, day int) date.Date {
	last := month.AddMonths(1).AddDays(-1)
	return month.AddDays(min(day, last.Day) - 1)
}

func firstOfMonth(d date.Date) date.Date {
	return date.Date{Year: d.Year, Month: d.Month, Day: 1}
}

func notNegative(d numeric.Decimal) numeric.Decimal {
	if d.Sign() < 0 {
		return numeric.MustParse("0.00")
	}
	return d
}

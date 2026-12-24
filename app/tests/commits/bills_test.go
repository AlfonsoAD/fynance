package commits_test

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"uuid"

	"go.laravel.com/numeric"

	"app/internal/bills"
	"app/internal/calendar"
	"app/internal/movements"
	"app/internal/reconciliations"
)

func TestConcurrentPaymentsNeverOverpayABill(t *testing.T) {
	m := newWorld(t)
	due := calendar.Today(m.ctx)
	if err := bills.Create(m.ctx, m.alice, m.personal, uuid.New(), bills.Terms{Name: "Luz", Amount: numeric.MustParse("300"), Currency: "MXN",
		Frequency: "once", Interval: 1, NextOn: due, CategoryID: m.food}); err != nil {
		t.Fatal(err)
	}
	open, err := bills.Open(m.ctx, m.personal)
	if err != nil || len(open) != 1 {
		t.Fatal(open, err)
	}
	var paid atomic.Int64
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			err := bills.Pay(m.ctx, m.alice, m.personal, uuid.New(), open[0].ID,
				bills.Expense{Amount: numeric.MustParse("100"), AccountID: m.bank, Date: due}, bills.Settlement{})
			if err == nil {
				paid.Add(1)
			} else if !errors.Is(err, bills.ErrSettled) {
				t.Error(err)
			}
		})
		wg.Go(func() {
			if err := bills.Refresh(m.ctx, m.personal); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if paid.Load() != 3 {
		t.Errorf("%d payments went through, want 3", paid.Load())
	}
	m.balance(t, m.personal, m.bank, "-300.00")
}

func TestCancelingWhileLinkingNeverLeavesAPaidBill(t *testing.T) {
	m := newWorld(t)
	due := calendar.Today(m.ctx)
	if err := bills.Create(m.ctx, m.alice, m.personal, uuid.New(), bills.Terms{Name: "Agua", Amount: numeric.MustParse("50"), Currency: "MXN",
		Frequency: "weekly", Interval: 1, NextOn: due, CategoryID: m.food}); err != nil {
		t.Fatal(err)
	}
	open, err := bills.Open(m.ctx, m.personal)
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range open {
		id, err := movements.Record(m.ctx, m.alice, m.personal, uuid.New(), movements.Input{Type: "expense", Amount: numeric.MustParse("50"),
			AccountID: m.bank, CategoryID: m.food, Date: due})
		if err != nil {
			t.Fatal(err)
		}
		movement, err := movements.Find(m.ctx, m.personal, id)
		if err != nil {
			t.Fatal(err)
		}
		var wg sync.WaitGroup
		wg.Go(func() {
			if err := bills.Link(m.ctx, m.personal, o.ID, id, bills.Settlement{}); err != nil && !errors.Is(err, bills.ErrMovement) {
				t.Error(err)
			}
		})
		wg.Go(func() {
			if err := movements.Cancel(m.ctx, m.alice, m.personal, uuid.New(), movement, ""); err != nil {
				t.Error(err)
			}
		})
		wg.Wait()
	}
	if n := one[int64](t, m.ctx, `select count(*) from occurrence_payments p join transactions r on r.reversal_of_id = p.transaction_id
		where p.workspace_id = ? and p.reversed_at is null`, m.personal); n != 0 {
		t.Errorf("%d bills count a canceled expense", n)
	}
}

func TestConcurrentChecksAdjustOnce(t *testing.T) {
	m := newWorld(t)
	equity := one[uuid.UUID](t, m.ctx, `insert into accounts (workspace_id, name, kind, subtype) values (?, 'Adjustments', 'equity', 'adjustment') returning id`, m.personal)
	check := reconciliations.Check{AccountID: m.cash, AsOf: calendar.Today(m.ctx), Book: numeric.MustParse("0"), Observed: numeric.MustParse("75"), Note: "Encontrado"}
	var done atomic.Int64
	var wg sync.WaitGroup
	for range 6 {
		wg.Go(func() {
			err := reconciliations.Record(m.ctx, m.alice, m.personal, uuid.New(), check)
			if err == nil {
				done.Add(1)
			} else if !errors.Is(err, reconciliations.ErrChanged) {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if done.Load() != 1 {
		t.Errorf("%d checks went through, want 1", done.Load())
	}
	m.balance(t, m.personal, m.cash, "75.00")
	m.balance(t, m.personal, equity, "75.00")
}

package commits_test

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"uuid"

	"go.laravel.com/numeric"

	"app/internal/calendar"
	"app/internal/debts"
)

func TestConcurrentPaymentsNeverExceedTheDebt(t *testing.T) {
	m := newWorld(t)
	id, today := uuid.New(), calendar.Today(m.ctx)
	if err := debts.Create(m.ctx, m.alice, m.personal, debts.Opening{ID: id, Name: "Coche", Direction: debts.Owed, Currency: "MXN",
		Amount: numeric.MustParse("300"), AccountID: m.bank, Date: today}); err != nil {
		t.Fatal(err)
	}
	none := numeric.MustParse("0")
	entry := func(key uuid.UUID) debts.Entry {
		return debts.Entry{Key: key, AccountID: m.bank, Pesos: numeric.MustParse("100"), Interest: &none, Date: today}
	}
	var paid atomic.Int64
	var wg sync.WaitGroup
	repeated := uuid.New()
	for range 6 {
		wg.Go(func() {
			if err := debts.Pay(m.ctx, m.alice, m.personal, id, entry(repeated)); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	for range 8 {
		wg.Go(func() {
			err := debts.Pay(m.ctx, m.alice, m.personal, id, entry(uuid.New()))
			if err == nil {
				paid.Add(1)
			} else if !errors.Is(err, debts.ErrOver) {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	d, err := debts.Find(m.ctx, m.personal, id)
	if err != nil || paid.Load() != 2 || !d.Balance.IsZero() || d.Payments != 3 {
		t.Errorf("%d more payments, balance %s, %d in total: %v", paid.Load(), d.Balance, d.Payments, err)
	}
}

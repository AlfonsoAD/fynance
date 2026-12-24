package commits_test

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"uuid"

	"go.laravel.com/numeric"

	"app/internal/calendar"
	"app/internal/goals"
	"app/internal/ledger"
	"app/internal/movements"
)

func TestConcurrentReservationsNeverExceedTheAccount(t *testing.T) {
	m := newWorld(t)
	x := numeric.MustParse("300")
	deposit := m.movement("income", ledger.Debit(m.bank, x), ledger.Credit(m.food, x))
	deposit.OccurredOn = calendar.Today(m.ctx)
	m.post(t, deposit)
	ids := []uuid.UUID{uuid.New(), uuid.New()}
	for _, id := range ids {
		if err := goals.Create(m.ctx, m.alice, m.personal, id, goals.Terms{Name: "Meta", Target: numeric.MustParse("1000")}); err != nil {
			t.Fatal(err)
		}
	}
	var saved, spent atomic.Int64
	var wg sync.WaitGroup
	for i := range 10 {
		goal := ids[i%2]
		wg.Go(func() {
			err := goals.Apply(m.ctx, m.alice, m.personal, goal, goals.Change{ID: uuid.New(), Kind: goals.Reserve,
				AccountWorkspaceID: m.personal, AccountID: m.bank, Amount: numeric.MustParse("100")})
			if err == nil {
				saved.Add(1)
			} else if !errors.Is(err, goals.ErrFree) {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if saved.Load() != 3 {
		t.Errorf("%d reservations went through, want 3", saved.Load())
	}
	for i := range 10 {
		goal := ids[i%2]
		wg.Go(func() {
			_, err := movements.Record(m.ctx, m.alice, m.personal, uuid.New(), movements.Input{Type: movements.Expense, Amount: numeric.MustParse("100"),
				AccountID: m.bank, CategoryID: m.food, GoalID: goal, Date: calendar.Today(m.ctx)})
			if err == nil {
				spent.Add(1)
			} else if !errors.Is(err, goals.ErrGoal) {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if spent.Load() != 3 {
		t.Errorf("%d expenses used the goals, want 3", spent.Load())
	}
}

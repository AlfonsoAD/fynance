package commits_test

import (
	"sync"
	"sync/atomic"
	"testing"

	"go.laravel.com/date"

	"app/internal/twofactor"
)

func TestOneCodeOpensOneSession(t *testing.T) {
	m := newWorld(t)
	if err := twofactor.Begin(m.ctx, m.alice); err != nil {
		t.Fatal(err)
	}
	secret, err := twofactor.Pending(m.ctx, m.alice)
	if err != nil {
		t.Fatal(err)
	}
	code, err := twofactor.Code(secret, date.Now(m.ctx))
	if err != nil {
		t.Fatal(err)
	}
	recovery, err := twofactor.Confirm(m.ctx, m.alice, code)
	if err != nil || recovery == nil {
		t.Fatalf("not confirmed: %v", err)
	}
	one[int64](t, m.ctx, `update two_factor set last_step = 0 where user_id = ? returning user_id`, m.alice)
	for _, attempt := range []string{code, recovery[0]} {
		var accepted atomic.Int64
		var wg sync.WaitGroup
		for range 10 {
			wg.Go(func() {
				result, err := twofactor.Verify(m.ctx, m.alice, attempt)
				if err != nil {
					t.Error(err)
				}
				if result != twofactor.Rejected {
					accepted.Add(1)
				}
			})
		}
		wg.Wait()
		if n := accepted.Load(); n != 1 {
			t.Errorf("a code was accepted %d times, want 1", n)
		}
	}
}

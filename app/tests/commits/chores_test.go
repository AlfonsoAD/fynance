package commits_test

import (
	"sync"
	"testing"
	"uuid"

	"app/internal/calendar"
	"app/internal/chores"
)

func TestConcurrentVisitsKeepTheRotation(t *testing.T) {
	m := newWorld(t)
	first := one[uuid.UUID](t, m.ctx, `select id from workspace_members where workspace_id = ? and user_id = ?`, m.family, m.alice)
	second := one[uuid.UUID](t, m.ctx, `insert into workspace_members (workspace_id, user_id, role) values (?, ?, 'member') returning id`, m.family, m.bob)
	id := uuid.New()
	if err := chores.Create(m.ctx, m.alice, m.family, id, chores.Terms{Name: "Dishes", Effort: 1, Frequency: "daily",
		StartsOn: calendar.Today(m.ctx), Assignment: chores.Rotation, Members: []uuid.UUID{first, second}}); err != nil {
		t.Fatal(err)
	}
	one[uuid.UUID](t, m.ctx, `update chores set generated_until = generated_until - 10, next_position = next_position - 10 where id = ? returning id`, id)
	one[int64](t, m.ctx, `with gone as (delete from chore_turns where chore_id = ? and due_on > ? returning 1) select count(*) from gone`,
		id, calendar.Today(m.ctx).AddDays(4))

	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			if err := chores.Refresh(m.ctx, m.family); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if n := one[int64](t, m.ctx, `select count(*) from chore_turns where chore_id = ?`, id); n != 15 {
		t.Errorf("%d turns, want 15", n)
	}
	if n := one[int64](t, m.ctx, `select count(*) from (select member_id = lag(member_id) over (order by due_on) as repeated
		from chore_turns where chore_id = ?) t where repeated`, id); n != 0 {
		t.Errorf("%d people got two turns in a row", n)
	}
}

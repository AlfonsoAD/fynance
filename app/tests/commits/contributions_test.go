package commits_test

import (
	"sync"
	"testing"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/internal/calendar"
	"app/internal/contributions"
)

func TestConcurrentContributionsNeverOverfillADue(t *testing.T) {
	m := newWorld(t)
	for id, w := range map[uuid.UUID]uuid.UUID{m.giving: m.personal, m.received: m.family} {
		if _, err := db.Exec(m.ctx, `update accounts set subtype = 'contribution' where id = ? and workspace_id = ?`, id, w); err != nil {
			t.Fatal(err)
		}
	}
	member := one[uuid.UUID](t, m.ctx, `select id from workspace_members where workspace_id = ? and user_id = ?`, m.family, m.alice)
	start := calendar.Today(m.ctx)
	err := contributions.Agree(m.ctx, m.alice, m.family, contributions.Agreement{Method: "equal", Frequency: "weekly", StartsOn: start,
		Shares: []contributions.Share{{MemberID: member, Amount: numeric.MustParse("800")}}})
	if err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			_, err := contributions.Give(m.ctx, m.alice, m.family, uuid.New(), contributions.Gift{
				MemberID: member, Amount: numeric.MustParse("130"), FundID: m.fund, Date: start,
				Origin: &contributions.Origin{WorkspaceID: m.personal, AccountID: m.bank}})
			if err != nil {
				t.Error(err)
			}
		})
		wg.Go(func() {
			if err := contributions.Refresh(m.ctx, m.family); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()

	if n := one[int64](t, m.ctx, `select count(*) from contribution_dues d where d.workspace_id = ? and d.expected_amount <
		(select coalesce(sum(amount), 0) from contribution_allocations a where a.due_id = d.id and a.reversed_at is null)`, m.family); n != 0 {
		t.Errorf("%d dues received more than expected", n)
	}
	if got := one[string](t, m.ctx, `select sum(amount)::text from contribution_allocations where workspace_id = ? and reversed_at is null`, m.family); got != "1300.00" {
		t.Errorf("allocated %s, want 1300.00", got)
	}
	m.balance(t, m.family, m.fund, "1300.00")
	m.balance(t, m.personal, m.bank, "-1300.00")
}

func TestContributionToAnInvalidFundLeavesNothing(t *testing.T) {
	m := newWorld(t)
	member := one[uuid.UUID](t, m.ctx, `select id from workspace_members where workspace_id = ? and user_id = ?`, m.family, m.alice)
	_, err := contributions.Give(m.ctx, m.alice, m.family, uuid.New(), contributions.Gift{
		MemberID: member, Amount: numeric.MustParse("10"), FundID: m.bank, Date: calendar.Today(m.ctx),
		Origin: &contributions.Origin{WorkspaceID: m.personal, AccountID: m.bank}})
	if err != contributions.ErrAccount {
		t.Errorf("got %v", err)
	}
	m.balance(t, m.personal, m.bank, "0.00")
}

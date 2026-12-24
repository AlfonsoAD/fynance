package feature_test

import (
	"net/url"
	"testing"
	"uuid"

	"go.laravel.com/numeric"

	"app/internal/budgets"
	"app/internal/calendar"
	"app/tests"
)

func (s ledgerSpace) saveBudget(limits map[string]string) error {
	s.t.Helper()
	var items []budgets.Item
	for name, limit := range limits {
		items = append(items, budgets.Item{CategoryID: uuid.MustParse(s.idOf(name)), Limit: numeric.MustParse(limit)})
	}
	return budgets.Save(s.client.Context(), s.user.ID, s.id, calendar.Today(s.client.Context()), items)
}

func (s ledgerSpace) expectBudget(category, spent, remaining string) {
	s.t.Helper()
	b, err := budgets.Find(s.client.Context(), s.id, calendar.Today(s.client.Context()))
	if err != nil {
		s.t.Fatal(err)
	}
	for _, l := range b.Lines {
		if l.Name != category {
			continue
		}
		got := "none"
		if l.Remaining != nil {
			got = l.Remaining.String()
		}
		if l.Spent.String() != spent || got != remaining {
			s.t.Errorf("%s: spent %s remaining %s, want %s and %s", category, l.Spent, got, spent, remaining)
		}
	}
}

func TestBudgetCountsNetSpending(t *testing.T) {
	s := personalSpace(t)
	as := s.client.ActingAs(&s.user)
	record := func(form url.Values) {
		t.Helper()
		as.Post(s.path+"/movements", form).AssertValid()
	}
	s.expectBudget("Despensa", "0.00", "none")
	if err := s.saveBudget(map[string]string{"Despensa": "1000", "Comida": "0"}); err != nil {
		t.Fatal(err)
	}
	record(s.form("expense", "250", "Banco", "Despensa", ""))
	s.expectBudget("Despensa", "250.00", "750.00")
	record(s.form("refund", "50", "Banco", "Despensa", ""))
	s.expectBudget("Despensa", "200.00", "800.00")
	s.month("0.00", "200.00")
	record(s.form("transfer", "300", "Banco", "", "Efectivo"))
	record(s.form("expense", "900", "Tarjeta", "Despensa", ""))
	record(s.form("transfer", "900", "Banco", "", "Tarjeta"))
	s.expectBudget("Despensa", "1100.00", "-100.00")
	record(s.form("expense", "10", "Efectivo", "Comida", ""))
	s.expectBudget("Comida", "10.00", "-10.00")
	record(s.form("expense", "20", "Efectivo", "Salud", ""))
	s.expectBudget("Salud", "20.00", "none")

	last := s.form("expense", "70", "Banco", "Despensa", "")
	last.Set("date", calendar.MonthOf(calendar.Today(s.client.Context())).AddDays(-1).String())
	record(last)
	s.expectBudget("Despensa", "1100.00", "-100.00")

	b, _ := budgets.Find(s.client.Context(), s.id, calendar.Today(s.client.Context()))
	if b.Limit.String() != "1000.00" || b.Spent.String() != "1110.00" || b.Unplanned.String() != "20.00" {
		t.Errorf("totals: %+v", b)
	}
	if err := s.saveBudget(map[string]string{"Despensa": "1500"}); err != nil {
		t.Fatal(err)
	}
	s.expectBudget("Despensa", "1100.00", "400.00")
	s.expectBudget("Comida", "10.00", "none")
	s.balances(map[string]string{"Tarjeta": "0.00"})
}

func TestBudgetRules(t *testing.T) {
	s := personalSpace(t)
	if err := s.saveBudget(map[string]string{"Sueldo": "10"}); err != budgets.ErrCategory {
		t.Errorf("income category: %v", err)
	}
	if err := s.saveBudget(map[string]string{"Comida": "-1"}); err != budgets.ErrLimit {
		t.Errorf("negative limit: %v", err)
	}
	past := calendar.Today(s.client.Context()).AddMonths(-1)
	if err := budgets.Save(s.client.Context(), s.user.ID, s.id, past, nil); err != budgets.ErrMonth {
		t.Errorf("past month: %v", err)
	}
	as := s.client.ActingAs(&s.user)
	as.Put(s.path+"/budget", url.Values{"month": {"2020-01"}}).AssertInvalid("month")
	as.Get(s.path + "/budget?month=bogus").AssertOK()
	as.Get(s.path+"/budget?month=2020-01").AssertOK().AssertProp("canEdit", false)
}

func TestRefundToCardLowersDebt(t *testing.T) {
	s := personalSpace(t)
	as := s.client.ActingAs(&s.user)
	as.Post(s.path+"/movements", s.form("expense", "400", "Tarjeta", "Comida", "")).AssertValid()
	as.Post(s.path+"/movements", s.form("refund", "150", "Tarjeta", "Comida", "")).AssertValid()
	as.Post(s.path+"/movements", s.form("refund", "1", "Banco", "Sueldo", "")).AssertInvalid("category")
	s.balances(map[string]string{"Tarjeta": "250.00"})
	s.month("0.00", "250.00")
}

func TestFamilyBudgetPermissions(t *testing.T) {
	client := tests.New(t)
	alice, bob := register(t, client, "Alice"), register(t, client, "Bob")
	home := family(t, client, alice)
	join(t, client, home, alice, bob, "member")
	month := url.Values{"month": {calendar.Today(client.Context()).String()[:7]}}
	client.ActingAs(&bob).Get(home+"/budget").AssertOK().AssertProp("canEdit", false)
	client.ActingAs(&bob).Put(home+"/budget", month).AssertForbidden()
	client.ActingAs(&alice).Put(home+"/budget", month).AssertValid()
	client.ActingAs(&bob).Get(space(t, client, alice, "personal") + "/budget").AssertNotFound()
}

package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/date"

	"app/internal/accounts"
	"app/internal/advice"
	"app/internal/bills"
	"app/internal/budgets"
)

func (s ledgerSpace) expectAdvice(want ...string) []advice.Advice {
	s.t.Helper()
	s.as().Get(s.path).AssertOK()
	ctx := s.client.Context()
	list, err := accounts.List(ctx, s.id)
	if err != nil {
		s.t.Fatal(err)
	}
	budget, err := budgets.Find(ctx, s.id, s.today())
	if err != nil {
		s.t.Fatal(err)
	}
	due, err := bills.Open(ctx, s.id)
	if err != nil {
		s.t.Fatal(err)
	}
	got, err := advice.For(ctx, s.id, advice.Situation{Free: accounts.Available(list), Due: due, Budget: budget})
	if err != nil {
		s.t.Fatal(err)
	}
	names := []string{}
	for _, a := range got {
		names = append(names, a.Kind+" "+a.Category)
	}
	if len(names) != len(want) {
		s.t.Fatalf("advice %q, want %q", names, want)
	}
	for i := range names {
		if names[i] != want[i] {
			s.t.Fatalf("advice %q, want %q", names, want)
		}
	}
	return got
}

func (s ledgerSpace) spendOn(day date.Date, amount, category string) {
	s.t.Helper()
	form := s.form("expense", amount, "Banco", category, "")
	form.Set("date", day.String())
	s.as().Post(s.path+"/movements", form).AssertValid()
}

func TestAdviceIgnoresPlannedSpending(t *testing.T) {
	s := personalSpace(t)
	s.client.TravelTo(time.Date(2027, 4, 5, 18, 0, 0, 0, time.UTC))
	s.expectAdvice()
	if err := s.saveBudget(map[string]string{"Servicios": "500", "Despensa": "300"}); err != nil {
		t.Fatal(err)
	}
	s.as().Post(s.path+"/bills", s.bill("Luz", "450", "MXN", "monthly", s.today())).AssertValid()
	s.expectAdvice()
	s.as().Post(s.due(s.open()[0])+"/pay", s.payment("450")).AssertValid()
	s.expectAdvice()
	s.spendOn(s.today(), "200", "Despensa")
	s.expectAdvice("pace Despensa")
	s.spendOn(s.today(), "150", "Despensa")
	s.expectAdvice("over Despensa")
}

func TestAdviceComparesWithPastMonths(t *testing.T) {
	s := personalSpace(t)
	s.client.TravelTo(time.Date(2027, 4, 20, 18, 0, 0, 0, time.UTC))
	s.spendOn(s.today(), "400", "Comida")
	for months := 1; months <= 3; months++ {
		s.expectAdvice()
		s.spendOn(s.today().AddMonths(-months), "100", "Comida")
	}
	got := s.expectAdvice("unusual Comida")
	if got[0].Amount.String() != "300.00" || got[0].Base.String() != "100.00" {
		t.Errorf("got %+v", got[0])
	}
	if err := s.saveBudget(map[string]string{"Comida": "1000"}); err != nil {
		t.Fatal(err)
	}
	s.expectAdvice()
}

func TestAdviceWarnsWhenBillsDoNotFit(t *testing.T) {
	s := personalSpace(t)
	s.as().Post(s.path+"/bills", s.bill("Renta", "1500", "MXN", "once", s.today().AddDays(3))).AssertValid()
	got := s.expectAdvice("short ")
	if got[0].Left.String() != "-400.00" {
		t.Errorf("left %s", got[0].Left)
	}
	s.as().Post(s.path+"/movements", url.Values(s.form("income", "3000", "Banco", "Sueldo", ""))).AssertValid()
	s.expectAdvice()
}

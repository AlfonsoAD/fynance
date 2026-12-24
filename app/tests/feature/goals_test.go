package feature_test

import (
	"net/url"
	"strings"
	"testing"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/laraveltest"

	"app/internal/accounts"
	"app/internal/calendar"
	"app/internal/goals"
	"app/internal/movements"
)

func (s ledgerSpace) as() *laraveltest.Client { return s.client.ActingAs(&s.user) }

func (s ledgerSpace) goal(name, target, on string) uuid.UUID {
	s.t.Helper()
	id := uuid.New()
	s.as().Post(s.path+"/goals", url.Values{"id": {id.String()}, "name": {name}, "amount": {target}, "target_on": {on}}).AssertValid()
	return id
}

func reservation(kind, amount, account string) url.Values {
	return url.Values{"key": {uuid.New().String()}, "kind": {kind}, "amount": {amount}, "account": {account}}
}

func (s ledgerSpace) expectGoal(goal uuid.UUID, held, used, missing string) {
	s.t.Helper()
	g, err := goals.Find(s.client.Context(), s.id, goal)
	if err != nil {
		s.t.Fatal(err)
	}
	if g.Held.String() != held || g.Used.String() != used || g.Missing.String() != missing {
		s.t.Errorf("held %s used %s missing %s, want %s %s %s", g.Held, g.Used, g.Missing, held, used, missing)
	}
}

func TestSettingMoneyAsideIsNotSpending(t *testing.T) {
	s := personalSpace(t)
	trip := s.goal("Vacaciones", "2000", "")
	path := s.path + "/goals/" + trip.String()
	first := reservation("reserve", "700", s.idOf("Banco"))
	s.as().Post(path+"/reservations", first).AssertValid()
	s.as().Post(path+"/reservations", first).AssertValid()
	s.expectGoal(trip, "700.00", "0.00", "1300.00")
	s.balances(map[string]string{"Banco": "1000.00"})
	s.month("0.00", "0.00")
	s.as().Get(s.path).AssertOK().AssertProp("available", "1100.00").AssertProp("reserved", "700.00").AssertProp("free", "400.00")

	other := s.goal("Compu", "5000", "")
	s.as().Post(s.path+"/goals/"+other.String()+"/reservations", reservation("reserve", "300.01", s.idOf("Banco"))).AssertInvalid("amount")
	s.as().Post(path+"/reservations", reservation("release", "700.01", s.idOf("Banco"))).AssertInvalid("amount")
	s.as().Post(path+"/reservations", reservation("reserve", "10", s.idOf("Tarjeta"))).AssertInvalid("account")
	s.as().Post(path+"/reservations", reservation("release", "200", s.idOf("Banco"))).AssertValid()
	s.expectGoal(trip, "500.00", "0.00", "1500.00")

	s.as().Delete(path).AssertValid()
	s.as().Get(s.path).AssertProp("reserved", "0.00")
	s.as().Post(path+"/reservations", reservation("reserve", "1", s.idOf("Banco"))).AssertInvalid("account")
}

func TestExpenseUsesMoneySetAside(t *testing.T) {
	s := personalSpace(t)
	trip := s.goal("Vacaciones", "1000", "")
	reserve := func(amount, account string) {
		t.Helper()
		s.as().Post(s.path+"/goals/"+trip.String()+"/reservations", reservation("reserve", amount, s.idOf(account))).AssertValid()
	}
	reserve("500", "Banco")
	reserve("100", "Efectivo")

	form := s.form("expense", "550", "Tarjeta", "Otros", "")
	form.Set("goal", trip.String())
	s.as().Post(s.path+"/movements", form).AssertValid()
	s.as().Post(s.path+"/movements", form).AssertValid()
	s.expectGoal(trip, "50.00", "550.00", "400.00")
	s.month("0.00", "550.00")

	bought := s.list(movements.Filter{Direction: "out"})[0]
	if bought.Goal != "Vacaciones" {
		t.Errorf("goal %q", bought.Goal)
	}
	form.Set("key", uuid.New().String())
	form.Set("amount", "200")
	s.as().Put(s.path+"/movements/"+bought.ID.String(), form).AssertValid()
	s.expectGoal(trip, "400.00", "200.00", "400.00")

	corrected := s.list(movements.Filter{Direction: "out"})[0]
	s.as().Post(s.path+"/movements/"+corrected.ID.String()+"/cancel", url.Values{"key": {uuid.New().String()}}).AssertValid()
	s.expectGoal(trip, "600.00", "0.00", "400.00")

	form.Set("key", uuid.New().String())
	form.Set("amount", "900")
	s.as().Post(s.path+"/movements", form).AssertValid()
	s.expectGoal(trip, "0.00", "600.00", "400.00")
	form.Set("key", uuid.New().String())
	s.as().Post(s.path+"/movements", form).AssertInvalid("goal")
}

func TestClosedGoalKeepsItsExpenses(t *testing.T) {
	s := personalSpace(t)
	trip := s.goal("Vacaciones", "500", "")
	s.as().Post(s.path+"/goals/"+trip.String()+"/reservations", reservation("reserve", "300", s.idOf("Banco"))).AssertValid()
	form := s.form("expense", "100", "Banco", "Otros", "")
	form.Set("goal", trip.String())
	s.as().Post(s.path+"/movements", form).AssertValid()
	s.as().Delete(s.path + "/goals/" + trip.String()).AssertValid()

	form.Set("key", uuid.New().String())
	s.as().Post(s.path+"/movements", form).AssertInvalid("goal")
	bought := s.list(movements.Filter{Direction: "out"})[0]
	form.Set("amount", "120")
	s.as().Put(s.path+"/movements/"+bought.ID.String(), form).AssertValid()
	s.expectGoal(trip, "180.00", "120.00", "200.00")
	s.as().Get(s.path).AssertProp("reserved", "0.00")
}

func TestReservedAccountCannotBeArchived(t *testing.T) {
	s := personalSpace(t)
	trip := s.goal("Vacaciones", "500", "")
	s.as().Post(s.path+"/goals/"+trip.String()+"/reservations", reservation("reserve", "100", s.idOf("Efectivo"))).AssertValid()
	s.as().Post(s.path+"/movements", s.form("transfer", "100", "Efectivo", "", "Banco")).AssertValid()
	if err := accounts.Archive(s.client.Context(), s.id, uuid.MustParse(s.idOf("Efectivo"))); err != accounts.ErrReserved {
		t.Errorf("archive: %v", err)
	}
}

func TestGoalPace(t *testing.T) {
	s := personalSpace(t)
	today := calendar.Today(s.client.Context())
	for _, c := range []struct {
		on     date.Date
		amount string
		every  string
	}{
		{today.AddDays(21), "333.34", "week"},
		{today.AddDays(22), "250.00", "week"},
		{today.AddMonths(6), "166.67", "month"},
	} {
		g, err := goals.Find(s.client.Context(), s.id, s.goal("Meta", "1000", c.on.String()))
		if err != nil {
			t.Fatal(err)
		}
		if g.Pace == nil || g.Pace.Amount.String() != c.amount || g.Pace.Every != c.every {
			t.Errorf("%s: pace %+v, want %s a %s", c.on, g.Pace, c.amount, c.every)
		}
	}
	s.as().Post(s.path+"/goals", url.Values{"id": {uuid.New().String()}, "name": {"Tarde"}, "amount": {"10"}, "target_on": {today.String()}}).AssertInvalid("target_on")
	s.as().Post(s.path+"/goals", url.Values{"id": {uuid.New().String()}, "name": {"Nada"}, "amount": {"0"}}).AssertInvalid("amount")
}

func TestFamilyGoalKeepsAccountsPrivate(t *testing.T) {
	h := newHousehold(t)
	trip := h.home.goal("Viaje familiar", "3000", "")
	path := h.home.path + "/goals/" + trip.String()
	secret := h.purse.idOf("Nómina secreta")
	bob, alice := h.purse.as(), h.home.as()
	bob.Post(path+"/reservations", reservation("reserve", "400", secret)).AssertValid()
	h.home.expectGoal(trip, "400.00", "0.00", "2600.00")
	bob.Get(h.purse.path).AssertOK().AssertProp("reserved", "400.00")
	if body := alice.Get(path).AssertOK().Body; !strings.Contains(body, "Bob") || strings.Contains(body, "Nómina secreta") {
		t.Error("the family should see who saved, not in which account")
	}
	if body := bob.Get(path).AssertOK().Body; !strings.Contains(body, "Nómina secreta") {
		t.Error("Bob should see his own account")
	}

	alice.Post(path+"/reservations", reservation("reserve", "1", secret)).AssertInvalid("account")
	bob.Post(path+"/reservations", reservation("reserve", "1", h.home.idOf("Fondo"))).AssertInvalid("account")
	bob.Post(h.home.path+"/goals", url.Values{"id": {uuid.New().String()}, "name": {"X"}, "amount": {"1"}}).AssertForbidden()
	bob.Delete(path).AssertForbidden()
	alice.Get(h.purse.path + "/goals").AssertNotFound()

	bought := h.purse.form("expense", "150", "Nómina secreta", "Otros", "")
	bought.Set("goal", trip.String())
	bob.Post(h.purse.path+"/movements", bought).AssertValid()
	h.home.expectGoal(trip, "250.00", "150.00", "2600.00")

	alice.Delete(h.home.path + "/members/" + h.bobID.String()).AssertValid()
	h.home.expectGoal(trip, "0.00", "150.00", "2850.00")
	bob.Get(h.purse.path).AssertProp("reserved", "0.00")
	bob.Get(path).AssertNotFound()
}

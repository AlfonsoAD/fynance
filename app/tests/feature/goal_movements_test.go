package feature_test

import (
	"net/url"
	"strings"
	"testing"
	"uuid"

	"app/internal/accounts"
	"app/internal/calendar"
	"app/internal/movements"
)

func (s ledgerSpace) reserve(goal uuid.UUID, amount, account string) {
	s.t.Helper()
	s.as().Post(s.path+"/goals/"+goal.String()+"/reservations", reservation("reserve", amount, s.idOf(account))).AssertValid()
}

func (s ledgerSpace) tied(goal uuid.UUID, kind, amount, account, category, to string) url.Values {
	form := s.form(kind, amount, account, category, to)
	form.Set("goal", goal.String())
	return form
}

func (s ledgerSpace) record(form url.Values) movements.Movement {
	s.t.Helper()
	s.as().Post(s.path+"/movements", form).AssertValid()
	newest := movements.Movement{}
	for _, m := range s.list(movements.Filter{}) {
		if newest.ID.String() < m.ID.String() {
			newest = m
		}
	}
	return newest
}

func (s ledgerSpace) cancel(m movements.Movement) url.Values {
	return url.Values{"key": {uuid.New().String()}}
}

func (s ledgerSpace) expectFree(goals, cards, free string) {
	s.t.Helper()
	s.as().Get(s.path).AssertOK().AssertProp("reserved", goals).AssertProp("reservedForCards", cards).AssertProp("free", free)
}

func TestGoalPurchaseByCardStaysReservedUntilPaid(t *testing.T) {
	s := personalSpace(t)
	trip := s.goal("Viaje", "1000", "")
	s.reserve(trip, "500", "Banco")
	s.expectFree("500.00", "0.00", "600.00")

	s.record(s.form("expense", "200", "Tarjeta", "Comida", ""))
	bought := s.record(s.tied(trip, "expense", "400", "Tarjeta", "Otros", ""))
	s.expectFree("100.00", "400.00", "600.00")
	path := s.path + "/goals/" + trip.String() + "/reservations"
	s.as().Post(path, reservation("reserve", "500.01", s.idOf("Banco"))).AssertInvalid("amount")

	s.record(s.form("transfer", "200", "Banco", "", "Tarjeta"))
	s.expectFree("100.00", "400.00", "400.00")
	s.record(s.form("transfer", "150", "Banco", "", "Tarjeta"))
	s.expectFree("100.00", "250.00", "400.00")
	s.record(s.form("expense", "80", "Tarjeta", "Comida", ""))
	s.expectFree("100.00", "250.00", "400.00")
	s.record(s.form("transfer", "250", "Banco", "", "Tarjeta"))
	s.expectFree("100.00", "0.00", "400.00")
	s.record(s.form("expense", "90", "Tarjeta", "Comida", ""))
	s.expectFree("100.00", "0.00", "400.00")

	s.as().Post(s.path+"/movements/"+bought.ID.String()+"/cancel", s.cancel(bought)).AssertValid()
	s.expectGoal(trip, "500.00", "0.00", "500.00")
}

func TestPurchaseBackedByTwoAccounts(t *testing.T) {
	s := personalSpace(t)
	trip := s.goal("Viaje", "1000", "")
	s.reserve(trip, "300", "Banco")
	s.reserve(trip, "100", "Efectivo")
	s.record(s.tied(trip, "expense", "450", "Tarjeta", "Otros", ""))
	s.expectFree("0.00", "400.00", "700.00")
	s.record(s.form("transfer", "350", "Banco", "", "Tarjeta"))
	s.expectFree("0.00", "100.00", "650.00")
	s.record(s.form("transfer", "100", "Banco", "", "Tarjeta"))
	s.expectFree("0.00", "0.00", "650.00")
}

func TestRefundGoesBackToTheGoal(t *testing.T) {
	s := personalSpace(t)
	trip := s.goal("Viaje", "1000", "")
	s.reserve(trip, "500", "Banco")
	bought := s.record(s.tied(trip, "expense", "300", "Banco", "Otros", ""))
	s.expectGoal(trip, "200.00", "300.00", "500.00")

	refund := s.record(s.tied(trip, "refund", "120", "Efectivo", "Otros", ""))
	s.expectGoal(trip, "320.00", "180.00", "500.00")
	s.as().Post(s.path+"/movements/"+bought.ID.String()+"/cancel", s.cancel(bought)).AssertInvalid("movement")

	form := s.tied(trip, "refund", "400", "Efectivo", "Otros", "")
	s.as().Put(s.path+"/movements/"+refund.ID.String(), form).AssertValid()
	s.expectGoal(trip, "500.00", "0.00", "500.00")
	s.as().Post(s.path+"/movements", s.tied(trip, "refund", "1", "Efectivo", "Otros", "")).AssertInvalid("goal")

	s.record(s.tied(trip, "expense", "450", "Efectivo", "Otros", ""))
	refund = s.list(movements.Filter{Direction: "in"})[0]
	s.as().Post(s.path+"/movements/"+refund.ID.String()+"/cancel", s.cancel(refund)).AssertInvalid("movement")
	s.expectGoal(trip, "50.00", "450.00", "500.00")
}

func TestRefundToCard(t *testing.T) {
	s := personalSpace(t)
	trip := s.goal("Viaje", "1000", "")
	s.reserve(trip, "500", "Banco")
	s.record(s.form("expense", "200", "Tarjeta", "Comida", ""))
	s.record(s.tied(trip, "expense", "300", "Tarjeta", "Otros", ""))
	s.expectFree("200.00", "300.00", "600.00")

	refund := s.record(s.tied(trip, "refund", "100", "Tarjeta", "Otros", ""))
	s.expectFree("300.00", "200.00", "600.00")
	s.expectGoal(trip, "300.00", "200.00", "500.00")
	s.as().Post(s.path+"/movements/"+refund.ID.String()+"/cancel", s.cancel(refund)).AssertValid()
	s.expectFree("200.00", "300.00", "600.00")

	s.record(s.form("transfer", "500", "Banco", "", "Tarjeta"))
	s.expectFree("200.00", "0.00", "400.00")
	s.as().Post(s.path+"/movements", s.tied(trip, "refund", "100", "Tarjeta", "Otros", "")).AssertInvalid("goal")
	s.record(s.form("refund", "100", "Tarjeta", "Otros", ""))
	s.expectFree("200.00", "0.00", "400.00")
}

func TestTransferCarriesTheGoal(t *testing.T) {
	s := personalSpace(t)
	s.as().Post(s.path+"/accounts", account("Ahorro", "savings", "0")).AssertValid()
	trip := s.goal("Viaje", "1000", "")
	s.reserve(trip, "500", "Banco")

	plain := s.record(s.form("transfer", "50", "Banco", "", "Ahorro"))
	s.expectFree("500.00", "0.00", "550.00")
	s.as().Post(s.path+"/movements/"+plain.ID.String()+"/cancel", s.cancel(plain)).AssertValid()

	moved := s.record(s.tied(trip, "transfer", "600", "Banco", "", "Ahorro"))
	if moved.Goal != "Viaje" {
		t.Errorf("goal %q", moved.Goal)
	}
	s.expectGoal(trip, "500.00", "0.00", "500.00")
	s.expectFree("0.00", "0.00", "500.00")
	s.as().Post(s.path+"/movements", s.tied(trip, "transfer", "10", "Banco", "", "Ahorro")).AssertInvalid("goal")

	form := s.tied(trip, "transfer", "300", "Banco", "", "Ahorro")
	s.as().Put(s.path+"/movements/"+moved.ID.String(), form).AssertValid()
	s.expectFree("200.00", "0.00", "600.00")
	for _, m := range s.list(movements.Filter{}) {
		if m.Kind == "transfer" && !m.Canceled {
			moved = m
		}
	}
	s.as().Post(s.path+"/goals/"+trip.String()+"/reservations", reservation("release", "300", s.idOf("Ahorro"))).AssertValid()
	s.as().Post(s.path+"/movements/"+moved.ID.String()+"/cancel", s.cancel(moved)).AssertInvalid("movement")
	s.balances(map[string]string{"Ahorro": "300.00", "Banco": "700.00"})
}

func TestBillPaidWithAGoal(t *testing.T) {
	s := personalSpace(t)
	fund := s.goal("Seguro", "900", "")
	s.reserve(fund, "300", "Banco")
	bill := s.bill("Seguro del auto", "250", "MXN", "once", calendar.Today(s.client.Context()))
	s.as().Post(s.path+"/bills", bill).AssertValid()
	payment := s.payment("250")
	payment.Set("goal", fund.String())
	due := s.due(s.open()[0])
	s.as().Post(due+"/pay", payment).AssertValid()
	s.as().Post(due+"/pay", payment).AssertValid()
	s.expectGoal(fund, "50.00", "250.00", "600.00")
	paid := s.list(movements.Filter{Direction: "out"})[0]
	s.as().Post(s.path+"/movements/"+paid.ID.String()+"/cancel", s.cancel(paid)).AssertValid()
	s.expectGoal(fund, "300.00", "0.00", "600.00")
	if len(s.open()) != 1 {
		t.Error("the bill should be due again")
	}
}

func TestWarnsWhenAnAccountNoLongerCoversItsGoals(t *testing.T) {
	s := personalSpace(t)
	trip := s.goal("Viaje", "2000", "")
	s.reserve(trip, "900", "Banco")
	covered := s.as().Get(s.path + "/goals").AssertOK().Body
	s.record(s.form("expense", "150", "Banco", "Comida", ""))
	short := s.as().Get(s.path + "/goals").AssertOK().Body
	const warning = `held":"900.00","balance":"850.00"`
	clean := func(body string) string { return strings.ReplaceAll(body, "&quot;", `"`) }
	if strings.Contains(clean(covered), warning) || !strings.Contains(clean(short), warning) {
		t.Error("the warning should appear only once the account falls short")
	}
	s.expectFree("900.00", "0.00", "50.00")
}

func TestAccountBackingACardCannotBeArchived(t *testing.T) {
	s := personalSpace(t)
	trip := s.goal("Viaje", "500", "")
	s.reserve(trip, "100", "Efectivo")
	s.record(s.tied(trip, "expense", "100", "Tarjeta", "Otros", ""))
	s.record(s.form("transfer", "100", "Efectivo", "", "Banco"))
	if err := accounts.Archive(s.client.Context(), s.id, uuid.MustParse(s.idOf("Efectivo"))); err != accounts.ErrReserved {
		t.Errorf("archive: %v", err)
	}
}

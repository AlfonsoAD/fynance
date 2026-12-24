package feature_test

import (
	"net/url"
	"strings"
	"testing"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/internal/budgets"
	"app/internal/calendar"
	"app/internal/debts"
	"app/internal/movements"
)

func (s ledgerSpace) debt(name, direction, currency, amount string, extra url.Values) debts.Debt {
	s.t.Helper()
	id := uuid.New()
	form := url.Values{"id": {id.String()}, "name": {name}, "direction": {direction}, "currency": {currency}, "amount": {amount},
		"date": {s.today().String()}, "frequency": {"monthly"}, "interval": {"1"}}
	for k, v := range extra {
		form[k] = v
	}
	s.as().Post(s.path+"/debts", form).AssertValid()
	s.as().Post(s.path+"/debts", form).AssertValid()
	return s.find(id)
}

func (s ledgerSpace) today() date.Date { return calendar.Today(s.client.Context()) }

func (s ledgerSpace) find(id uuid.UUID) debts.Debt {
	s.t.Helper()
	d, err := debts.Find(s.client.Context(), s.id, id)
	if err != nil {
		s.t.Fatal(err)
	}
	return d
}

func (s ledgerSpace) debtPath(d debts.Debt) string { return s.path + "/debts/" + d.ID.String() }

func (s ledgerSpace) debtPayment(pesos, total, interest string) url.Values {
	v := url.Values{"key": {uuid.New().String()}, "amount": {pesos}, "account": {s.idOf("Banco")}, "date": {s.today().String()}}
	if total != "" {
		v.Set("total", total)
	}
	if interest != "" {
		v.Set("interest", interest)
	}
	return v
}

func (s ledgerSpace) expectDebt(d debts.Debt, balance, interest string, pending int64) {
	s.t.Helper()
	got := s.find(d.ID)
	if got.Balance.String() != balance || got.Interest.String() != interest || got.Pending != pending {
		s.t.Errorf("balance %s interest %s pending %d, want %s, %s, %d", got.Balance, got.Interest, got.Pending, balance, interest, pending)
	}
}

func (s ledgerSpace) payments(d debts.Debt) []debts.Payment {
	s.t.Helper()
	list, err := debts.Payments(s.client.Context(), s.id, d.ID)
	if err != nil {
		s.t.Fatal(err)
	}
	return list
}

func (s ledgerSpace) bookBalance(name string) string {
	s.t.Helper()
	got, err := db.SelectOne[string](s.client.Context(), `select sum(e.credit - e.debit)::numeric(20,2)::text from transaction_entries e
		join accounts a on a.id = e.account_id where a.workspace_id = ? and a.name = ?`, s.id, name)
	if err != nil {
		s.t.Fatal(err)
	}
	return got
}

func TestDollarPaymentLowersOnlyThePrincipal(t *testing.T) {
	s := personalSpace(t)
	s.record(s.form("income", "9000", "Banco", "Sueldo", ""))
	car := s.debt("Camioneta", "owed", "USD", "10000", nil)
	s.expectDebt(car, "10000.00", "0.00", 0)
	s.balances(map[string]string{"Banco": "10000.00"})

	pay := s.debtPayment("6300", "350", "70")
	s.as().Post(s.debtPath(car)+"/payments", pay).AssertValid()
	s.as().Post(s.debtPath(car)+"/payments", pay).AssertValid()
	s.expectDebt(car, "9720.00", "70.00", 0)
	s.balances(map[string]string{"Banco": "3700.00"})
	s.month("9000.00", "1260.00")
	month, err := movements.Month(s.client.Context(), s.id)
	if err != nil || month.Debts.String() != "5040.00" {
		t.Errorf("principal this month %s %v", month.Debts, err)
	}
	p := s.payments(car)
	if len(p) != 1 || p[0].Rate == nil || p[0].Rate.String() != "18.00" {
		t.Errorf("payments %+v", p)
	}
	budget, err := budgets.Find(s.client.Context(), s.id, s.today())
	if err != nil || budget.Unplanned.String() != "1260.00" {
		t.Errorf("spending %s %v", budget.Unplanned, err)
	}

	s.as().Delete(s.debtPath(car) + "/payments/" + p[0].ID.String()).AssertValid()
	s.as().Delete(s.debtPath(car) + "/payments/" + p[0].ID.String()).AssertValid()
	s.expectDebt(car, "10000.00", "0.00", 0)
	s.balances(map[string]string{"Banco": "10000.00"})
	s.month("9000.00", "0.00")
}

func TestUnknownInterestWaitsAndNeverGuesses(t *testing.T) {
	s := personalSpace(t)
	loan := s.debt("Banco azul", "owed", "MXN", "7000", nil)
	s.as().Post(s.debtPath(loan)+"/payments", s.debtPayment("550", "", "")).AssertValid()
	s.expectDebt(loan, "7000.00", "0.00", 1)
	s.month("0.00", "0.00")
	s.balances(map[string]string{"Banco": "450.00"})

	path := s.debtPath(loan) + "/payments/" + s.payments(loan)[0].ID.String()
	s.as().Get(path + "/edit").AssertOK()
	s.as().Put(path, url.Values{"amount": {"551"}}).AssertInvalid("interest")
	for range 2 {
		s.as().Put(path, url.Values{"amount": {"50"}}).AssertValid()
	}
	s.expectDebt(loan, "6500.00", "50.00", 0)
	if got := s.bookBalance("Banco azul"); got != "6500.00" {
		t.Errorf("book balance %s", got)
	}
	s.month("0.00", "50.00")
	s.as().Put(path, url.Values{"amount": {"0"}}).AssertValid()
	s.expectDebt(loan, "6450.00", "0.00", 0)
	s.as().Put(path, url.Values{"amount": {"550"}}).AssertValid()
	s.expectDebt(loan, "7000.00", "550.00", 0)
	s.balances(map[string]string{"Banco": "450.00"})
	s.month("0.00", "550.00")
	s.as().Get(s.path + "/history").AssertOK()
	s.as().Get(s.path + "/export/movements.csv").AssertOK()
}

func TestBorrowedMoneyIsNotIncome(t *testing.T) {
	s := personalSpace(t)
	loan := s.debt("Tía", "owed", "MXN", "3000", url.Values{"account": {s.idOf("Banco")}})
	s.balances(map[string]string{"Banco": "4000.00"})
	s.month("0.00", "0.00")
	dollars := s.debt("Primo", "owed", "USD", "100", url.Values{"account": {s.idOf("Efectivo")}, "pesos": {"1780"}})
	s.balances(map[string]string{"Efectivo": "1880.00"})
	s.expectDebt(dollars, "100.00", "0.00", 0)

	s.as().Post(s.debtPath(loan)+"/payments", s.debtPayment("3000.01", "", "0")).AssertInvalid("interest")
	s.balances(map[string]string{"Banco": "4000.00"})
	s.as().Post(s.debtPath(loan)+"/payments", s.debtPayment("1000", "", "0")).AssertValid()
	s.as().Delete(s.debtPath(loan)).AssertInvalid("debt")
	s.as().Delete(s.debtPath(loan) + "/payments/" + s.payments(loan)[0].ID.String()).AssertValid()
	s.as().Delete(s.debtPath(loan)).AssertValid()
	s.balances(map[string]string{"Banco": "1000.00"})
	s.as().Post(s.debtPath(loan)+"/payments", s.debtPayment("10", "", "0")).AssertInvalid("payment")
	s.debt("Tía", "owed", "MXN", "10", nil)
}

func TestMoneyLentComesBack(t *testing.T) {
	s := personalSpace(t)
	lent := s.debt("Beto", "lent", "MXN", "600", url.Values{"account": {s.idOf("Banco")}, "has_installment": {"true"}})
	s.balances(map[string]string{"Banco": "400.00"})
	s.month("0.00", "0.00")
	if lent.Installment != nil {
		t.Error("money lent has no installments to pay")
	}
	s.as().Post(s.debtPath(lent)+"/payments", s.debtPayment("630", "", "30")).AssertValid()
	s.expectDebt(lent, "0.00", "30.00", 0)
	s.balances(map[string]string{"Banco": "1030.00"})
	s.month("30.00", "0.00")
	if got := s.bookBalance("Beto"); got != "0.00" {
		t.Errorf("book balance %s", got)
	}
}

func TestInstallmentsShowUpAsDuePayments(t *testing.T) {
	s := personalSpace(t)
	first := s.today().AddDays(3)
	car := s.debt("Camioneta", "owed", "USD", "400", url.Values{"has_installment": {"true"}, "installment_amount": {"350"}, "next_on": {first.String()}})
	due := s.expectOpen(first.String() + " 350.00 USD")[0]
	s.as().Get(s.due(due)).AssertRedirect(s.debtPath(car) + "/payments/create?due=" + due.ID.String())
	s.as().Post(s.due(due)+"/pay", s.payment("10")).AssertInvalid("payment")
	s.as().Delete(s.path + "/bills/" + due.ScheduleID.String()).AssertInvalid("payment")
	s.as().Get(s.path + "/bills/" + due.ScheduleID.String() + "/edit").AssertRedirect(s.debtPath(car) + "/edit")

	pay := s.debtPayment("900", "350", "")
	pay.Set("due", due.ID.String())
	s.as().Post(s.debtPath(car)+"/payments", pay).AssertValid()
	s.as().Post(s.debtPath(car)+"/payments", pay).AssertValid()
	s.expectOpen()
	if next := s.find(car.ID).NextDue; next == nil || *next != first.AddMonths(1) {
		t.Errorf("next due %v", next)
	}
	again := s.debtPayment("10", "5", "0")
	again.Set("due", due.ID.String())
	s.as().Post(s.debtPath(car)+"/payments", again).AssertInvalid("due")

	path := s.debtPath(car) + "/payments/" + s.payments(car)[0].ID.String()
	s.as().Put(path, url.Values{"amount": {"50"}}).AssertValid()
	s.expectDebt(car, "100.00", "50.00", 0)
	s.expectOpen()
	s.as().Delete(path).AssertValid()
	s.expectDebt(car, "400.00", "0.00", 0)
	s.expectOpen(first.String() + " 350.00 USD")

	change := url.Values{"name": {"Pickup"}, "has_installment": {"true"}, "installment_amount": {"200"}, "frequency": {"monthly"}, "interval": {"1"}, "next_on": {first.String()}}
	s.as().Put(s.debtPath(car), change).AssertValid()
	s.expectOpen(first.String() + " 200.00 USD")
	if got := s.find(car.ID); got.Name != "Pickup" || got.Installment == nil || got.Installment.Name != "Pickup" {
		t.Errorf("got %+v", got)
	}

	s.as().Post(s.debtPath(car)+"/payments", s.debtPayment("900", "400", "0")).AssertValid()
	s.expectOpen()
	s.as().Delete(s.debtPath(car) + "/payments/" + s.payments(car)[0].ID.String()).AssertValid()
	s.expectOpen(first.String() + " 200.00 USD")
	change.Set("has_installment", "false")
	s.as().Put(s.debtPath(car), change).AssertValid()
	s.expectOpen()
}

func TestInvalidDebtsAndPaymentsAreRejected(t *testing.T) {
	s := personalSpace(t)
	base := url.Values{"name": {"X"}, "direction": {"owed"}, "currency": {"USD"}, "amount": {"100"}, "date": {s.today().String()}, "frequency": {"monthly"}, "interval": {"1"}, "next_on": {s.today().String()}}
	try := func(field, key, value string) {
		t.Helper()
		form := url.Values{"id": {uuid.New().String()}}
		for k, v := range base {
			form[k] = v
		}
		form.Set(key, value)
		s.as().Post(s.path+"/debts", form).AssertInvalid(field)
	}
	try("amount", "amount", "0")
	try("date", "date", s.today().AddDays(1).String())
	try("name", "name", "banco")
	try("account", "account", s.idOf("Tarjeta"))
	try("pesos", "account", s.idOf("Banco"))
	try("installment_amount", "has_installment", "true")

	d := s.debt("Coche", "owed", "USD", "100", nil)
	pay := func(field string, form url.Values) {
		t.Helper()
		s.as().Post(s.debtPath(d)+"/payments", form).AssertInvalid(field)
	}
	pay("total", s.debtPayment("100", "", "0"))
	pay("interest", s.debtPayment("100", "5", "6"))
	pay("interest", s.debtPayment("5000", "101", "0"))
	early := s.debtPayment("100", "5", "0")
	early.Set("date", s.today().AddDays(-1).String())
	pay("date", early)
	s.balances(map[string]string{"Banco": "1000.00"})
	page := s.as().Get(s.path + "/accounts").AssertOK().Body
	if strings.Contains(page, "Coche") {
		t.Error("a debt is not an account people manage")
	}
	for _, path := range []string{"/debts", "/debts/create", "/debts/create?direction=lent", "/debts/" + d.ID.String(), "/debts/" + d.ID.String() + "/edit", "/debts/" + d.ID.String() + "/payments/create", "/more"} {
		s.as().Get(s.path + path).AssertOK()
	}
}

func TestDebtsStayInTheirWorkspace(t *testing.T) {
	s := personalSpace(t)
	d := s.debt("Privada", "owed", "MXN", "100", nil)
	bob := register(t, s.client, "Bob")
	s.client.ActingAs(&bob).Get(s.debtPath(d)).AssertNotFound()
	s.client.ActingAs(&bob).Post(s.debtPath(d)+"/payments", s.debtPayment("10", "", "0")).AssertNotFound()
	theirs := space(t, s.client, bob, "personal")
	s.client.ActingAs(&bob).Get(theirs + "/debts/" + d.ID.String()).AssertNotFound()

	home := family(t, s.client, s.user)
	join(t, s.client, home, s.user, bob, "member")
	s.client.ActingAs(&bob).Get(home + "/debts").AssertOK()
	s.client.ActingAs(&bob).Get(home + "/debts/create").AssertForbidden()
}

package feature_test

import (
	"net/url"
	"testing"
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/internal/bills"
	"app/internal/calendar"
)

func (s ledgerSpace) bill(name, amount, currency, frequency string, next date.Date) url.Values {
	s.t.Helper()
	category := "Servicios"
	if s.path != space(s.t, s.client, s.user, "personal") {
		category = "Mantenimiento"
	}
	return url.Values{"id": {uuid.New().String()}, "name": {name}, "amount": {amount}, "currency": {currency}, "frequency": {frequency},
		"interval": {"1"}, "next_on": {next.String()}, "category": {s.idOf(category)}}
}

func (s ledgerSpace) open() []bills.Occurrence {
	s.t.Helper()
	if err := bills.Refresh(s.client.Context(), s.id); err != nil {
		s.t.Fatal(err)
	}
	list, err := bills.Open(s.client.Context(), s.id)
	if err != nil {
		s.t.Fatal(err)
	}
	return list
}

func (s ledgerSpace) expectOpen(want ...string) []bills.Occurrence {
	s.t.Helper()
	list := s.open()
	got := []string{}
	for _, o := range list {
		got = append(got, o.DueOn.String()+" "+o.Remaining.String()+" "+o.Currency)
	}
	if len(got) != len(want) {
		s.t.Fatalf("open %v, want %v", got, want)
	}
	for i := range got {
		if got[i] != want[i] {
			s.t.Fatalf("open %v, want %v", got, want)
		}
	}
	return list
}

func (s ledgerSpace) due(o bills.Occurrence) string { return s.path + "/due/" + o.ID.String() }

func (s ledgerSpace) payment(amount string) url.Values {
	return url.Values{"key": {uuid.New().String()}, "amount": {amount}, "account": {s.idOf("Banco")},
		"date": {calendar.Today(s.client.Context()).String()}}
}

func TestDuePaymentIsOnlyAReminderUntilPaid(t *testing.T) {
	s := personalSpace(t)
	as := s.client.ActingAs(&s.user)
	today := calendar.Today(s.client.Context())
	light := s.bill("Luz", "500", "MXN", "weekly", today.AddDays(20))
	as.Post(s.path+"/bills", light).AssertValid()
	as.Post(s.path+"/bills", light).AssertValid()
	first, second := today.AddDays(20).String(), today.AddDays(27).String()
	o := s.expectOpen(first+" 500.00 MXN", second+" 500.00 MXN")
	s.balances(map[string]string{"Banco": "1000.00"})

	partial := s.payment("200")
	as.Post(s.due(o[0])+"/pay", partial).AssertValid()
	as.Post(s.due(o[0])+"/pay", partial).AssertValid()
	s.balances(map[string]string{"Banco": "800.00"})
	s.expectOpen(first+" 300.00 MXN", second+" 500.00 MXN")
	as.Post(s.due(o[0])+"/skip", url.Values{}).AssertInvalid("payment")

	// The bill came out lower than expected and that settles it.
	lower := s.payment("250")
	lower.Set("settles", "1")
	as.Post(s.due(o[0])+"/pay", lower).AssertValid()
	s.expectOpen(second + " 500.00 MXN")
	as.Post(s.due(o[0])+"/pay", s.payment("10")).AssertInvalid("payment")
	s.balances(map[string]string{"Banco": "550.00"})

	as.Post(s.due(o[1])+"/skip", url.Values{}).AssertValid()
	s.expectOpen()
}

func TestLinkingAnExpenseDoesNotSpendTwice(t *testing.T) {
	s := personalSpace(t)
	as := s.client.ActingAs(&s.user)
	today := calendar.Today(s.client.Context())
	as.Post(s.path+"/movements", s.form("expense", "480", "Banco", "Servicios", "")).AssertValid()
	as.Post(s.path+"/bills", s.bill("Internet", "480", "MXN", "once", today)).AssertValid()
	as.Post(s.path+"/bills", s.bill("Agua", "100", "MXN", "once", today)).AssertValid()
	open := s.expectOpen(today.String()+" 100.00 MXN", today.String()+" 480.00 MXN")
	movement, err := db.SelectOne[uuid.UUID](s.client.Context(), `select id from transactions where workspace_id = ? and kind = 'expense'`, s.id)
	if err != nil {
		t.Fatal(err)
	}
	link := url.Values{"movement": {movement.String()}}
	as.Post(s.due(open[1])+"/link", link).AssertValid()
	as.Post(s.due(open[0])+"/link", link).AssertInvalid("movement")
	s.expectOpen(today.String() + " 100.00 MXN")
	s.balances(map[string]string{"Banco": "520.00"})

	// Correcting the expense carries the payment along; canceling it makes the bill pending again.
	corrected := s.form("expense", "400", "Banco", "Servicios", "")
	as.Put(s.path+"/movements/"+movement.String(), corrected).AssertValid()
	s.expectOpen(today.String()+" 100.00 MXN", today.String()+" 80.00 MXN")
	replacement, err := db.SelectOne[uuid.UUID](s.client.Context(), `select id from transactions where replaces_id = ?`, movement)
	if err != nil {
		t.Fatal(err)
	}
	as.Post(s.path+"/movements/"+replacement.String()+"/cancel", url.Values{"key": {uuid.New().String()}}).AssertValid()
	s.expectOpen(today.String()+" 100.00 MXN", today.String()+" 480.00 MXN")
	as.Post(s.due(open[1])+"/link", url.Values{"movement": {replacement.String()}}).AssertInvalid("movement")
	s.balances(map[string]string{"Banco": "1000.00"})
}

func TestDollarsBecomePesosOnlyWhenPaid(t *testing.T) {
	s := personalSpace(t)
	as := s.client.ActingAs(&s.user)
	today := calendar.Today(s.client.Context())
	as.Post(s.path+"/bills", s.bill("Camioneta", "35", "USD", "monthly", today.AddDays(5))).AssertValid()
	day := today.AddDays(5).String()
	o := s.expectOpen(day + " 35.00 USD")
	s.balances(map[string]string{"Banco": "1000.00"})

	pay := s.payment("180")
	as.Post(s.due(o[0])+"/pay", pay).AssertInvalid("amount")
	pay.Set("applied", "36")
	as.Post(s.due(o[0])+"/pay", pay).AssertInvalid("applied")
	s.balances(map[string]string{"Banco": "1000.00"})
	pay.Set("applied", "10")
	as.Post(s.due(o[0])+"/pay", pay).AssertValid()
	s.expectOpen(day + " 25.00 USD")
	s.balances(map[string]string{"Banco": "820.00"})
}

func TestChangingABillKeepsThePast(t *testing.T) {
	s := personalSpace(t)
	start := time.Date(2027, 1, 31, 18, 0, 0, 0, time.UTC)
	s.client.TravelTo(start)
	as := s.client.ActingAs(&s.user)
	rent := s.bill("Renta", "900", "MXN", "monthly", date.Date{Year: 2027, Month: 1, Day: 31})
	as.Post(s.path+"/bills", rent).AssertValid()
	s.expectOpen("2027-01-31 900.00 MXN", "2027-02-28 900.00 MXN")

	s.client.TravelTo(start.AddDate(0, 0, 10))
	rent.Set("amount", "950")
	rent.Set("next_on", "2027-02-28")
	as.Put(s.path+"/bills/"+rent.Get("id"), rent).AssertValid()
	s.expectOpen("2027-01-31 900.00 MXN", "2027-02-28 950.00 MXN")

	s.client.TravelTo(time.Date(2027, 3, 15, 18, 0, 0, 0, time.UTC))
	s.expectOpen("2027-01-31 900.00 MXN", "2027-02-28 950.00 MXN", "2027-03-31 950.00 MXN")
	as.Delete(s.path + "/bills/" + rent.Get("id")).AssertValid()
	s.expectOpen("2027-01-31 900.00 MXN", "2027-02-28 950.00 MXN")
}

func TestBillsBelongToTheirSpace(t *testing.T) {
	h := newHousehold(t)
	h.home.t = t
	today := h.today
	form := h.home.bill("Luz", "300", "MXN", "once", today)
	h.client.ActingAs(&h.bob).Post(h.home.path+"/bills", form).AssertForbidden()
	h.client.ActingAs(&h.alice).Post(h.home.path+"/bills", form).AssertValid()
	o := h.home.expectOpen(today.String() + " 300.00 MXN")[0]

	bob := h.client.ActingAs(&h.bob)
	bob.Get(h.home.due(o)).AssertOK()
	bob.Get(h.purse.due(o)).AssertNotFound()
	foreign := url.Values{"key": {uuid.New().String()}, "amount": {"300"}, "account": {h.purse.idOf("Nómina secreta")}, "date": {today.String()}}
	bob.Post(h.home.due(o)+"/pay", foreign).AssertInvalid("account")
	bob.Post(h.home.due(o)+"/skip", url.Values{}).AssertForbidden()
	outsider := register(t, h.client, "Eve")
	h.client.ActingAs(&outsider).Get(h.home.path + "/bills").AssertNotFound()
}

func TestMovingABillWithAnUndonePaymentLeavesOneDate(t *testing.T) {
	s := personalSpace(t)
	s.client.TravelTo(time.Date(2027, 1, 5, 18, 0, 0, 0, time.UTC))
	rent := s.bill("Renta", "900", "MXN", "monthly", date.Date{Year: 2027, Month: 1, Day: 15})
	s.as().Post(s.path+"/bills", rent).AssertValid()
	due := s.expectOpen("2027-01-15 900.00 MXN")[0]
	s.as().Post(s.due(due)+"/pay", s.payment("900")).AssertValid()
	payments, err := bills.Payments(s.client.Context(), s.id, due.ID)
	if err != nil {
		t.Fatal(err)
	}
	s.as().Post(s.due(due)+"/payments/"+payments[0].ID.String()+"/unlink", url.Values{}).AssertValid()

	for _, day := range []string{"2027-01-20", "2027-01-15"} {
		rent.Set("next_on", day)
		s.as().Put(s.path+"/bills/"+rent.Get("id"), rent).AssertValid()
		s.expectOpen(day + " 900.00 MXN")
	}

	s.as().Post(s.due(due)+"/skip", url.Values{}).AssertValid()
	rent.Set("amount", "950")
	s.as().Put(s.path+"/bills/"+rent.Get("id"), rent).AssertValid()
	s.expectOpen()
}

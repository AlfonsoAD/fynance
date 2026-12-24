package feature_test

import (
	"net/url"
	"strconv"
	"strings"
	"testing"
	"uuid"

	"go.laravel.com/date"

	"app/internal/calendar"
	"app/internal/cards"
	"app/internal/movements"
	"app/tests"
)

func (s ledgerSpace) card(name string) cards.Card {
	s.t.Helper()
	card, err := cards.Find(s.client.Context(), s.id, uuid.MustParse(s.idOf(name)))
	if err != nil {
		s.t.Fatal(err)
	}
	return card
}

func (s ledgerSpace) on(day date.Date, form url.Values) {
	s.t.Helper()
	form.Set("date", day.String())
	s.client.ActingAs(&s.user).Post(s.path+"/movements", form).AssertValid()
}

func (s ledgerSpace) expectCycle(name, statement, paid, remaining, purchases string) {
	s.t.Helper()
	c := s.card(name).Cycle
	if c == nil || c.Statement == nil || c.Remaining == nil {
		s.t.Fatalf("%s has no statement: %+v", name, c)
	}
	got := []string{c.Statement.String(), c.Paid.String(), c.Remaining.String(), c.Purchases.String()}
	want := []string{statement, paid, remaining, purchases}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		s.t.Errorf("statement, paid, remaining, purchases = %v, want %v", got, want)
	}
}

func dates(closing date.Date) url.Values {
	return url.Values{"closing_day": {strconv.Itoa(closing.Day)}, "payment_days": {"20"}}
}

func TestCardStatementFollowsMovements(t *testing.T) {
	s := personalSpace(t)
	as := s.client.ActingAs(&s.user)
	path := s.path + "/cards/" + s.idOf("Tarjeta")
	today := calendar.Today(s.client.Context())
	closed := today.AddDays(-1)

	as.Get(path).AssertOK()
	if s.card("Tarjeta").Cycle != nil {
		t.Error("a card without dates has no cycle")
	}
	as.Put(path, dates(closed)).AssertValid()
	if c := s.card("Tarjeta").Cycle; c.ClosedOn != closed || c.DueOn != closed.AddDays(20) {
		t.Errorf("closed %s due %s", c.ClosedOn, c.DueOn)
	}

	s.on(closed, s.form("expense", "400", "Tarjeta", "Comida", ""))
	s.on(today, s.form("expense", "90", "Tarjeta", "Comida", ""))
	s.expectCycle("Tarjeta", "400.00", "0.00", "400.00", "90.00")

	latest := s.list(movements.Filter{Direction: "out"})[0].ID.String()
	as.Post(s.path+"/movements/"+latest+"/cancel", url.Values{"key": {uuid.New().String()}}).AssertValid()
	s.expectCycle("Tarjeta", "400.00", "0.00", "400.00", "0.00")

	s.on(today, s.form("transfer", "150", "Banco", "", "Tarjeta"))
	s.expectCycle("Tarjeta", "400.00", "150.00", "250.00", "0.00")

	as.Post(path+"/statement", url.Values{"closed_on": {closed.String()}, "amount": {"300"}}).AssertValid()
	s.expectCycle("Tarjeta", "300.00", "150.00", "150.00", "0.00")

	payment := s.list(movements.Filter{Search: "tarjeta"})
	for _, m := range payment {
		if m.Kind == "card_payment" {
			as.Post(s.path+"/movements/"+m.ID.String()+"/cancel", url.Values{"key": {uuid.New().String()}}).AssertValid()
		}
	}
	s.expectCycle("Tarjeta", "300.00", "0.00", "300.00", "0.00")

	s.on(today, s.form("transfer", "400", "Banco", "", "Tarjeta"))
	s.expectCycle("Tarjeta", "300.00", "400.00", "0.00", "0.00")
	s.balances(map[string]string{"Tarjeta": "0.00"})
}

func TestCardOpenedAfterClosingAsksForTheStatement(t *testing.T) {
	s := personalSpace(t)
	as := s.client.ActingAs(&s.user)
	as.Post(s.path+"/accounts", account("Nueva", "credit", "2300.50")).AssertValid()
	path := s.path + "/cards/" + s.idOf("Nueva")
	closed := calendar.Today(s.client.Context()).AddDays(-1)
	as.Put(path, dates(closed)).AssertValid()
	if c := s.card("Nueva").Cycle; c.Statement != nil || c.Remaining != nil {
		t.Error("the amount is unknown until someone enters it")
	}
	as.Post(path+"/statement", url.Values{"closed_on": {closed.AddDays(-1).String()}, "amount": {"1"}}).AssertInvalid("amount")
	as.Post(path+"/statement", url.Values{"closed_on": {closed.String()}, "amount": {"-1"}}).AssertInvalid("amount")
	as.Post(path+"/statement", url.Values{"closed_on": {closed.String()}, "amount": {"1800"}}).AssertValid()
	s.expectCycle("Nueva", "1800.00", "0.00", "1800.00", "0.00")
	as.Get(s.path).AssertOK()
}

func TestCardAccess(t *testing.T) {
	client := tests.New(t)
	alice, bob := register(t, client, "Alice"), register(t, client, "Bob")
	home := family(t, client, alice)
	join(t, client, home, alice, bob, "member")
	for _, a := range []url.Values{account("Tarjeta", "credit", "0"), account("Fondo", "cash", "0")} {
		client.ActingAs(&alice).Post(home+"/accounts", a).AssertValid()
	}
	s := ledgerSpace{t: t, client: client, user: alice, path: home, id: uuid.MustParse(strings.TrimPrefix(home, "/w/"))}
	path := home + "/cards/" + s.idOf("Tarjeta")
	form := url.Values{"closing_day": {"15"}, "payment_days": {"20"}}

	client.ActingAs(&bob).Get(path).AssertOK().AssertProp("canManage", false)
	client.ActingAs(&bob).Put(path, form).AssertForbidden()
	client.ActingAs(&alice).Put(path, url.Values{"closing_day": {"32"}, "payment_days": {"28"}}).AssertInvalid("closing_day", "payment_days")
	client.ActingAs(&alice).Put(home+"/cards/"+s.idOf("Fondo"), form).AssertNotFound()

	private := space(t, client, bob, "personal")
	client.ActingAs(&bob).Get(private + "/cards/" + s.idOf("Tarjeta")).AssertNotFound()
	client.ActingAs(&bob).Put(private+"/cards/"+s.idOf("Tarjeta"), form).AssertNotFound()
}

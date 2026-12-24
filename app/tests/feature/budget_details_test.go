package feature_test

import (
	"net/url"
	"testing"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/internal/budgets"
	"app/internal/calendar"
	"app/internal/movements"
)

func (s ledgerSpace) detail(category string, details ...budgets.DetailItem) error {
	s.t.Helper()
	return budgets.Save(s.client.Context(), s.user.ID, s.id, calendar.Today(s.client.Context()),
		[]budgets.Item{{CategoryID: uuid.MustParse(s.idOf(category)), Details: details}})
}

func (s ledgerSpace) line(category string) budgets.Line {
	s.t.Helper()
	b, err := budgets.Find(s.client.Context(), s.id, calendar.Today(s.client.Context()))
	if err != nil {
		s.t.Fatal(err)
	}
	for _, l := range b.Lines {
		if l.Name == category {
			return l
		}
	}
	s.t.Fatalf("no line %s", category)
	return budgets.Line{}
}

func (s ledgerSpace) expectDetail(name, spent, remaining string) {
	s.t.Helper()
	for _, d := range s.line("Suscripciones").Details {
		if d.Name == name {
			got := "none"
			if d.Remaining != nil {
				got = d.Remaining.String()
			}
			if d.Spent.String() != spent || got != remaining {
				s.t.Errorf("%s: spent %s remaining %s, want %s and %s", name, d.Spent, got, spent, remaining)
			}
			return
		}
	}
	s.t.Errorf("no detail %s", name)
}

func (s ledgerSpace) concept(name string) string {
	s.t.Helper()
	id, err := db.SelectOne[uuid.UUID](s.client.Context(), `select id from concepts where workspace_id = ? and name = ?`, s.id, name)
	if err != nil {
		s.t.Fatal(err)
	}
	return id.String()
}

func item(name, limit string) budgets.DetailItem {
	return budgets.DetailItem{Name: name, Limit: numeric.MustParse(limit)}
}

func TestBudgetDetailsFollowEachExpense(t *testing.T) {
	s := personalSpace(t)
	as := s.client.ActingAs(&s.user)
	if err := s.detail("Suscripciones", item("ChatGPT", "400"), item("Claude", "200.50")); err != nil {
		t.Fatal(err)
	}
	if got := s.line("Suscripciones").Limit.String(); got != "600.50" {
		t.Errorf("category limit %s, want the sum of its details", got)
	}

	form := s.form("expense", "450", "Banco", "Suscripciones", "")
	form.Set("concept", s.concept("ChatGPT"))
	as.Post(s.path+"/movements", form).AssertValid()
	as.Post(s.path+"/movements", s.form("expense", "30", "Banco", "Suscripciones", "")).AssertValid()
	s.expectDetail("ChatGPT", "450.00", "-50.00")
	if got := s.line("Suscripciones").Undetailed.String(); got != "30.00" {
		t.Errorf("undetailed %s, want 30.00", got)
	}

	refund := s.form("refund", "50", "Banco", "Suscripciones", "")
	refund.Set("concept", s.concept("ChatGPT"))
	as.Post(s.path+"/movements", refund).AssertValid()
	s.expectDetail("ChatGPT", "400.00", "0.00")

	original := s.list(movements.Filter{Search: "chatgpt", Direction: "out"})[0]
	form.Set("key", uuid.New().String())
	form.Set("amount", "150")
	form.Set("concept", s.concept("Claude"))
	as.Put(s.path+"/movements/"+original.ID.String(), form).AssertValid()
	s.expectDetail("ChatGPT", "-50.00", "450.00")
	s.expectDetail("Claude", "150.00", "50.50")

	wrong := s.form("expense", "10", "Banco", "Comida", "")
	wrong.Set("concept", s.concept("Claude"))
	as.Post(s.path+"/movements", wrong).AssertInvalid("concept")
}

func TestDetailsKeepTheirIdentity(t *testing.T) {
	s := personalSpace(t)
	if err := s.detail("Suscripciones", item("Netflix", "200"), item("Spotify", "100")); err != nil {
		t.Fatal(err)
	}
	netflix := s.concept("Netflix")
	form := s.form("expense", "200", "Banco", "Suscripciones", "")
	form.Set("concept", netflix)
	s.client.ActingAs(&s.user).Post(s.path+"/movements", form).AssertValid()

	renamed := item("Netflix Premium", "300")
	renamed.ConceptID = uuid.MustParse(netflix)
	if err := s.detail("Suscripciones", renamed); err != nil {
		t.Fatal(err)
	}
	s.expectDetail("Netflix Premium", "200.00", "100.00")
	options, err := movements.FormOptions(s.client.Context(), s.user.ID, s.id)
	if err != nil {
		t.Fatal(err)
	}
	if len(options.Concepts) != 1 || options.Concepts[0].Name != "Netflix Premium" {
		t.Errorf("options %+v", options.Concepts)
	}
	spotify := s.concept("Spotify")
	if err := s.detail("Suscripciones", renamed, item("spotify", "100")); err != nil {
		t.Fatal(err)
	}
	if got := s.concept("spotify"); got != spotify {
		t.Error("the same name created another detail")
	}

	for name, details := range map[string][]budgets.DetailItem{
		"repeated": {item("A", "1"), item(" a ", "2")}, "unnamed": {item(" ", "1")},
	} {
		if err := s.detail("Suscripciones", details...); err != budgets.ErrDetail {
			t.Errorf("%s: %v", name, err)
		}
	}
	if err := s.detail("Aportación al hogar", item("A", "1")); err != budgets.ErrCategory {
		t.Errorf("contributions can't be split: %v", err)
	}
}

func TestScheduledPaymentsFillTheirDetail(t *testing.T) {
	s := personalSpace(t)
	as := s.client.ActingAs(&s.user)
	today := calendar.Today(s.client.Context())
	bill := s.bill("Claude", "350", "MXN", "once", today)
	bill.Set("category", s.idOf("Suscripciones"))
	as.Post(s.path+"/bills", bill).AssertValid()

	as.Put(s.path+"/budget", url.Values{"month": {today.String()[:7]}, "items[0][id]": {s.idOf("Suscripciones")}, "items[0][limit]": {"0"},
		"items[0][details][0][name]": {"Claude"}, "items[0][details][0][limit]": {"350"}, "items[0][details][0][schedule]": {bill.Get("id")}}).AssertValid()
	as.Post(s.due(s.open()[0])+"/pay", s.payment("350")).AssertValid()
	s.expectDetail("Claude", "350.00", "0.00")
}

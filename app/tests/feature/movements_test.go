package feature_test

import (
	"net/url"
	"strings"
	"testing"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/internal/accounts"
	"app/internal/calendar"
	"app/internal/movements"
	"app/models"
	"app/tests"
)

type ledgerSpace struct {
	t      *testing.T
	client *laraveltest.Client
	user   models.User
	path   string
	id     uuid.UUID
}

func personalSpace(t *testing.T) ledgerSpace {
	client := tests.New(t)
	user := register(t, client, "Alice")
	s := ledgerSpace{t: t, client: client, user: user, path: space(t, client, user, "personal")}
	s.id = uuid.MustParse(strings.TrimPrefix(s.path, "/w/"))
	for _, a := range []url.Values{account("Banco", "bank", "1000"), account("Efectivo", "cash", "100"), account("Tarjeta", "credit", "0")} {
		client.ActingAs(&user).Post(s.path+"/accounts", a).AssertValid()
	}
	return s
}

func (s ledgerSpace) idOf(name string) string {
	s.t.Helper()
	id, err := db.SelectOne[uuid.UUID](s.client.Context(), `select id from accounts where workspace_id = ? and name = ?`, s.id, name)
	if err != nil {
		s.t.Fatal(err)
	}
	return id.String()
}

func (s ledgerSpace) form(kind, amount, account, category, to string) url.Values {
	v := url.Values{"key": {uuid.New().String()}, "type": {kind}, "amount": {amount}, "account": {s.idOf(account)},
		"date": {calendar.Today(s.client.Context()).String()}}
	if category != "" {
		v.Set("category", s.idOf(category))
	}
	if to != "" {
		v.Set("to", s.idOf(to))
	}
	return v
}

func (s ledgerSpace) balances(want map[string]string) {
	s.t.Helper()
	list, err := accounts.List(s.client.Context(), s.id)
	if err != nil {
		s.t.Fatal(err)
	}
	for _, a := range list {
		if w, ok := want[a.Name]; ok && a.Balance.String() != w {
			s.t.Errorf("%s: balance %s, want %s", a.Name, a.Balance, w)
		}
	}
}

func (s ledgerSpace) month(in, out string) {
	s.t.Helper()
	m, err := movements.Month(s.client.Context(), s.id)
	if err != nil {
		s.t.Fatal(err)
	}
	if m.In.String() != in || m.Out.String() != out {
		s.t.Errorf("month in %s out %s, want %s and %s", m.In, m.Out, in, out)
	}
}

func (s ledgerSpace) list(f movements.Filter) []movements.Movement {
	s.t.Helper()
	f.Limit = 50
	list, err := movements.List(s.client.Context(), s.id, f)
	if err != nil {
		s.t.Fatal(err)
	}
	return list
}

func TestRecordingMovements(t *testing.T) {
	s := personalSpace(t)
	as := s.client.ActingAs(&s.user)
	expense := s.form("expense", "250.50", "Banco", "Despensa", "")
	as.Post(s.path+"/movements", expense).AssertValid()
	as.Post(s.path+"/movements", expense).AssertValid()
	as.Post(s.path+"/movements", s.form("income", "500", "Banco", "Sueldo", "")).AssertValid()
	as.Post(s.path+"/movements", s.form("transfer", "200", "Banco", "", "Efectivo")).AssertValid()
	as.Post(s.path+"/movements", s.form("expense", "400", "Tarjeta", "Comida", "")).AssertValid()
	s.balances(map[string]string{"Banco": "1049.50", "Efectivo": "300.00", "Tarjeta": "400.00"})
	as.Post(s.path+"/movements", s.form("transfer", "400", "Banco", "", "Tarjeta")).AssertValid()

	s.balances(map[string]string{"Banco": "649.50", "Efectivo": "300.00", "Tarjeta": "0.00"})
	s.month("500.00", "650.50")
	s.client.AssertDatabaseHas("transactions", db.Values{"workspace_id": s.id, "kind": "card_payment"})
}

func TestInvalidMovementsAreRejected(t *testing.T) {
	s := personalSpace(t)
	as := s.client.ActingAs(&s.user)
	try := func(field string, change func(url.Values)) {
		t.Helper()
		form := s.form("expense", "10", "Banco", "Despensa", "Efectivo")
		change(form)
		as.Post(s.path+"/movements", form).AssertInvalid(field)
	}
	try("amount", func(v url.Values) { v.Set("amount", "0") })
	try("amount", func(v url.Values) { v.Set("amount", "-5") })
	try("amount", func(v url.Values) { v.Set("amount", "1.005") })
	try("category", func(v url.Values) { v.Set("category", s.idOf("Sueldo")) })
	try("category", func(v url.Values) { v.Set("category", s.idOf("Aportación al hogar")) })
	try("category", func(v url.Values) { v.Del("category") })
	try("account", func(v url.Values) { v.Set("account", s.idOf("Saldo inicial")) })
	try("account", func(v url.Values) { v.Set("account", s.idOf("Comida")) })
	try("date", func(v url.Values) { v.Set("date", calendar.Today(s.client.Context()).AddDays(1).String()) })
	try("to", func(v url.Values) { v.Set("type", "transfer"); v.Set("to", v.Get("account")) })
	try("account", func(v url.Values) {
		v.Set("type", "income")
		v.Set("category", s.idOf("Sueldo"))
		v.Set("account", s.idOf("Tarjeta"))
	})
	s.balances(map[string]string{"Banco": "1000.00"})
}

func TestCorrectionAndCancellationKeepHistory(t *testing.T) {
	s := personalSpace(t)
	as := s.client.ActingAs(&s.user)
	as.Post(s.path+"/movements", s.form("expense", "250", "Banco", "Despensa", "")).AssertValid()
	original := s.list(movements.Filter{Direction: "out"})[0]
	path := s.path + "/movements/" + original.ID.String()

	fix := s.form("expense", "205", "Efectivo", "Comida", "")
	as.Put(path, fix).AssertValid()
	as.Put(path, fix).AssertValid()
	s.balances(map[string]string{"Banco": "1000.00", "Efectivo": "-105.00"})
	s.month("0.00", "205.00")
	as.Put(path, s.form("expense", "1", "Banco", "Comida", "")).AssertInvalid("movement")

	list := s.list(movements.Filter{Direction: "out"})
	if len(list) != 1 || !list[0].Corrected || list[0].Canceled || list[0].Amount.String() != "205.00" {
		t.Fatalf("unexpected history: %+v", list)
	}
	path = s.path + "/movements/" + list[0].ID.String()
	as.Delete(s.path + "/categories/" + s.idOf("Comida")).AssertValid()
	key := uuid.New().String()
	as.Post(path+"/cancel", url.Values{"key": {key}, "reason": {"Duplicado"}}).AssertValid()
	as.Post(path+"/cancel", url.Values{"key": {uuid.New().String()}}).AssertInvalid("movement")
	s.balances(map[string]string{"Banco": "1000.00", "Efectivo": "100.00"})
	s.month("0.00", "0.00")
	if list = s.list(movements.Filter{Direction: "out"}); len(list) != 1 || !list[0].Canceled || list[0].CancelReason != "Duplicado" {
		t.Errorf("canceled movement should stay visible: %+v", list)
	}

	opening := s.list(movements.Filter{Search: "saldo inicial"})[0]
	as.Post(s.path+"/movements/"+opening.ID.String()+"/cancel", url.Values{"key": {key}}).AssertForbidden()
}

func TestHistoryFilters(t *testing.T) {
	s := personalSpace(t)
	as := s.client.ActingAs(&s.user)
	coffee := s.form("expense", "45", "Efectivo", "Comida", "")
	coffee.Set("memo", "Café 100%")
	coffee.Set("date", "2026-01-31")
	as.Post(s.path+"/movements", coffee).AssertValid()
	as.Post(s.path+"/movements", s.form("income", "500", "Banco", "Sueldo", "")).AssertValid()

	for name, c := range map[string]struct {
		filter movements.Filter
		want   int
	}{
		"accents":  {movements.Filter{Search: "cafe"}, 1},
		"wildcard": {movements.Filter{Search: "%"}, 1},
		"income":   {movements.Filter{Direction: "in"}, 1},
		"month":    {movements.Filter{Month: "2026-01"}, 1},
		"account":  {movements.Filter{Account: uuid.MustParse(s.idOf("Efectivo"))}, 2},
		"none":     {movements.Filter{Search: "xyz"}, 0},
	} {
		if got := len(s.list(c.filter)); got != c.want {
			t.Errorf("%s: %d results, want %d", name, got, c.want)
		}
	}
	as.Get(s.path + "/history?q=cafe&account=bogus&month=x&page=0").AssertOK()
}

func TestFamilyMovementPermissions(t *testing.T) {
	client := tests.New(t)
	alice, bob, carol := register(t, client, "Alice"), register(t, client, "Bob"), register(t, client, "Carol")
	home := family(t, client, alice)
	join(t, client, home, alice, bob, "member")
	join(t, client, home, alice, carol, "member")
	client.ActingAs(&alice).Post(home+"/accounts", account("Fondo", "cash", "500")).AssertValid()

	s := ledgerSpace{t: t, client: client, user: bob, path: home, id: uuid.MustParse(strings.TrimPrefix(home, "/w/"))}
	client.ActingAs(&bob).Post(home+"/movements", s.form("expense", "300", "Fondo", "Luz", "")).AssertValid()
	s.balances(map[string]string{"Fondo": "200.00"})
	id := s.list(movements.Filter{Direction: "out"})[0].ID.String()

	client.ActingAs(&carol).Get(home+"/movements/"+id).AssertOK().AssertProp("canChange", false)
	client.ActingAs(&carol).Get(home + "/movements/" + id + "/edit").AssertForbidden()
	client.ActingAs(&carol).Post(home+"/movements/"+id+"/cancel", url.Values{"key": {uuid.New().String()}}).AssertForbidden()

	private := space(t, client, alice, "personal")
	client.ActingAs(&alice).Get(private + "/movements/" + id).AssertNotFound()
	client.ActingAs(&bob).Get(private + "/history").AssertNotFound()
	client.ActingAs(&bob).Post(private+"/movements", s.form("expense", "1", "Fondo", "Luz", "")).AssertNotFound()
	foreign := s.form("expense", "1", "Fondo", "Luz", "")
	client.ActingAs(&alice).Post(private+"/movements", foreign).AssertInvalid("account")

	client.ActingAs(&alice).Post(home+"/movements/"+id+"/cancel", url.Values{"key": {uuid.New().String()}}).AssertValid()
	s.balances(map[string]string{"Fondo": "500.00"})
}

func TestShortcutsComeFromWhatThisPersonRepeats(t *testing.T) {
	client := tests.New(t)
	alice, bob := register(t, client, "Alice"), register(t, client, "Bob")
	home := family(t, client, alice)
	join(t, client, home, alice, bob, "member")
	client.ActingAs(&alice).Post(home+"/accounts", account("Fondo", "cash", "500")).AssertValid()
	s := ledgerSpace{t: t, client: client, user: alice, path: home, id: uuid.MustParse(strings.TrimPrefix(home, "/w/"))}
	spend := func(user models.User, category, memo string) {
		t.Helper()
		form := s.form("expense", "10", "Fondo", category, "")
		form.Set("memo", memo)
		client.ActingAs(&user).Post(home+"/movements", form).AssertValid()
	}
	shortcuts := func(user models.User) movements.Shortcuts {
		t.Helper()
		list, err := movements.FormShortcuts(client.Context(), user.ID, s.id, movements.Expense)
		if err != nil {
			t.Fatal(err)
		}
		return list
	}
	spend(alice, "Luz", "Recibo")
	if got := shortcuts(alice); len(got.Frequent) != 0 || len(got.Notes) != 1 {
		t.Fatalf("one expense isn't a habit yet: %+v", got)
	}
	spend(alice, "Luz", "Recibo")
	spend(alice, "Despensa", "")
	got := shortcuts(alice)
	if len(got.Frequent) != 1 || got.Frequent[0].CategoryID.String() != s.idOf("Luz") || got.Frequent[0].AccountID.String() != s.idOf("Fondo") {
		t.Errorf("frequent %+v, want only Luz with Fondo", got.Frequent)
	}
	if len(got.Notes) != 1 || got.Notes[0].Text != "Recibo" {
		t.Errorf("notes %+v, want Recibo once", got.Notes)
	}
	if other := shortcuts(bob); len(other.Frequent)+len(other.Notes) != 0 {
		t.Errorf("Bob is offered what Alice recorded: %+v", other)
	}

	id := s.list(movements.Filter{Search: "Luz"})[0].ID.String()
	client.ActingAs(&alice).Post(home+"/movements/"+id+"/cancel", url.Values{"key": {uuid.New().String()}}).AssertValid()
	if got := shortcuts(alice); len(got.Frequent) != 0 {
		t.Errorf("canceled expenses still count: %+v", got.Frequent)
	}
}

func TestRepeatingAndRecordingAnother(t *testing.T) {
	s := personalSpace(t)
	as := s.client.ActingAs(&s.user)
	form := s.form("expense", "80", "Banco", "Despensa", "")
	yesterday := calendar.Today(s.client.Context()).AddDays(-1).String()
	form.Set("date", yesterday)
	form.Set("another", "1")
	as.Post(s.path+"/movements", form).AssertRedirect(s.path + "/movements/create?date=" + yesterday + "&type=expense")

	id := s.list(movements.Filter{Direction: "out"})[0].ID.String()
	as.Get(s.path+"/movements/create?repeat="+id).AssertOK().AssertProp("type", "expense").AssertProp("repeated.id", id).AssertProp("original", nil)
	opening := s.list(movements.Filter{Search: "Saldo inicial"})[0].ID.String()
	as.Get(s.path + "/movements/create?repeat=" + opening).AssertNotFound()

	other := register(t, s.client, "Bob")
	s.client.ActingAs(&other).Get(space(t, s.client, other, "personal") + "/movements/create?repeat=" + id).AssertNotFound()
}

package feature_test

import (
	"net/url"
	"strings"
	"testing"
	"uuid"

	"app/internal/calendar"
	"app/internal/movements"
)

func (s ledgerSpace) check(account, book, observed, note string) (string, url.Values) {
	return s.path + "/accounts/" + s.idOf(account) + "/check", url.Values{"key": {uuid.New().String()}, "book": {book},
		"observed": {observed}, "note": {note}, "date": {calendar.Today(s.client.Context()).String()}}
}

func TestReconciliationExplainsTheDifference(t *testing.T) {
	s := personalSpace(t)
	as := s.client.ActingAs(&s.user)
	s.month("0.00", "0.00")

	path, form := s.check("Banco", "1000", "980", "")
	as.Get(path).AssertOK()
	as.Post(path, form).AssertInvalid("note")
	form.Set("note", "Comisión del banco")
	as.Post(path, form).AssertValid()
	as.Post(path, form).AssertValid()
	s.balances(map[string]string{"Banco": "980.00"})
	s.client.AssertDatabaseCount("reconciliations", 1)

	_, stale := s.check("Banco", "1000", "990", "x")
	as.Post(path, stale).AssertInvalid("observed")
	_, same := s.check("Banco", "980", "980", "")
	as.Post(path, same).AssertValid()

	card, more := s.check("Tarjeta", "0", "150", "Compra sin registrar")
	as.Post(card, more).AssertValid()
	s.balances(map[string]string{"Banco": "980.00", "Tarjeta": "150.00"})
	s.month("0.00", "0.00")

	_, early := s.check("Banco", "0", "0", "")
	early.Set("date", calendar.Today(s.client.Context()).AddDays(-1).String())
	as.Post(path, early).AssertInvalid("date")
}

func TestOnlyManagersReconcileTheHousehold(t *testing.T) {
	h := newHousehold(t)
	path, form := h.home.check("Fondo", "0", "50", "Efectivo encontrado")
	h.client.ActingAs(&h.bob).Post(path, form).AssertForbidden()
	h.client.ActingAs(&h.alice).Post(path, form).AssertValid()
	h.home.balances(map[string]string{"Fondo": "50.00"})
}

func TestExportListsEveryVersionSafely(t *testing.T) {
	s := personalSpace(t)
	as := s.client.ActingAs(&s.user)
	form := s.form("expense", "120.5", "Banco", "Servicios", "")
	form.Set("memo", `=HYPERLINK("x")`)
	as.Post(s.path+"/movements", form).AssertValid()
	original := s.list(movements.Filter{Direction: "out"})[0]
	as.Put(s.path+"/movements/"+original.ID.String(), s.form("expense", "100", "Banco", "Servicios", "")).AssertValid()

	page := as.Get(s.path + "/export/movements.csv?from=2020-01-01").AssertOK()
	page.AssertHeader("Cache-Control", "no-store")
	body := page.Body
	for _, want := range []string{"120.50", "100.00", "Reemplazado", "Vigente", `"'=HYPERLINK(""x"")"`, "Saldo inicial"} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %q in\n%s", want, body)
		}
	}
	if body := as.Get(s.path + "/export/movements.csv?to=2020-01-01").Body; strings.Count(body, "\n") != 1 {
		t.Errorf("expected only the header, got %q", body)
	}
	outsider := register(t, s.client, "Eve")
	s.client.ActingAs(&outsider).Get(s.path + "/export/movements.csv").AssertNotFound()
}

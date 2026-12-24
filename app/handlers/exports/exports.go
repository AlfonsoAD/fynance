package exports

import (
	"encoding/csv"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/web"

	"app/internal/audit"
	"app/internal/calendar"
	"app/internal/movements"
	"app/internal/workspaces"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	w, err := workspaces.FromRequest(r)
	if err != nil {
		return web.Fail(err)
	}
	today := calendar.Today(r)
	return inertia.Render("Export", inertia.Props{"workspace": w, "from": date.Date{Year: today.Year, Month: 1, Day: 1}, "to": today})
}

// Download lists every version of a movement with its status, so the ones in force add up to the balances.
func Download(r *web.Request) *web.Response {
	w, err := workspaces.FromRequest(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := audit.Record(r, audit.Event{Actor: models.CurrentUser(r).ID, Workspace: w.ID, Action: "export.download"}); err != nil {
		return web.Fail(err)
	}
	filter := movements.Filter{All: true}
	name := "movimientos"
	for _, bound := range []struct {
		param  string
		target **date.Date
	}{{"from", &filter.From}, {"to", &filter.To}} {
		if day, err := date.Parse(r.URL.Query().Get(bound.param)); err == nil {
			*bound.target = &day
			name += "-" + day.String()
		}
	}
	list, err := movements.List(r, w.ID, filter)
	if err != nil {
		return web.Fail(err)
	}

	text := func(key string) string { return lang.Get(r, "export."+key) }
	var out strings.Builder
	out.WriteString("\uFEFF") // Excel needs it to read accents
	rows := csv.NewWriter(&out)
	rows.UseCRLF = true
	header := []string{"date", "type", "concept", "detail", "from", "to", "amount", "note", "author", "status", "id"}
	for i, column := range header {
		header[i] = text(column)
	}
	if err := rows.Write(header); err != nil {
		return web.Fail(err)
	}
	for _, m := range list {
		status := "active"
		switch {
		case m.ReplacedBy != nil:
			status = "corrected"
		case m.Canceled:
			status = "canceled"
		}
		if err := rows.Write([]string{
			m.OccurredOn.String(), text(m.Kind), safe(concept(m)), safe(m.Concept), safe(m.CreditName), safe(m.DebitName), m.Amount.String(),
			safe(m.Memo), safe(m.Author), text(status), m.ID.String(),
		}); err != nil {
			return web.Fail(err)
		}
	}
	rows.Flush()
	if err := rows.Error(); err != nil {
		return web.Fail(err)
	}
	return web.Attachment(name+".csv", strings.NewReader(out.String())).WithHeader("Cache-Control", "no-store")
}

func concept(m movements.Movement) string {
	switch m.Kind {
	case "expense", "interest_paid", "debt_payment", "loan_given":
		return m.DebitName
	case "income", "refund", "interest_earned", "debt_collection", "loan_received":
		return m.CreditName
	case "contribution":
		return m.Contributor
	}
	return ""
}

// safe keeps a spreadsheet from running text that looks like a formula.
func safe(s string) string {
	if s != "" && strings.ContainsRune("=+-@\t\r", rune(s[0])) {
		return "'" + s
	}
	return s
}

package advice

import (
	"testing"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/internal/bills"
	"app/internal/budgets"
	"app/internal/cards"
	"app/internal/goals"
)

func day(t *testing.T, s string) date.Date {
	t.Helper()
	d, err := date.Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func kindOf(list []Advice) string {
	if len(list) == 0 {
		return ""
	}
	return list[0].Kind
}

func TestLimits(t *testing.T) {
	for _, c := range []struct {
		name, today, limit, spent, planned, pending, want string
	}{
		{"on pace", "2027-04-15", "1000", "500", "0", "0", ""},
		{"too fast", "2027-04-15", "1000", "800", "0", "0", Pace},
		{"first days", "2027-04-02", "1000", "300", "0", "0", ""},
		{"rent on the first day", "2027-04-01", "5000", "5000", "5000", "0", ""},
		{"rent and extras", "2027-04-10", "6000", "5800", "5000", "0", Pace},
		{"room taken by a bill", "2027-04-10", "1000", "400", "0", "500", Pace},
		{"bill does not fit", "2027-04-10", "1000", "600", "0", "500", Unpaid},
		{"past the limit", "2027-04-10", "1000", "1000.01", "0", "0", Over},
		{"zero limit", "2027-04-10", "0", "10", "0", "0", Over},
		{"zero limit unused", "2027-04-10", "0", "0", "0", "0", ""},
		{"used up near the end", "2027-04-28", "1000", "1000", "0", "0", Pace},
		{"used up on the last day", "2027-04-30", "1000", "1000", "0", "0", ""},
	} {
		limit := numeric.MustParse(c.limit)
		line := budgets.Line{Name: "Comida", Limit: &limit, Spent: numeric.MustParse(c.spent)}
		got := limits(day(t, c.today), line, numeric.MustParse(c.planned), numeric.MustParse(c.pending))
		if kindOf(got) != c.want {
			t.Errorf("%s: got %q, want %q", c.name, kindOf(got), c.want)
		}
	}
}

func TestPaceSaysHowMuchIsLeftPerDay(t *testing.T) {
	limit := numeric.MustParse("1000.00")
	line := budgets.Line{Limit: &limit, Spent: numeric.MustParse("760.00")}
	a := limits(day(t, "2027-04-16"), line, zero, numeric.MustParse("90.00"))[0]
	if a.Days != 15 || a.Left.String() != "150.00" || a.PerDay.String() != "10.00" {
		t.Errorf("days %d left %s per day %s", a.Days, a.Left, a.PerDay)
	}
}

func TestCommitments(t *testing.T) {
	today := day(t, "2027-04-10")
	card, remaining := uuid.New(), numeric.MustParse("300.00")
	due := func(on, amount, currency string) bills.Occurrence {
		return bills.Occurrence{DueOn: day(t, on), Remaining: numeric.MustParse(amount), Currency: currency}
	}
	s := Situation{
		Due: []bills.Occurrence{due("2027-04-08", "100.00", "MXN"), due("2027-04-25", "200.00", "MXN"),
			due("2027-04-26", "9000.00", "MXN"), due("2027-04-12", "20.00", "USD")},
		Cards: []cards.Card{{ID: card, Cycle: &cards.Cycle{DueOn: day(t, "2027-04-20"), Remaining: &remaining}}, {ID: uuid.New()}},
	}
	for free, want := range map[string]string{"599.99": Short, "600.00": Committed, "1200.00": Committed, "1200.01": ""} {
		s.Free = numeric.MustParse(free)
		if got := kindOf(commitments(today, s, nil)); got != want {
			t.Errorf("free %s: got %q, want %q", free, got, want)
		}
	}
	s.Free = numeric.MustParse("500.00")
	a := commitments(today, s, []goals.CardHold{{CardID: card, Amount: numeric.MustParse("250.00")}})[0]
	if a.Amount.String() != "350.00" || a.Left.String() != "150.00" || !a.Dollars {
		t.Errorf("with money kept for the card: %+v", a)
	}
}

func TestUnusual(t *testing.T) {
	for _, c := range []struct {
		name, current, past string
		months              int64
		want                string
	}{
		{"well above", "1500", "3000", 3, Unusual},
		{"little history", "1500", "3000", 2, ""},
		{"small amount", "250", "300", 3, ""},
		{"small share", "10300", "30000", 3, ""},
	} {
		h := history{Current: numeric.MustParse(c.current), Past: numeric.MustParse(c.past), Months: c.months}
		if got := kindOf(unusual("Comida", h)); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestTopKeepsTheMostUrgent(t *testing.T) {
	got := top([]Advice{{Kind: Unusual}, {Kind: Pace}, {Kind: Over}, {Kind: Short}})
	if len(got) != 3 || got[0].Kind != Short || got[1].Kind != Over || got[2].Kind != Pace {
		t.Errorf("got %+v", got)
	}
}

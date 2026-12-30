package chores

import (
	"strings"
	"testing"

	"go.laravel.com/date"
)

func TestDates(t *testing.T) {
	day := func(s string) date.Date {
		d, err := date.Parse(s)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	for _, c := range []struct {
		frequency, start string
		days             []int64
		want             string
	}{
		{"daily", "2027-01-30", nil, "01-30 01-31 02-01 02-02 02-03"},
		{"weekdays", "2027-01-01", []int64{0, 3}, "01-20 01-24 01-27 01-31 02-03"},
		{"weekly", "2027-01-05", nil, "01-26 02-02"},
		{"biweekly", "2027-01-05", nil, "02-02"},
		{"monthly", "2026-12-31", nil, "01-31"},
	} {
		chore := Chore{Frequency: c.frequency, StartsOn: day(c.start), Weekdays: Terms{Frequency: c.frequency, Days: c.days}.weekdays()}
		got := []string{}
		for _, d := range chore.dates(day("2027-01-20"), day("2027-02-03")) {
			got = append(got, d.String()[5:])
		}
		if strings.Join(got, " ") != c.want {
			t.Errorf("%s: got %v, want %s", c.frequency, got, c.want)
		}
	}
}

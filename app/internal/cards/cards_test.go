package cards

import (
	"testing"

	"go.laravel.com/date"
)

func TestLastClosing(t *testing.T) {
	for _, c := range []struct {
		today string
		day   int
		want  string
	}{
		{"2026-12-24", 15, "2026-12-15"},
		{"2026-12-15", 15, "2026-11-15"},
		{"2026-12-16", 15, "2026-12-15"},
		{"2027-01-10", 15, "2026-12-15"},
		{"2027-03-01", 31, "2027-02-28"},
		{"2028-03-01", 30, "2028-02-29"},
		{"2027-02-28", 31, "2027-01-31"},
		{"2027-05-01", 31, "2027-04-30"},
	} {
		today, err := date.Parse(c.today)
		if err != nil {
			t.Fatal(err)
		}
		if got := LastClosing(today, c.day).String(); got != c.want {
			t.Errorf("today %s, day %d: got %s, want %s", c.today, c.day, got, c.want)
		}
	}
}

package recurrence

import (
	"fmt"
	"testing"

	"go.laravel.com/date"
)

func day(t *testing.T, s string) date.Date {
	t.Helper()
	d, err := date.Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestBetween(t *testing.T) {
	for _, c := range []struct {
		frequency        string
		interval         int
		anchor, from, to string
		want             string
	}{
		{Monthly, 1, "2027-01-31", "2027-01-01", "2027-04-30", "[2027-01-31 2027-02-28 2027-03-31 2027-04-30]"},
		{Monthly, 2, "2027-01-10", "2027-02-01", "2027-06-01", "[2027-03-10 2027-05-10]"},
		{Weekly, 1, "2027-01-04", "2027-01-05", "2027-01-25", "[2027-01-11 2027-01-18 2027-01-25]"},
		{Semimonthly, 1, "2027-02-10", "2027-02-01", "2027-03-15", "[2027-02-15 2027-02-28 2027-03-15]"},
		{Annual, 1, "2028-02-29", "2028-01-01", "2030-12-31", "[2028-02-29 2029-02-28 2030-02-28]"},
		{Once, 1, "2027-05-05", "2027-01-01", "2027-12-31", "[2027-05-05]"},
		{Once, 1, "2027-05-05", "2027-06-01", "2027-12-31", "[]"},
	} {
		got := Rule{c.frequency, c.interval, day(t, c.anchor)}.Between(day(t, c.from), day(t, c.to))
		if fmt.Sprint(got) != c.want {
			t.Errorf("%s/%d from %s: got %v, want %s", c.frequency, c.interval, c.anchor, got, c.want)
		}
	}
}

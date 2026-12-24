// Package recurrence turns "every month on the 31st" into calendar dates.
package recurrence

import (
	"go.laravel.com/date"

	"app/internal/calendar"
)

const (
	Once        = "once"
	Weekly      = "weekly"
	Semimonthly = "semimonthly"
	Monthly     = "monthly"
	Annual      = "annual"
)

type Rule struct {
	Frequency string
	Interval  int
	Anchor    date.Date
}

// Between lists the dates from the anchor on that fall in [from, to].
func (r Rule) Between(from, to date.Date) []date.Date {
	var out []date.Date
	add := func(d date.Date) {
		if !d.Before(r.Anchor) && !d.Before(from) && !d.After(to) {
			out = append(out, d)
		}
	}
	interval := max(r.Interval, 1)
	switch r.Frequency {
	case Once:
		add(r.Anchor)
	case Weekly:
		for d := r.Anchor; !d.After(to); d = d.AddDays(7 * interval) {
			add(d)
		}
	case Semimonthly:
		for m := calendar.MonthOf(r.Anchor); !m.After(to); m = m.AddMonths(1) {
			add(DayIn(m, 15))
			add(DayIn(m, 31))
		}
	case Monthly, Annual:
		if r.Frequency == Annual {
			interval *= 12
		}
		for m := calendar.MonthOf(r.Anchor); !m.After(to); m = m.AddMonths(interval) {
			add(DayIn(m, r.Anchor.Day))
		}
	}
	return out
}

// DayIn returns the given day of the month, or its last day when the month is shorter.
func DayIn(month date.Date, day int) date.Date {
	month = calendar.MonthOf(month)
	last := month.AddMonths(1).AddDays(-1)
	return month.AddDays(min(day, last.Day) - 1)
}

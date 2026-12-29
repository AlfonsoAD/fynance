// Package advice turns budgets, due payments, and past spending into a few suggestions to spend less.
package advice

import (
	"cmp"
	"context"
	"slices"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/internal/bills"
	"app/internal/budgets"
	"app/internal/calendar"
	"app/internal/cards"
	"app/internal/goals"
)

const (
	Short     = "short"     // due payments cost more than the free money
	Over      = "over"      // a category went past its limit
	Unpaid    = "unpaid"    // what is left of a limit doesn't cover its due payments
	Committed = "committed" // due payments take at least half of the free money
	Pace      = "pace"      // a limit won't last until the end of the month
	Unusual   = "unusual"   // a category without a limit is well above its average
)

const (
	limit       = 3
	WindowDays  = 15
	minPaceUsed = 50
	paceLead    = 20
)

var (
	zero           = numeric.MustParse("0.00")
	hundred        = numeric.FromInt(100)
	unusualRatio   = numeric.MustParse("1.25")
	unusualMinimum = numeric.MustParse("200.00")
	priority       = []string{Short, Over, Unpaid, Committed, Pace, Unusual}
)

// Advice carries the numbers behind a suggestion. What Amount, Base, and Left mean depends on the kind.
type Advice struct {
	Kind     string           `json:"kind"`
	Category string           `json:"category"`
	Amount   numeric.Decimal  `json:"amount"`
	Base     numeric.Decimal  `json:"base"`
	Left     numeric.Decimal  `json:"left"`
	PerDay   *numeric.Decimal `json:"per_day"`
	Percent  int              `json:"percent"`
	Elapsed  int              `json:"elapsed"`
	Days     int              `json:"days"`
	Dollars  bool             `json:"dollars"` // some due payments are in dollars, so their cost isn't included
}

type Situation struct {
	Free   numeric.Decimal
	Cards  []cards.Card
	Due    []bills.Occurrence
	Budget budgets.Budget
}

func For(ctx context.Context, workspace uuid.UUID, s Situation) ([]Advice, error) {
	holds, err := goals.CardHolds(ctx, workspace)
	if err != nil {
		return nil, err
	}
	today := calendar.Today(ctx)
	history, err := findHistory(ctx, workspace, calendar.MonthOf(today))
	if err != nil {
		return nil, err
	}
	list := commitments(today, s, holds)
	for _, line := range s.Budget.Lines {
		if line.Limit != nil {
			list = append(list, limits(today, line, history[line.ID].Planned, pending(today, line.ID, s.Due))...)
		} else {
			list = append(list, unusual(line.Name, history[line.ID])...)
		}
	}
	return top(list), nil
}

func top(list []Advice) []Advice {
	slices.SortStableFunc(list, func(a, b Advice) int {
		return cmp.Compare(slices.Index(priority, a.Kind), slices.Index(priority, b.Kind))
	})
	return list[:min(len(list), limit)]
}

func commitments(today date.Date, s Situation, holds []goals.CardHold) []Advice {
	until := today.AddDays(WindowDays)
	total, dollars := zero, false
	for _, o := range s.Due {
		switch {
		case o.DueOn.After(until):
		case o.Currency == "MXN":
			total = total.Add(o.Remaining)
		default:
			dollars = true
		}
	}
	for _, c := range s.Cards {
		if c.Cycle == nil || c.Cycle.Remaining == nil || c.Cycle.DueOn.After(until) {
			continue
		}
		owed := *c.Cycle.Remaining
		// Goal money kept for this card already left the free money.
		for _, h := range holds {
			if h.CardID == c.ID {
				owed = owed.Sub(h.Amount)
			}
		}
		if owed.Sign() > 0 {
			total = total.Add(owed)
		}
	}
	if total.Sign() <= 0 {
		return []Advice{}
	}
	a := Advice{Kind: Committed, Amount: total, Base: s.Free, Left: s.Free.Sub(total), Days: WindowDays, Dollars: dollars}
	switch {
	case a.Left.Sign() < 0:
		a.Kind = Short
	case total.Add(total).Cmp(s.Free) < 0:
		return []Advice{}
	}
	return []Advice{a}
}

// pending is what the category still has to pay this month. The principal of a debt isn't spending.
func pending(today date.Date, category uuid.UUID, due []bills.Occurrence) numeric.Decimal {
	next := calendar.MonthOf(today).AddMonths(1)
	total := zero
	for _, o := range due {
		if o.CategoryID == category && o.DebtID == nil && o.Currency == "MXN" && o.DueOn.Before(next) {
			total = total.Add(o.Remaining)
		}
	}
	return total
}

// limits leaves planned spending out of the pace: paying the rent on the first day isn't spending too fast.
func limits(today date.Date, line budgets.Line, planned, pending numeric.Decimal) []Advice {
	left := line.Limit.Sub(line.Spent)
	a := Advice{Category: line.Name, Amount: pending, Base: *line.Limit, Left: left, Percent: line.Percent}
	if left.Sign() < 0 {
		a.Kind = Over
		return []Advice{a}
	}
	if pending.Cmp(left) > 0 {
		a.Kind = Unpaid
		return []Advice{a}
	}
	used, room := line.Spent.Sub(planned), line.Limit.Sub(planned).Sub(pending)
	if used.Sign() <= 0 || room.Sign() <= 0 {
		return nil
	}
	daysInMonth := calendar.MonthOf(today).AddMonths(1).AddDays(-1).Day
	a.Elapsed = today.Day * 100 / daysInMonth
	share := used.Mul(hundred).Div(room, 2)
	if share.Cmp(numeric.FromInt(int64(max(minPaceUsed, a.Elapsed+paceLead)))) < 0 {
		// Close to the end of the month nothing can lead by that much, but an empty limit still matters.
		if share.Cmp(hundred) < 0 || today.Day == daysInMonth {
			return nil
		}
	}
	a.Kind, a.Left, a.Days = Pace, left.Sub(pending), daysInMonth-today.Day+1
	perDay := a.Left.Div(numeric.FromInt(int64(a.Days)), 2)
	a.PerDay = &perDay
	return []Advice{a}
}

func unusual(category string, h history) []Advice {
	if h.Months < historyMonths {
		return nil
	}
	average := h.Past.Div(numeric.FromInt(historyMonths), 2)
	extra := h.Current.Sub(average)
	if extra.Cmp(unusualMinimum) < 0 || h.Current.Cmp(average.Mul(unusualRatio)) < 0 {
		return nil
	}
	return []Advice{{Kind: Unusual, Category: category, Amount: extra, Base: average, Left: h.Current}}
}

package calendar

import (
	"context"
	"time"
	_ "time/tzdata"

	"go.laravel.com/date"
)

var location = func() *time.Location {
	loc, err := time.LoadLocation("America/Matamoros")
	if err != nil {
		panic(err)
	}
	return loc
}()

func Today(ctx context.Context) date.Date {
	return date.TodayIn(ctx, location)
}

func MonthOf(d date.Date) date.Date {
	return date.Date{Year: d.Year, Month: d.Month, Day: 1}
}

// ParseMonth reads "2027-01" as the first day of that month.
func ParseMonth(s string) (date.Date, error) {
	return date.Parse(s + "-01")
}

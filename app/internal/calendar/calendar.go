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

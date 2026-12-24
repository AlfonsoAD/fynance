package bills

import (
	"context"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"
)

// Planned is what a scheduled payment adds up to in one month. Amount is empty for dollars: their cost in pesos isn't known yet.
type Planned struct {
	ID         uuid.UUID        `json:"id"`
	CategoryID uuid.UUID        `json:"category_id"`
	ConceptID  *uuid.UUID       `json:"concept_id"`
	Name       string           `json:"name"`
	Amount     *numeric.Decimal `json:"amount"`
}

func PlannedIn(ctx context.Context, workspace uuid.UUID, month date.Date) ([]Planned, error) {
	schedules, err := db.Select[Schedule](ctx, selectSchedules+` and debt_id is null order by lower(name), id`, workspace)
	list := []Planned{}
	for _, s := range schedules {
		days := s.rule().Between(month, month.AddMonths(1).AddDays(-1))
		if len(days) == 0 {
			continue
		}
		p := Planned{ID: s.ID, CategoryID: s.CategoryID, ConceptID: s.ConceptID, Name: s.Name}
		if s.Currency == "MXN" {
			total := numeric.MustParse("0.00")
			for range days {
				total = total.Add(s.Amount)
			}
			p.Amount = &total
		}
		list = append(list, p)
	}
	return list, err
}

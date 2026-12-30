// Package bills tracks payments that repeat. A due payment is only a reminder: money moves when someone pays it.
package bills

import (
	"context"
	"errors"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/internal/calendar"
	"app/internal/recurrence"
)

const horizonDays = 30

var (
	ErrDate     = errors.New("bills: invalid date")
	ErrCategory = errors.New("bills: invalid category")
	ErrConcept  = errors.New("bills: invalid detail")
	ErrAmount   = errors.New("bills: invalid amount")
	ErrApplied  = errors.New("bills: more than what is left")
	ErrSettled  = errors.New("bills: nothing left to pay")
	ErrPaid     = errors.New("bills: it already has payments")
	ErrMovement = errors.New("bills: that expense can't be linked")
	ErrConflict = errors.New("bills: request key already used")
	ErrDebt     = errors.New("bills: an installment is paid from its debt")
)

type Schedule struct {
	ID         uuid.UUID       `json:"id"`
	Name       string          `json:"name"`
	Amount     numeric.Decimal `json:"amount"`
	Currency   string          `json:"currency"`
	Frequency  string          `json:"frequency"`
	Interval   int64           `json:"interval" db:"interval_count"`
	AnchorOn   date.Date       `json:"-"`
	CategoryID uuid.UUID       `json:"category_id"`
	ConceptID  *uuid.UUID      `json:"concept_id"`
	DebtID     *uuid.UUID      `json:"debt_id"`
	NextOn     *date.Date      `json:"next_on" db:"-"`
}

type Terms struct {
	Name       string
	Amount     numeric.Decimal
	Currency   string
	Frequency  string
	Interval   int
	NextOn     date.Date
	CategoryID uuid.UUID
	ConceptID  *uuid.UUID
	DebtID     *uuid.UUID // set only by the debt it belongs to
}

const selectSchedules = `select id, name, amount, currency, frequency, interval_count, anchor_on, category_id, concept_id, debt_id
	from schedules s where workspace_id = ? and archived_at is null`

func Schedules(ctx context.Context, workspace uuid.UUID) ([]Schedule, error) {
	list, err := db.Select[Schedule](ctx, selectSchedules+stillOwed+` order by lower(name), id`, workspace)
	for i := range list {
		list[i].NextOn = list[i].next(calendar.Today(ctx))
	}
	return list, err
}

func FindSchedule(ctx context.Context, workspace, id uuid.UUID) (Schedule, error) {
	s, err := db.SelectOne[Schedule](ctx, selectSchedules+` and id = ?`, workspace, id)
	s.NextOn = s.next(calendar.Today(ctx))
	return s, err
}

func (s Schedule) rule() recurrence.Rule {
	return recurrence.Rule{Frequency: s.Frequency, Interval: int(s.Interval), Anchor: s.AnchorOn}
}

func (s Schedule) next(from date.Date) *date.Date {
	if s.Frequency == "" {
		return nil
	}
	to := from.AddMonths(12*max(int(s.Interval), 1) + 1)
	if s.AnchorOn.After(from) {
		to = s.AnchorOn
	}
	if days := s.rule().Between(from, to); len(days) > 0 {
		return &days[0]
	}
	return nil
}

// Create takes the ID from the form, so a retry can't create the schedule twice.
func Create(ctx context.Context, actor int64, workspace, id uuid.UUID, t Terms) error {
	if t.NextOn.Before(calendar.Today(ctx).AddDays(-62)) {
		return ErrDate
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := t.check(ctx, workspace); err != nil {
			return err
		}
		created, err := db.Select[uuid.UUID](ctx, `insert into schedules
			(id, workspace_id, name, amount, currency, frequency, interval_count, anchor_on, category_id, concept_id, debt_id, created_by)
			values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?) on conflict (id) do nothing returning id`,
			id, workspace, t.Name, t.Amount, t.Currency, t.Frequency, t.Interval, t.NextOn, t.CategoryID, t.ConceptID, t.DebtID, actor)
		if err != nil {
			return err
		}
		if len(created) == 0 {
			if _, err := FindSchedule(ctx, workspace, id); err != nil {
				return ErrConflict
			}
			return nil
		}
		return Refresh(ctx, workspace)
	})
}

// Update replaces what is due from today on. Past and partly paid ones keep the terms they had.
func Update(ctx context.Context, workspace, id uuid.UUID, t Terms) error {
	today := calendar.Today(ctx)
	return db.TransactionWithAttempts(ctx, 3, func(ctx context.Context) error {
		current, err := lockSchedule(ctx, workspace, id)
		if err != nil {
			return err
		}
		if err := t.check(ctx, workspace); err != nil {
			return err
		}
		anchor := t.NextOn
		next := current.next(today)
		if next != nil && *next == t.NextOn && current.Frequency == t.Frequency && int(current.Interval) == t.Interval {
			// Keeps "the 31st" when the next date happens to fall on February 28.
			anchor = current.AnchorOn
		} else if t.NextOn.Before(today) {
			return ErrDate
		}
		if err := dropFuture(ctx, workspace, id, today); err != nil {
			return err
		}
		if err := moveKept(ctx, id, today, current.rule(), recurrence.Rule{Frequency: t.Frequency, Interval: t.Interval, Anchor: anchor}); err != nil {
			return err
		}
		if _, err := db.Exec(ctx, `update scheduled_occurrences o set expected_amount = ?, currency = ?
			where schedule_id = ? and due_on >= ? and cancelled_at is null
			and not exists (select 1 from occurrence_payments p where p.occurrence_id = o.id and p.reversed_at is null)`,
			t.Amount, t.Currency, id, today); err != nil {
			return err
		}
		if _, err := db.Exec(ctx, `update schedules set name = ?, amount = ?, currency = ?, frequency = ?, interval_count = ?, anchor_on = ?, category_id = ?, concept_id = ?
			where id = ?`, t.Name, t.Amount, t.Currency, t.Frequency, t.Interval, anchor, t.CategoryID, t.ConceptID, id); err != nil {
			return err
		}
		return Refresh(ctx, workspace)
	})
}

// Archive stops new dates. What was already overdue stays until it is paid or skipped.
func Archive(ctx context.Context, workspace, id uuid.UUID) error {
	return db.TransactionWithAttempts(ctx, 3, func(ctx context.Context) error {
		if _, err := lockSchedule(ctx, workspace, id); err != nil {
			return err
		}
		if err := dropFuture(ctx, workspace, id, calendar.Today(ctx)); err != nil {
			return err
		}
		// Dates with a canceled payment keep their history, but nobody has to pay them anymore.
		if _, err := db.Exec(ctx, `update scheduled_occurrences o set cancelled_at = now() where schedule_id = ? and due_on >= ? and cancelled_at is null
			and not exists (select 1 from occurrence_payments p where p.occurrence_id = o.id and p.reversed_at is null)`, id, calendar.Today(ctx)); err != nil {
			return err
		}
		_, err := db.Exec(ctx, `update schedules set archived_at = now() where id = ?`, id)
		return err
	})
}

// Refresh writes down the dates up to the horizon. Repeating it changes nothing.
func Refresh(ctx context.Context, workspace uuid.UUID) error {
	until := calendar.Today(ctx).AddDays(horizonDays)
	return db.TransactionWithAttempts(ctx, 3, func(ctx context.Context) error {
		schedules, err := db.Select[Schedule](ctx, selectSchedules+` and anchor_on <= ? order by id for share`, workspace, until)
		if err != nil {
			return err
		}
		for _, s := range schedules {
			if err := s.materialize(ctx, workspace, until); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s Schedule) materialize(ctx context.Context, workspace uuid.UUID, until date.Date) error {
	last, err := db.SelectOne[*date.Date](ctx, `select max(due_on) from scheduled_occurrences where schedule_id = ? and due_on >= ?`, s.ID, s.AnchorOn)
	if err != nil {
		return err
	}
	from := s.AnchorOn
	if last != nil {
		from = last.AddDays(1)
		if today := calendar.Today(ctx); today.Before(from) {
			from = today
		}
	}
	for _, day := range s.rule().Between(from, until) {
		if _, err := db.Exec(ctx, `insert into scheduled_occurrences (workspace_id, schedule_id, due_on, expected_amount, currency)
			values (?, ?, ?, ?, ?) on conflict (schedule_id, due_on) do nothing`, workspace, s.ID, day, s.Amount, s.Currency); err != nil {
			return err
		}
	}
	return nil
}

// lockSchedule also writes the dates that passed under the current terms, before anything changes them.
func lockSchedule(ctx context.Context, workspace, id uuid.UUID) (Schedule, error) {
	s, err := db.SelectOne[Schedule](ctx, selectSchedules+` and id = ? for update`, workspace, id)
	if err != nil {
		return s, err
	}
	return s, s.materialize(ctx, workspace, calendar.Today(ctx).AddDays(-1))
}

func dropFuture(ctx context.Context, workspace, id uuid.UUID, from date.Date) error {
	_, err := db.Exec(ctx, `delete from scheduled_occurrences o where workspace_id = ? and schedule_id = ? and due_on >= ? and cancelled_at is null
		and not exists (select 1 from occurrence_payments p where p.occurrence_id = o.id)`, workspace, id, from)
	return err
}

// moveKept settles the dates that dropFuture keeps because they had a payment, now undone. The ones that left the schedule
// are no longer owed, and the ones that come back to it are owed again. A skipped date that didn't move stays skipped.
func moveKept(ctx context.Context, id uuid.UUID, today date.Date, before, after recurrence.Rule) error {
	const unpaid = ` and not exists (select 1 from occurrence_payments p where p.occurrence_id = o.id and p.reversed_at is null)`
	until := today.AddDays(horizonDays)
	was, is := texts(before.Between(today, until)), texts(after.Between(today, until))
	if _, err := db.Exec(ctx, `update scheduled_occurrences o set cancelled_at = null where schedule_id = ? and due_on >= ?
		and cancelled_at is not null and due_on = any(?::text[]::date[]) and due_on <> all(?::text[]::date[])`+unpaid, id, today, is, was); err != nil {
		return err
	}
	_, err := db.Exec(ctx, `update scheduled_occurrences o set cancelled_at = now() where schedule_id = ? and due_on >= ?
		and cancelled_at is null and due_on <> all(?::text[]::date[])`+unpaid, id, today, is)
	return err
}

func texts(dates []date.Date) []string {
	out := make([]string, len(dates))
	for i, d := range dates {
		out[i] = d.String()
	}
	return out
}

func (t Terms) check(ctx context.Context, workspace uuid.UUID) error {
	if t.Amount.Sign() <= 0 {
		return ErrAmount
	}
	valid, err := db.SelectOne[bool](ctx, `select exists (select 1 from accounts where id = ? and workspace_id = ?
		and kind = 'expense' and subtype = 'category' and archived_at is null)`, t.CategoryID, workspace)
	if err != nil {
		return err
	}
	if !valid {
		return ErrCategory
	}
	if t.ConceptID == nil {
		return nil
	}
	valid, err = db.SelectOne[bool](ctx, `select exists (select 1 from concepts where id = ? and workspace_id = ? and category_id = ?)`,
		*t.ConceptID, workspace, t.CategoryID)
	if err == nil && !valid {
		err = ErrConcept
	}
	return err
}

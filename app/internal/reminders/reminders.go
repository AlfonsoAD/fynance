// Package reminders decides what is worth a notification, and when.
package reminders

import (
	"context"
	"errors"
	"slices"
	"strings"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/lang"
	"go.laravel.com/rate"

	"app/internal/bills"
	"app/internal/calendar"
	"app/internal/cards"
	"app/internal/chores"
	"app/internal/push"
	"app/internal/workspaces"
	"app/services"
)

const (
	firstHour = 8
	// A server that was down in the morning still sends the summary, but never at night.
	lastHour = 20
	maxNames = 3
)

type Settings struct {
	Payments bool `json:"payments"`
	Chores   bool `json:"chores"`
	Swaps    bool `json:"swaps"`
}

func Find(ctx context.Context, user int64) (Settings, error) {
	found, err := db.Select[Settings](ctx, `select payments, chores, swaps from notification_settings where user_id = ?`, user)
	if err != nil || len(found) == 0 {
		return Settings{Payments: true, Chores: true, Swaps: true}, err
	}
	return found[0], nil
}

func Save(ctx context.Context, user int64, s Settings) error {
	_, err := db.Exec(ctx, `insert into notification_settings (user_id, payments, chores, swaps) values (?, ?, ?, ?)
		on conflict (user_id) do update set payments = excluded.payments, chores = excluded.chores, swaps = excluded.swaps`,
		user, s.Payments, s.Chores, s.Swaps)
	return err
}

// Start prepares someone who just turned notifications on. After the morning, the first summary waits until tomorrow.
func Start(ctx context.Context, user int64) error {
	var reminded *date.Date
	if calendar.Hour(ctx) >= firstHour {
		reminded = new(calendar.Today(ctx))
	}
	_, err := db.Exec(ctx, `insert into notification_settings (user_id, reminded_on) values (?, ?) on conflict (user_id) do nothing`, user, reminded)
	return err
}

// Daily sends one summary per person and day, only when something needs them.
func Daily(ctx context.Context) error {
	if hour := calendar.Hour(ctx); !services.From(ctx).Push.Enabled() || hour < firstHour || hour > lastHour {
		return nil
	}
	users, err := db.Select[int64](ctx, `select user_id from notification_settings s where (reminded_on is null or reminded_on < ?)
		and exists (select 1 from push_devices d where d.user_id = s.user_id) order by user_id`, calendar.Today(ctx))
	if err != nil {
		return err
	}
	var failures []error
	for _, user := range users {
		failures = append(failures, remind(ctx, user))
	}
	return errors.Join(failures...)
}

func remind(ctx context.Context, user int64) error {
	today := calendar.Today(ctx)
	claimed, err := db.Select[int64](ctx, `update notification_settings set reminded_on = ?
		where user_id = ? and (reminded_on is null or reminded_on < ?) returning user_id`, today, user, today)
	if err != nil || len(claimed) == 0 {
		return err
	}
	message, err := summary(ctx, user)
	if err == nil && message == nil {
		return nil
	}
	delivered := false
	if err == nil {
		delivered, err = services.From(ctx).Push.Send(ctx, user, *message)
	}
	if !delivered {
		_, undo := db.Exec(ctx, `update notification_settings set reminded_on = null where user_id = ? and reminded_on = ?`, user, today)
		return errors.Join(err, undo)
	}
	return err
}

func summary(ctx context.Context, user int64) (*push.Message, error) {
	settings, err := Find(ctx, user)
	if err != nil {
		return nil, err
	}
	spaces, err := workspaces.ForUser(ctx, user)
	if err != nil {
		return nil, err
	}
	var today, tomorrow, turns, links []string
	for _, w := range spaces {
		if settings.Payments {
			due, err := payments(ctx, w.ID)
			if err != nil {
				return nil, err
			}
			for _, p := range due {
				if p.on == calendar.Today(ctx) {
					today = append(today, p.name)
				} else {
					tomorrow = append(tomorrow, p.name)
				}
				links = append(links, "/w/"+w.ID.String()+p.page)
			}
		}
		if settings.Chores && w.IsFamily() {
			mine, err := ownTurns(ctx, w.ID, user)
			if err != nil {
				return nil, err
			}
			if len(mine) > 0 {
				turns = append(turns, mine...)
				links = append(links, "/w/"+w.ID.String()+"/chores")
			}
		}
	}
	var lines []string
	add := func(text string, names []string) {
		if len(names) > 0 {
			lines = append(lines, lang.Get(ctx, text, "names", join(names)))
		}
	}
	add("Due today: :names", today)
	add("Due tomorrow: :names", tomorrow)
	add("Your turn today: :names", turns)
	if len(lines) == 0 {
		return nil, nil
	}
	link := "/"
	if slices.Sort(links); len(slices.Compact(links)) == 1 {
		link = links[0]
	}
	return &push.Message{Title: lines[0], Body: strings.Join(lines[1:], "\n"), URL: link, Tag: "daily"}, nil
}

type payment struct {
	name string
	on   date.Date
	page string
}

func payments(ctx context.Context, workspace uuid.UUID) ([]payment, error) {
	if err := bills.Refresh(ctx, workspace); err != nil {
		return nil, err
	}
	open, err := bills.Open(ctx, workspace)
	if err != nil {
		return nil, err
	}
	list, err := cards.List(ctx, workspace)
	if err != nil {
		return nil, err
	}
	var out []payment
	soon := func(p payment) {
		if today := calendar.Today(ctx); p.on == today || p.on == today.AddDays(1) {
			out = append(out, p)
		}
	}
	for _, o := range open {
		soon(payment{o.Name, o.DueOn, "/bills"})
	}
	for _, c := range list {
		if c.Cycle != nil && (c.Cycle.Remaining == nil || c.Cycle.Remaining.Sign() > 0) {
			soon(payment{c.Name, c.Cycle.DueOn, "/cards/" + c.ID.String()})
		}
	}
	return out, nil
}

func ownTurns(ctx context.Context, workspace uuid.UUID, user int64) ([]string, error) {
	me, err := workspaces.MemberOf(ctx, workspace, user)
	if err != nil {
		return nil, err
	}
	if err := chores.Refresh(ctx, workspace); err != nil {
		return nil, err
	}
	day, err := chores.Today(ctx, workspace, me.ID)
	var names []string
	for _, t := range day.Mine {
		names = append(names, t.Name)
	}
	return names, err
}

func join(names []string) string {
	if extra := len(names) - maxNames; extra > 0 {
		return strings.Join(names[:maxNames], ", ") + "…"
	}
	return strings.Join(names, ", ")
}

// Asked tells someone that another member wants them to take a turn. Asking again within the hour stays silent.
func Asked(ctx context.Context, workspace, turn, member uuid.UUID) error {
	t, err := chores.FindTurn(ctx, workspace, turn)
	if err != nil || t.AskedID == nil || *t.AskedID != member {
		return err
	}
	user, err := db.SelectOne[int64](ctx, `select user_id from workspace_members where id = ? and workspace_id = ?`, member, workspace)
	if err != nil {
		return err
	}
	settings, err := Find(ctx, user)
	if err != nil || !settings.Swaps {
		return err
	}
	if _, err := rate.Attempt(ctx, "asked:"+turn.String()+member.String(), rate.PerHour(1)); err != nil {
		if _, repeated := errors.AsType[*rate.TooManyAttemptsError](err); repeated {
			return nil
		}
		return err
	}
	_, err = services.From(ctx).Push.Send(ctx, user, push.Message{
		Title: lang.Get(ctx, ":name asks you to take a turn", "name", t.Member), Body: t.Name,
		URL: "/w/" + workspace.String() + "/turns/" + turn.String(), Tag: "turn-" + turn.String(),
	})
	return err
}

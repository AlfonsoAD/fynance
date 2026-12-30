package feature_test

import (
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/internal/chores"
	"app/internal/workspaces"
	"app/models"
)

func (h household) chore(name, assignment string, members ...uuid.UUID) url.Values {
	v := url.Values{"id": {uuid.New().String()}, "name": {name}, "effort": {"2"}, "frequency": {"daily"},
		"starts_on": {h.home.today().String()}, "assignment": {assignment}}
	for _, m := range members {
		v.Add("members[]", m.String())
	}
	return v
}

func (h household) addChore(form url.Values) string {
	h.t.Helper()
	h.client.ActingAs(&h.alice).Post(h.home.path+"/chores", form).AssertValid()
	h.client.ActingAs(&h.alice).Post(h.home.path+"/chores", form).AssertValid()
	return h.home.path + "/chores/" + form.Get("id")
}

func (h household) pending() []chores.Turn {
	h.t.Helper()
	if err := chores.Refresh(h.client.Context(), h.home.id); err != nil {
		h.t.Fatal(err)
	}
	list, err := chores.Pending(h.client.Context(), h.home.id)
	if err != nil {
		h.t.Fatal(err)
	}
	return list
}

// expectTurns reads like "Alice Bob -", where "-" is a turn for whoever can.
func (h household) expectTurns(want string) []chores.Turn {
	h.t.Helper()
	list := h.pending()
	got := []string{}
	for _, t := range list {
		name := t.Member
		if name == "" {
			name = "-"
		}
		got = append(got, name)
	}
	if strings.Join(got, " ") != want {
		h.t.Fatalf("turns %v, want %s", got, want)
	}
	return list
}

func (h household) turn(t chores.Turn) string { return h.home.path + "/turns/" + t.ID.String() }

func (h household) points(user models.User) int64 {
	h.t.Helper()
	list, err := chores.Balance(h.client.Context(), h.home.id)
	if err != nil {
		h.t.Fatal(err)
	}
	for _, l := range list {
		if l.Name == user.Name {
			return l.Points
		}
	}
	h.t.Fatalf("%s is not in the balance", user.Name)
	return 0
}

func status(s string) url.Values { return url.Values{"status": {s}} }

func TestChoreRotatesAndCreditsWhoDidIt(t *testing.T) {
	h := newHousehold(t)
	alice, bob := h.client.ActingAs(&h.alice), h.client.ActingAs(&h.bob)
	h.addChore(h.chore("Trastes", "rotation", h.aliceID, h.bobID))
	turns := h.expectTurns("Alice Bob Alice Bob Alice Bob Alice Bob")
	bob.Get(h.home.path+"/chores").AssertOK().AssertProp("canManage", false)
	bob.Get(h.home.path).AssertOK()

	bob.Put(h.turn(turns[0]), status("done")).AssertValid()
	bob.Put(h.turn(turns[0]), status("done")).AssertValid()
	alice.Put(h.turn(turns[0]), status("done")).AssertInvalid("turn")
	if a, b := h.points(h.alice), h.points(h.bob); a != 0 || b != 2 {
		t.Errorf("points: Alice %d, Bob %d", a, b)
	}
	alice.Put(h.turn(turns[0]), status("open")).AssertValid()
	alice.Put(h.turn(turns[0]), status("done")).AssertValid()
	bob.Put(h.turn(turns[0]), status("open")).AssertForbidden()
	if a, b := h.points(h.alice), h.points(h.bob); a != 2 || b != 0 {
		t.Errorf("points: Alice %d, Bob %d", a, b)
	}
}

func TestMissedTurnsGiveWayToTheNextOne(t *testing.T) {
	h := newHousehold(t)
	start := time.Date(2027, 3, 1, 18, 0, 0, 0, time.UTC)
	h.client.TravelTo(start)
	h.addChore(h.chore("Trastes", "rotation", h.aliceID, h.bobID))
	weekly := h.chore("Baño", "fixed", h.bobID)
	weekly.Set("frequency", "weekly")
	h.addChore(weekly)

	h.client.TravelTo(start.AddDate(0, 0, 3))
	overdue := 0
	for _, turn := range h.pending() {
		if turn.DueOn.Before(h.home.today()) {
			overdue++
			if turn.Name != "Baño" {
				t.Errorf("%s from %s is still pending", turn.Name, turn.DueOn)
			}
		}
	}
	if overdue != 1 {
		t.Errorf("%d overdue turns, want 1", overdue)
	}
	h.client.TravelTo(start.AddDate(0, 0, 20))
	previous := ""
	for _, turn := range h.pending() {
		if turn.Name == "Trastes" {
			if turn.Member == previous {
				t.Errorf("%s has two turns in a row", turn.Member)
			}
			previous = turn.Member
		}
	}
}

func TestAskingSomeoneToTakeATurn(t *testing.T) {
	h := newHousehold(t)
	alice, bob := h.client.ActingAs(&h.alice), h.client.ActingAs(&h.bob)
	form := h.chore("Basura", "fixed", h.bobID)
	form.Set("frequency", "monthly")
	h.addChore(form)
	turn := h.turn(h.expectTurns("Bob")[0])
	to := func(id uuid.UUID) url.Values { return url.Values{"member": {id.String()}} }

	bob.Post(turn+"/assignment", to(h.bobID)).AssertInvalid("member")
	bob.Post(turn+"/assignment", to(uuid.New())).AssertInvalid("member")
	bob.Post(turn+"/assignment", to(h.aliceID)).AssertValid()
	h.expectTurns("Bob")
	alice.Delete(turn + "/assignment").AssertValid()
	if got := h.pending()[0]; got.Declined != "Alice" || got.AskedID != nil {
		t.Errorf("after declining: %+v", got)
	}
	alice.Put(turn+"/assignment", url.Values{}).AssertInvalid("turn")
	bob.Post(turn+"/assignment", to(h.aliceID)).AssertValid()
	alice.Put(turn+"/assignment", url.Values{}).AssertValid()
	h.expectTurns("Alice")

	bob.Post(turn+"/assignment", to(h.bobID)).AssertForbidden()
	bob.Put(turn, status("skipped")).AssertForbidden()
	alice.Put(turn, status("skipped")).AssertValid()
	h.expectTurns("")
	bob.Put(turn, status("done")).AssertInvalid("turn")
}

func TestFreeTurnsCanBeClaimed(t *testing.T) {
	h := newHousehold(t)
	form := h.chore("Regar", "anyone")
	form.Set("frequency", "monthly")
	h.addChore(form)
	turn := h.turn(h.expectTurns("-")[0])
	bob := h.client.ActingAs(&h.bob)
	bob.Post(turn+"/assignment", url.Values{"member": {h.aliceID.String()}}).AssertForbidden()
	bob.Post(turn+"/assignment", url.Values{"member": {h.bobID.String()}}).AssertValid()
	h.expectTurns("Bob")
	h.client.ActingAs(&h.alice).Delete(h.home.path + "/members/" + h.bobID.String()).AssertValid()
	h.expectTurns("-")
	bob.Put(turn, status("done")).AssertNotFound()
}

func TestEditingAChoreKeepsWhatWasDone(t *testing.T) {
	h := newHousehold(t)
	alice := h.client.ActingAs(&h.alice)
	form := h.chore("Trastes", "rotation", h.aliceID, h.bobID)
	path := h.addChore(form)
	turns := h.expectTurns("Alice Bob Alice Bob Alice Bob Alice Bob")
	alice.Put(h.turn(turns[0]), status("done")).AssertValid()
	alice.Post(h.turn(turns[1])+"/assignment", url.Values{"member": {h.aliceID.String()}}).AssertValid()

	form.Set("effort", "3")
	alice.Put(path, form).AssertValid()
	if got := h.expectTurns("Alice Alice Bob Alice Bob Alice Bob"); got[0].Effort != 3 {
		t.Errorf("effort %d, want 3", got[0].Effort)
	}
	if got := h.points(h.alice); got != 2 {
		t.Errorf("past work changed to %d points", got)
	}

	tomorrow := h.home.today().AddDays(1)
	form.Set("frequency", "weekdays")
	form["days[]"] = []string{string(rune('0' + int(tomorrow.Weekday())))}
	alice.Put(path, form).AssertValid()
	if got := h.expectTurns("Bob"); got[0].DueOn != tomorrow {
		t.Errorf("due on %s, want %s", got[0].DueOn, tomorrow)
	}
	alice.Delete(path).AssertValid()
	h.expectTurns("")
	if got := h.points(h.alice); got != 2 {
		t.Errorf("removing the chore left %d points", got)
	}
	actions, err := db.Select[string](h.client.Context(), `select action from audit_events where action like 'chore.%' order by id`)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(actions, []string{"chore.update", "chore.update", "chore.archive"}) {
		t.Errorf("audited %v", actions)
	}
}

func TestChoreRules(t *testing.T) {
	h := newHousehold(t)
	alice, bob := h.client.ActingAs(&h.alice), h.client.ActingAs(&h.bob)
	personal, err := workspaces.Personal(h.client.Context(), h.alice.ID)
	if err != nil {
		t.Fatal(err)
	}
	try := func(field string, form url.Values) {
		t.Helper()
		alice.Post(h.home.path+"/chores", form).AssertInvalid(field)
	}
	try("members", h.chore("X", "rotation", h.aliceID))
	try("members", h.chore("X", "rotation", h.aliceID, h.aliceID))
	try("members", h.chore("X", "fixed"))
	try("members", h.chore("X", "fixed", uuid.New()))
	noDays := h.chore("X", "anyone")
	noDays.Set("frequency", "weekdays")
	try("days", noDays)
	past := h.chore("X", "anyone")
	past.Set("starts_on", h.home.today().AddDays(-1).String())
	try("starts_on", past)
	try("name", h.chore("", "anyone"))

	bob.Post(h.home.path+"/chores", h.chore("X", "anyone")).AssertForbidden()
	bob.Get(h.home.path + "/chores/create").AssertForbidden()
	alice.Get("/w/" + personal.ID.String() + "/chores").AssertNotFound()
	alice.Get(h.home.path + "/turns/" + uuid.New().String()).AssertNotFound()
	h.client.ActingAs(&h.alice).Get(h.purse.path + "/chores").AssertNotFound()
}

func TestWeekShowsEveryTurnAndStaysInRange(t *testing.T) {
	h := newHousehold(t)
	h.client.TravelTo(time.Date(2027, 3, 7, 18, 0, 0, 0, time.UTC)) // a Sunday
	path := h.addChore(h.chore("Trastes", "rotation", h.aliceID, h.bobID))
	alice := h.client.ActingAs(&h.alice)
	for query, want := range map[string]string{"": "2027-03-01", "?week=no": "2027-03-01", "?week=2027-03-10": "2027-03-08",
		"?week=2031-01-01": "2027-03-08", "?week=2020-01-01": "2027-02-01"} {
		alice.Get(h.home.path+"/chores"+query).AssertOK().AssertProp("week.from", want)
	}
	week := func(from string, want int) []chores.Turn {
		t.Helper()
		day, err := date.Parse(from)
		if err != nil {
			t.Fatal(err)
		}
		list, err := chores.Week(h.client.Context(), h.home.id, day)
		if err != nil {
			t.Fatal(err)
		}
		if len(list) != want {
			t.Fatalf("week from %s has %d turns, want %d", from, len(list), want)
		}
		return list
	}
	week("2027-03-08", 7)
	today := week("2027-03-01", 1)[0]
	alice.Put(h.turn(today), status("done")).AssertValid()
	week("2027-03-01", 1)
	alice.Delete(path).AssertValid()
	week("2027-03-01", 1)
	week("2027-03-08", 0)
}

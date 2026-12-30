package feature_test

import (
	"net/url"
	"strings"
	"testing"
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/laraveltest"
	"go.laravel.com/numeric"

	"app/internal/calendar"
	"app/internal/contributions"
	"app/internal/workspaces"
	"app/models"
	"app/tests"
)

type household struct {
	t              *testing.T
	client         *laraveltest.Client
	alice, bob     models.User
	home, purse    ledgerSpace
	aliceID, bobID uuid.UUID
	today          date.Date
}

// newHousehold gives Bob 1000 in his personal bank and an empty family fund managed by Alice.
func newHousehold(t *testing.T) household {
	client := tests.New(t)
	alice, bob := register(t, client, "Alice"), register(t, client, "Bob")
	home := family(t, client, alice)
	join(t, client, home, alice, bob, "member")
	private := space(t, client, bob, "personal")
	client.ActingAs(&alice).Post(home+"/accounts", account("Fondo", "cash", "0")).AssertValid()
	client.ActingAs(&bob).Post(private+"/accounts", account("Nómina secreta", "bank", "1000")).AssertValid()
	open := func(user models.User, path string) ledgerSpace {
		return ledgerSpace{t: t, client: client, user: user, path: path, id: uuid.MustParse(strings.TrimPrefix(path, "/w/"))}
	}
	h := household{t: t, client: client, alice: alice, bob: bob, home: open(alice, home), purse: open(bob, private),
		today: calendar.Today(client.Context())}
	for user, id := range map[int64]*uuid.UUID{alice.ID: &h.aliceID, bob.ID: &h.bobID} {
		m, err := workspaces.MemberOf(client.Context(), h.home.id, user)
		if err != nil {
			t.Fatal(err)
		}
		*id = m.ID
	}
	return h
}

func (h household) agree(start date.Date, amount string) {
	h.t.Helper()
	n := numeric.MustParse(amount)
	err := contributions.Agree(h.client.Context(), h.alice.ID, h.home.id, contributions.Agreement{
		Method: "equal", Frequency: "weekly", StartsOn: start,
		Shares: []contributions.Share{{MemberID: h.aliceID, Amount: n}, {MemberID: h.bobID, Amount: n}},
	})
	if err != nil {
		h.t.Fatal(err)
	}
}

func (h household) gift(amount string) url.Values {
	return url.Values{"key": {uuid.New().String()}, "amount": {amount}, "account": {h.purse.idOf("Nómina secreta")},
		"fund": {h.home.idOf("Fondo")}, "date": {h.today.String()}}
}

func (h household) expect(member uuid.UUID, owed, next, credit string) {
	h.t.Helper()
	list, err := contributions.Statuses(h.client.Context(), h.home.id)
	if err != nil {
		h.t.Fatal(err)
	}
	for _, s := range list {
		if s.MemberID != member {
			continue
		}
		upcoming := "none"
		if s.NextAmount != nil {
			upcoming = s.NextAmount.String()
		}
		if s.Owed.String() != owed || upcoming != next || s.Credit.String() != credit {
			h.t.Errorf("%s: owed %s next %s credit %s, want %s %s %s", s.Name, s.Owed, upcoming, s.Credit, owed, next, credit)
		}
	}
}

func (h household) lastContribution() string {
	h.t.Helper()
	list, err := contributions.Recent(h.client.Context(), h.bob.ID, false, h.home.id, 1)
	if err != nil || len(list) == 0 {
		h.t.Fatal("no contributions", err)
	}
	return list[0].ID.String()
}

func TestContributionMovesMoneyBetweenSpacesOnce(t *testing.T) {
	h := newHousehold(t)
	h.agree(h.today, "800")
	h.expect(h.bobID, "800.00", "800.00", "0.00")
	h.purse.balances(map[string]string{"Nómina secreta": "1000.00"})
	h.home.balances(map[string]string{"Fondo": "0.00"})

	as := h.client.ActingAs(&h.bob)
	partial := h.gift("300")
	as.Post(h.home.path+"/contributions", partial).AssertValid()
	as.Post(h.home.path+"/contributions", partial).AssertValid()
	h.purse.balances(map[string]string{"Nómina secreta": "700.00"})
	h.home.balances(map[string]string{"Fondo": "300.00"})
	h.expect(h.bobID, "500.00", "800.00", "0.00")
	h.expect(h.aliceID, "800.00", "800.00", "0.00")
	h.client.AssertDatabaseCount("contributions", 1)

	as.Post(h.home.path+"/contributions", h.gift("600")).AssertValid()
	h.expect(h.bobID, "0.00", "700.00", "0.00")

	id := h.lastContribution()
	h.client.ActingAs(&h.alice).Post(h.home.path+"/contributions/"+id+"/cancel", url.Values{"key": {uuid.New().String()}}).AssertInvalid("contribution")
	as.Post(h.home.path+"/contributions/"+id+"/cancel", url.Values{"key": {uuid.New().String()}}).AssertValid()
	as.Post(h.home.path+"/contributions/"+id+"/cancel", url.Values{"key": {uuid.New().String()}}).AssertInvalid("contribution")
	h.expect(h.bobID, "500.00", "800.00", "0.00")
	h.purse.balances(map[string]string{"Nómina secreta": "700.00"})
	h.home.balances(map[string]string{"Fondo": "300.00"})
}

func TestReceivedContributionLeavesThePersonalSpaceAlone(t *testing.T) {
	h := newHousehold(t)
	h.agree(h.today, "800")
	form := url.Values{"key": {uuid.New().String()}, "received": {"1"}, "member": {h.bobID.String()}, "amount": {"800"},
		"fund": {h.home.idOf("Fondo")}, "date": {h.today.String()}}
	h.client.ActingAs(&h.bob).Post(h.home.path+"/contributions", form).AssertForbidden()
	h.client.ActingAs(&h.bob).Get(h.home.path + "/contributions/create?received=1").AssertForbidden()
	h.client.ActingAs(&h.alice).Post(h.home.path+"/contributions", form).AssertValid()
	h.expect(h.bobID, "0.00", "800.00", "0.00")
	h.home.balances(map[string]string{"Fondo": "800.00"})
	h.purse.balances(map[string]string{"Nómina secreta": "1000.00"})

	id := h.lastContribution()
	cancel := url.Values{"key": {uuid.New().String()}}
	h.client.ActingAs(&h.bob).Post(h.home.path+"/contributions/"+id+"/cancel", cancel).AssertInvalid("contribution")
	h.client.ActingAs(&h.alice).Post(h.home.path+"/contributions/"+id+"/cancel", cancel).AssertValid()
	h.expect(h.bobID, "800.00", "800.00", "0.00")
}

func TestContributionKeepsTheOriginPrivate(t *testing.T) {
	h := newHousehold(t)
	h.client.ActingAs(&h.bob).Post(h.home.path+"/contributions", h.gift("100")).AssertValid()
	h.expect(h.bobID, "0.00", "none", "100.00")
	as := h.client.ActingAs(&h.alice)
	for _, page := range []string{"", "/contributions", "/history", "/contributions/create"} {
		as.Get(h.home.path + page).AssertOK().AssertDontSee("secreta").AssertDontSee(h.purse.id.String())
	}
	as.Get(h.purse.path + "/contributions").AssertNotFound()
	h.client.ActingAs(&h.bob).Get(h.purse.path + "/contributions").AssertNotFound()

	stolen := h.gift("50")
	as.Post(h.home.path+"/contributions", stolen).AssertInvalid("account")
	h.purse.balances(map[string]string{"Nómina secreta": "900.00"})
}

func TestNewAgreementKeepsPastDuesAndCredit(t *testing.T) {
	h := newHousehold(t)
	h.agree(h.today, "800")
	h.client.ActingAs(&h.bob).Post(h.home.path+"/contributions", h.gift("1000")).AssertValid()
	h.expect(h.bobID, "0.00", "600.00", "0.00")

	h.agree(h.today.AddDays(1), "100")
	h.expect(h.aliceID, "800.00", "100.00", "0.00")
	h.expect(h.bobID, "0.00", "100.00", "0.00")

	as := h.client.ActingAs(&h.alice)
	as.Delete(h.home.path + "/agreement").AssertValid()
	h.expect(h.bobID, "0.00", "none", "1000.00")
	h.client.ActingAs(&h.bob).Delete(h.home.path + "/agreement").AssertForbidden()
	h.client.ActingAs(&h.bob).Get(h.home.path + "/agreement").AssertForbidden()
}

func TestWeightedAgreementAndTime(t *testing.T) {
	h := newHousehold(t)
	three, one := int64(3), int64(1)
	a := contributions.Agreement{Method: "weighted", Frequency: "monthly", StartsOn: h.today, Total: numeric.MustParse("100.01"),
		Shares: []contributions.Share{{MemberID: h.aliceID, Weight: &three}, {MemberID: h.bobID, Weight: &one}}}
	if err := contributions.Agree(h.client.Context(), h.alice.ID, h.home.id, a); err != nil {
		t.Fatal(err)
	}
	h.expect(h.aliceID, "75.01", "75.01", "0.00")
	h.expect(h.bobID, "25.00", "25.00", "0.00")

	a.StartsOn = h.today.AddDays(-1)
	if err := contributions.Agree(h.client.Context(), h.alice.ID, h.home.id, a); err != contributions.ErrDate {
		t.Errorf("past start: %v", err)
	}
	a.StartsOn, a.Shares = h.today, []contributions.Share{{MemberID: uuid.New(), Weight: &one}}
	if err := contributions.Agree(h.client.Context(), h.alice.ID, h.home.id, a); err != contributions.ErrMember {
		t.Errorf("stranger: %v", err)
	}
}

func TestLeavingStopsDuesUntilTheReturn(t *testing.T) {
	h := newHousehold(t)
	start := time.Date(2027, 1, 5, 18, 0, 0, 0, time.UTC)
	h.client.TravelTo(start)
	h.today = calendar.Today(h.client.Context())
	h.agree(h.today, "100")
	h.client.ActingAs(&h.bob).Post(h.home.path+"/contributions", h.gift("150")).AssertValid()
	h.expect(h.bobID, "0.00", "50.00", "0.00")

	leave := func() {
		h.client.ActingAs(&h.alice).Delete(h.home.path + "/members/" + h.bobID.String()).AssertValid()
	}
	h.client.TravelTo(start.AddDate(0, 0, 1))
	leave()
	join(t, h.client, h.home.path, h.alice, h.bob, "member")
	h.expect(h.bobID, "0.00", "50.00", "0.00")

	leave()
	h.client.TravelTo(start.AddDate(0, 6, 2))
	if err := contributions.Refresh(h.client.Context(), h.home.id); err != nil {
		t.Fatal(err)
	}
	join(t, h.client, h.home.path, h.alice, h.bob, "member")
	h.expect(h.bobID, "0.00", "50.00", "0.00")
}

func TestContributionsOnlyGoToCashAccounts(t *testing.T) {
	h := newHousehold(t)
	h.home.t = t
	loan := h.home.debt("Préstamo", "lent", "MXN", "500", nil)
	gift := h.gift("100")
	gift.Set("fund", loan.ID.String())
	h.client.ActingAs(&h.bob).Post(h.home.path+"/contributions", gift).AssertInvalid("account")
	h.client.AssertDatabaseCount("contributions", 0)
}

package feature_test

import (
	"net/url"
	"regexp"
	"strings"
	"testing"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/internal/accounts"
	"app/internal/workspaces"
	"app/models"
	"app/tests"
)

const password = "synthetic-pass-1"

func register(t *testing.T, client *laraveltest.Client, name string) models.User {
	t.Helper()
	user, err := workspaces.Register(client.Context(), name, strings.ToLower(name)+"@example.test", password)
	if err != nil {
		t.Fatal(err)
	}
	return user
}

func space(t *testing.T, client *laraveltest.Client, user models.User, kind string) string {
	t.Helper()
	list, err := workspaces.ForUser(client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range list {
		if w.Kind == kind {
			return "/w/" + w.ID.String()
		}
	}
	t.Fatalf("%s has no %s workspace", user.Name, kind)
	return ""
}

func family(t *testing.T, client *laraveltest.Client, owner models.User) string {
	t.Helper()
	id, err := workspaces.CreateFamily(client.Context(), owner.ID, "Casa")
	if err != nil {
		t.Fatal(err)
	}
	return "/w/" + id.String()
}

func join(t *testing.T, client *laraveltest.Client, path string, owner, user models.User, role string) {
	t.Helper()
	token, err := workspaces.Invite(client.Context(), uuid.MustParse(strings.TrimPrefix(path, "/w/")), owner.ID, user.Email, role)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := workspaces.AcceptInvitation(client.Context(), token, user); err != nil {
		t.Fatal(err)
	}
}

func account(name, subtype, balance string) url.Values {
	return url.Values{"id": {uuid.New().String()}, "name": {name}, "subtype": {subtype}, "balance": {balance}}
}

func TestOpeningBalances(t *testing.T) {
	client := tests.New(t)
	alice := register(t, client, "Alice")
	home := space(t, client, alice, "personal")
	as := client.ActingAs(&alice)

	bank := account("Banco", "bank", "1250.50")
	as.Post(home+"/accounts", bank).AssertValid()
	as.Post(home+"/accounts", bank).AssertValid()
	as.Post(home+"/accounts", account("Tarjeta", "credit", "400")).AssertValid()
	as.Post(home+"/accounts", account("Ahorro", "savings", "300")).AssertValid()
	as.Post(home+"/accounts", account("Cartera", "cash", "-20.25")).AssertValid()

	as.Get(home).AssertOK().AssertInertia("Home").AssertProp("available", "1230.25")
	list, err := accounts.List(client.Context(), uuid.MustParse(strings.TrimPrefix(home, "/w/")))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"Banco": "1250.50", "Tarjeta": "400.00", "Ahorro": "300.00", "Cartera": "-20.25"}
	for _, a := range list {
		if a.Balance.String() != want[a.Name] {
			t.Errorf("%s: balance %s, want %s", a.Name, a.Balance, want[a.Name])
		}
	}
	client.AssertDatabaseCount("transactions", 4)

	as.Post(home+"/accounts", account(" banco ", "cash", "0")).AssertInvalid("name")
	as.Post(home+"/accounts", account("Otra", "bank", "1.005")).AssertInvalid("balance")
	as.Post(home+"/accounts", account("Otra", "opening", "1")).AssertInvalid("subtype")
	as.Delete(home + "/accounts/" + bank.Get("id")).AssertInvalid("account")

	empty := account("Vacía", "bank", "0")
	as.Post(home+"/accounts", empty).AssertValid()
	as.Delete(home + "/accounts/" + empty.Get("id")).AssertValid()
	client.AssertDatabaseMissing("accounts", db.Values{"id": empty.Get("id"), "archived_at": nil})
}

func TestPersonalWorkspaceIsPrivateFromTheFamily(t *testing.T) {
	client := tests.New(t)
	alice, bob := register(t, client, "Alice"), register(t, client, "Bob")
	home := family(t, client, alice)
	join(t, client, home, alice, bob, "admin")
	private := space(t, client, bob, "personal")

	as := client.ActingAs(&alice)
	for _, page := range []string{"", "/plan", "/more", "/accounts", "/categories", "/members"} {
		as.Get(private + page).AssertNotFound()
	}
	as.Post(private+"/accounts", account("X", "bank", "1")).AssertNotFound()
	as.Post(private+"/categories", url.Values{"name": {"X"}, "direction": {"expense"}}).AssertNotFound()
	as.Get(home).AssertOK().AssertDontSee("bob@example.test")
}

func TestMembersCannotManage(t *testing.T) {
	client := tests.New(t)
	alice, bob := register(t, client, "Alice"), register(t, client, "Bob")
	home := family(t, client, alice)
	join(t, client, home, alice, bob, "member")

	as := client.ActingAs(&bob)
	as.Get(home).AssertOK()
	as.Post(home+"/accounts", account("Fondo", "cash", "1")).AssertForbidden()
	as.Post(home+"/categories", url.Values{"name": {"X"}, "direction": {"expense"}}).AssertForbidden()
	as.Post(home+"/invitations", url.Values{"email": {"x@example.test"}, "role": {"member"}}).AssertForbidden()
	as.Delete(home + "/members/" + uuid.New().String()).AssertForbidden()
}

func TestAccountsStayInTheirWorkspace(t *testing.T) {
	client := tests.New(t)
	alice := register(t, client, "Alice")
	personal, home := space(t, client, alice, "personal"), family(t, client, alice)
	as := client.ActingAs(&alice)

	fund := account("Fondo", "cash", "10")
	as.Post(home+"/accounts", fund).AssertValid()
	path := personal + "/accounts/" + fund.Get("id")
	as.Put(path, url.Values{"name": {"Mío"}}).AssertNotFound()
	as.Delete(path).AssertNotFound()
	fund.Set("name", "Copia")
	as.Post(personal+"/accounts", fund).AssertInvalid("name")
}

func TestInvitationRegistersAndIsSingleUse(t *testing.T) {
	client := tests.New(t)
	alice := register(t, client, "Alice")
	home := family(t, client, alice)
	token := invite(t, client, alice, home, "carol@example.test")
	client.AssertDatabaseMissing("invitations", db.Values{"token_hash": token})

	guest := client.NewBrowser()
	guest.Get("/invitations/"+token).AssertOK().AssertProp("invitation.workspace_name", "Casa")
	form := url.Values{"name": {"Carol"}, "password": {password}}
	guest.Post("/invitations/"+token, url.Values{"name": {"Carol"}, "password": {"short"}}).AssertInvalid("password")
	guest.Post("/invitations/"+token, form).AssertRedirect(home)
	guest.Get(home).AssertOK().AssertProp("workspace.role", "member")

	client.NewBrowser().Get("/invitations/"+token).AssertOK().AssertProp("invitation", nil)
	client.NewBrowser().Post("/invitations/"+token, form).AssertInvalid("invitation")
}

func TestInvitationRules(t *testing.T) {
	client := tests.New(t)
	alice, bob, dave := register(t, client, "Alice"), register(t, client, "Bob"), register(t, client, "Dave")
	home := family(t, client, alice)
	family(t, client, dave)

	replaced := invite(t, client, alice, home, bob.Email)
	token := invite(t, client, alice, home, bob.Email)
	client.ActingAs(&bob).Post("/invitations/"+replaced, nil).AssertInvalid("invitation")
	client.ActingAs(&dave).Post("/invitations/"+token, nil).AssertInvalid("invitation")
	client.ActingAs(&dave).Post("/invitations/"+invite(t, client, alice, home, dave.Email), nil).AssertInvalid("invitation")

	expired := invite(t, client, alice, home, "late@example.test")
	if _, err := db.Exec(client.Context(), `update invitations set expires_at = now() - interval '1 second' where email = 'late@example.test'`); err != nil {
		t.Fatal(err)
	}
	client.NewBrowser().Post("/invitations/"+expired, url.Values{"name": {"Late"}, "password": {password}}).AssertInvalid("invitation")

	guest := client.NewBrowser()
	guest.Get("/invitations/" + token).AssertRedirect("/login")
	guest.Post("/login", url.Values{"email": {bob.Email}, "password": {password}}).AssertRedirect("/invitations/" + token)
	guest.Post("/invitations/"+token, nil).AssertRedirect(home)
}

func TestRemovedMemberLosesAccess(t *testing.T) {
	client := tests.New(t)
	alice, bob := register(t, client, "Alice"), register(t, client, "Bob")
	home := family(t, client, alice)
	join(t, client, home, alice, bob, "admin")
	client.ActingAs(&bob).Get(home).AssertOK()

	members, err := workspaces.Members(client.Context(), uuid.MustParse(strings.TrimPrefix(home, "/w/")))
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&bob).Delete(home + "/members/" + members[0].ID.String()).AssertNotFound()
	client.ActingAs(&alice).Delete(home + "/members/" + members[1].ID.String()).AssertRedirect(home + "/members")
	client.ActingAs(&bob).Get(home).AssertNotFound()
	client.ActingAs(&bob).Get("/").AssertRedirect(space(t, client, bob, "personal"))
}

func TestCategories(t *testing.T) {
	client := tests.New(t)
	alice := register(t, client, "Alice")
	home := space(t, client, alice, "personal")
	as := client.ActingAs(&alice)
	id := uuid.MustParse(strings.TrimPrefix(home, "/w/"))

	as.Post(home+"/categories", url.Values{"name": {"Mascotas"}, "direction": {"expense"}}).AssertValid()
	as.Post(home+"/categories", url.Values{"name": {"mascotas"}, "direction": {"expense"}}).AssertInvalid("name")
	as.Post(home+"/categories", url.Values{"name": {"Mascotas"}, "direction": {"asset"}}).AssertInvalid("direction")

	list, err := accounts.Categories(client.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range list {
		if c.Name == "Mascotas" {
			as.Put(home+"/categories/"+c.ID.String(), url.Values{"name": {"Perro"}}).AssertValid()
			as.Delete(home + "/categories/" + c.ID.String()).AssertValid()
		}
	}
	system, err := db.SelectOne[uuid.UUID](client.Context(), `select id from accounts where workspace_id = ? and subtype = 'contribution'`, id)
	if err != nil {
		t.Fatal(err)
	}
	as.Delete(home + "/categories/" + system.String()).AssertNotFound()
}

func TestColorsMustDiffer(t *testing.T) {
	client := tests.New(t)
	alice := register(t, client, "Alice")
	as := client.ActingAs(&alice)
	as.Put("/profile/colors", url.Values{"personal": {"pink"}, "family": {"pink"}}).AssertInvalid("family")
	as.Put("/profile/colors", url.Values{"personal": {"black"}, "family": {"pink"}}).AssertInvalid("personal")
	as.Put("/profile/colors", url.Values{"personal": {"pink"}, "family": {"mint"}}).AssertValid()
	client.AssertDatabaseHas("users", db.Values{"id": alice.ID, "personal_color": "pink", "family_color": "mint"})
}

func invite(t *testing.T, client *laraveltest.Client, owner models.User, home, email string) string {
	t.Helper()
	body := client.ActingAs(&owner).From(home+"/members").
		Post(home+"/invitations", url.Values{"email": {email}, "role": {"member"}}).AssertValid().Body
	match := regexp.MustCompile(`invitations(?:\\u002[fF]|\\?/)([A-Za-z0-9_-]{43})`).FindStringSubmatch(body)
	if match == nil {
		t.Fatalf("invitation link not shown: %s", body)
	}
	return match[1]
}

func TestRemovedAdminCannotComeBackWithAnInvitation(t *testing.T) {
	client := tests.New(t)
	alice, bob := register(t, client, "Alice"), register(t, client, "Bob")
	home := family(t, client, alice)
	join(t, client, home, alice, bob, "admin")
	client.ActingAs(&bob).Post(home+"/invitations", url.Values{"email": {bob.Email}, "role": {"admin"}}).AssertInvalid("email")
	other := invite(t, client, bob, home, "other@example.test")
	kept := invite(t, client, alice, home, "carol@example.test")

	member, err := workspaces.MemberOf(client.Context(), uuid.MustParse(strings.TrimPrefix(home, "/w/")), bob.ID)
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&alice).Delete(home + "/members/" + member.ID.String()).AssertValid()
	client.NewBrowser().Get("/invitations/"+other).AssertOK().AssertProp("invitation", nil)
	client.NewBrowser().Get("/invitations/"+kept).AssertOK().AssertProp("invitation.workspace_name", "Casa")
	client.ActingAs(&bob).Post("/invitations/"+invite(t, client, alice, home, bob.Email), nil).AssertRedirect(home)
}

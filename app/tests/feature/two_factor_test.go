package feature_test

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/internal/twofactor"
	"app/models"
	"app/tests"
)

func protect(t *testing.T, client *laraveltest.Client, user models.User) (secret string, codes []string) {
	t.Helper()
	if err := twofactor.Begin(client.Context(), user.ID); err != nil {
		t.Fatal(err)
	}
	secret, err := twofactor.Pending(client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	codes, err = twofactor.Confirm(client.Context(), user.ID, phone(t, client, secret))
	if err != nil || len(codes) != 8 {
		t.Fatalf("got %d recovery codes: %v", len(codes), err)
	}
	client.Travel(time.Minute)
	return secret, codes
}

func phone(t *testing.T, client *laraveltest.Client, secret string) string {
	t.Helper()
	code, err := twofactor.Code(secret, date.Now(client.Context()))
	if err != nil {
		t.Fatal(err)
	}
	return code
}

func login(user models.User) url.Values {
	return url.Values{"email": {user.Email}, "password": {password}}
}

func answer(code string) url.Values { return url.Values{"code": {code}} }

func TestTwoFactorAsksForACodeAfterThePassword(t *testing.T) {
	client := tests.New(t)
	alice := register(t, client, "Alice")
	secret, _ := protect(t, client, alice)

	client.Get("/two-factor").AssertRedirect("/login")
	client.Post("/two-factor", answer(phone(t, client, secret))).AssertRedirect("/login")
	client.Post("/login", url.Values{"email": {alice.Email}, "password": {"wrong"}}).AssertInvalid("email")
	client.Get("/two-factor").AssertRedirect("/login")

	client.Post("/login", login(alice)).AssertRedirect("/two-factor")
	client.Get("/").AssertRedirect("/login")
	client.Get("/two-factor").AssertOK().AssertInertia("TwoFactor/Challenge")
	client.Post("/two-factor", answer("000000")).AssertInvalid("code")
	client.Get("/").AssertRedirect("/login")
	code := phone(t, client, secret)
	client.Post("/two-factor", answer(code[:3]+" "+code[3:])).AssertRedirect("/")
	client.Get("/profile/two-factor").AssertOK().AssertProp("state.enabled", true).AssertDontSee(secret)

	other := client.NewBrowser()
	other.Post("/login", login(alice)).AssertRedirect("/two-factor")
	other.Post("/two-factor", answer(code)).AssertInvalid("code")
}

func TestTwoFactorChallengeExpires(t *testing.T) {
	client := tests.New(t)
	alice := register(t, client, "Alice")
	secret, _ := protect(t, client, alice)
	client.Post("/login", login(alice)).AssertRedirect("/two-factor")
	client.Travel(11 * time.Minute)
	client.Post("/two-factor", answer(phone(t, client, secret))).AssertRedirect("/login")
	client.Get("/").AssertRedirect("/login")
}

func TestTwoFactorLimitsGuessesAcrossSessions(t *testing.T) {
	client := tests.New(t)
	alice := register(t, client, "Alice")
	secret, _ := protect(t, client, alice)
	for range 5 {
		browser := client.NewBrowser()
		browser.Post("/login", login(alice)).AssertRedirect("/two-factor")
		browser.Post("/two-factor", answer("000000")).AssertInvalid("code")
	}
	client.Post("/login", login(alice)).AssertRedirect("/two-factor")
	client.Post("/two-factor", answer(phone(t, client, secret))).AssertInvalid("code")
}

func TestRecoveryCodesWorkOnce(t *testing.T) {
	client := tests.New(t)
	alice := register(t, client, "Alice")
	_, codes := protect(t, client, alice)
	client.Post("/login", login(alice)).AssertRedirect("/two-factor")
	client.Post("/two-factor", answer(strings.ToLower(codes[0]))).AssertRedirect("/")
	client.Get("/profile/two-factor").AssertProp("state.codesLeft", 7)

	other := client.NewBrowser()
	other.Post("/login", login(alice)).AssertRedirect("/two-factor")
	other.Post("/two-factor", answer(codes[0])).AssertInvalid("code")

	client.Post("/profile/recovery-codes", url.Values{"current": {"wrong"}}).AssertInvalid("current")
	client.Post("/profile/recovery-codes", url.Values{"current": {password}}).AssertRedirect("/profile/two-factor")
	client.Get("/profile/two-factor").AssertProp("state.codesLeft", 8)
	other.Post("/two-factor", answer(codes[1])).AssertInvalid("code")
}

func TestTurningTwoFactorOnAndOff(t *testing.T) {
	client := tests.New(t)
	alice := register(t, client, "Alice")
	elsewhere := client.NewBrowser()
	elsewhere.Post("/login", login(alice)).AssertRedirect("/")
	client.Post("/login", login(alice)).AssertRedirect("/")

	client.Post("/profile/two-factor", nil).AssertRedirect("/profile/two-factor")
	secret, err := twofactor.Pending(client.Context(), alice.ID)
	if err != nil {
		t.Fatal(err)
	}
	client.Get("/profile/two-factor").AssertOK().AssertProp("setup.key", secret)
	client.NewBrowser().Post("/login", login(alice)).AssertRedirect("/")

	client.Put("/profile/two-factor", url.Values{"code": {"000000"}, "current": {password}}).AssertInvalid("code")
	client.Put("/profile/two-factor", url.Values{"code": {phone(t, client, secret)}, "current": {"wrong"}}).AssertInvalid("current")
	client.Put("/profile/two-factor", url.Values{"code": {phone(t, client, secret)}, "current": {password}}).AssertRedirect("/profile/two-factor")
	client.Get("/profile/two-factor").AssertOK().AssertProp("setup", nil).AssertProp("state.codesLeft", 8)
	elsewhere.Get("/").AssertRedirect("/login")

	stored, err := db.SelectOne[string](client.Context(), `select secret from two_factor where user_id = ?`, alice.ID)
	if err != nil || strings.Contains(stored, secret) {
		t.Errorf("the secret is stored in plain text (%v)", err)
	}
	if plain, err := crypt.DecryptString(client.Context(), stored); err != nil || plain != secret {
		t.Errorf("the stored secret can't be read back: %v", err)
	}

	client.Post("/profile/two-factor", nil).AssertRedirect("/profile/two-factor")
	client.Get("/profile/two-factor").AssertProp("state.enabled", true)
	client.DeleteJSON("/profile/two-factor", map[string]string{"current": "wrong"}).AssertInvalid("current")
	client.DeleteJSON("/profile/two-factor", map[string]string{"current": password}).AssertRedirect("/profile/two-factor")
	client.NewBrowser().Post("/login", login(alice)).AssertRedirect("/")
	client.AssertDatabaseCount("audit_events", 2)
}

func TestAnAbandonedSetupExpires(t *testing.T) {
	client := tests.New(t)
	alice := register(t, client, "Alice")
	as := client.ActingAs(&alice)
	as.Post("/profile/two-factor", nil).AssertValid()
	client.Travel(16 * time.Minute)
	as.Get("/profile/two-factor").AssertOK().AssertProp("setup", nil)
}

func TestOperatorRemovesTwoFactor(t *testing.T) {
	client := tests.New(t)
	alice := register(t, client, "Alice")
	protect(t, client, alice)
	client.CommandArgs([]string{"user:remove-two-factor", alice.Email}).AssertSuccessful()
	client.Post("/login", login(alice)).AssertRedirect("/")
}

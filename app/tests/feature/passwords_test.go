package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"

	"app/mails"
	"app/tests"
)

func TestPasswordRecovery(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	alice := register(t, client, "Alice")

	client.Post("/forgot-password", url.Values{"email": {"nobody@example.test"}}).AssertValid()
	emails.AssertNothingSent()
	client.Post("/forgot-password", url.Values{"email": {alice.Email}}).AssertValid()
	link, err := url.Parse(emails.Sent[mails.ResetPassword]()[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}
	form := url.Values{
		"token": {strings.TrimPrefix(link.Path, "/reset-password/")}, "email": {alice.Email}, "password": {"short"},
	}
	client.Get(link.RequestURI()).AssertOK().AssertProp("valid", true)
	client.Post("/reset-password", form).AssertInvalid("password")
	form.Set("password", "another-synthetic-1")
	client.Post("/reset-password", form).AssertValid()
	client.Get(link.RequestURI()).AssertOK().AssertProp("valid", false)
	client.Post("/reset-password", form).AssertInvalid("email")

	client.Post("/login", url.Values{"email": {alice.Email}, "password": {password}}).AssertInvalid("email")
	client.Post("/login", url.Values{"email": {alice.Email}, "password": {"another-synthetic-1"}}).AssertValid()
}

func TestChangingPassword(t *testing.T) {
	client := tests.New(t)
	alice := register(t, client, "Alice")
	as := client.ActingAs(&alice)
	as.Put("/profile/password", url.Values{"current": {"wrong"}, "password": {"another-synthetic-1"}}).AssertInvalid("current")
	as.Put("/profile/password", url.Values{"current": {password}, "password": {"another-synthetic-1"}}).AssertValid()
	client.NewBrowser().Post("/login", url.Values{"email": {alice.Email}, "password": {"another-synthetic-1"}}).AssertValid()
}

func TestOneAddressCannotTryManyAccounts(t *testing.T) {
	client := tests.New(t).Freeze()
	alice := register(t, client, "Alice")
	for i := range 60 {
		client.Post("/login", url.Values{"email": {fmt.Sprintf("p%d@example.test", i)}, "password": {"x"}}).AssertInvalid("email")
	}
	client.Post("/login", login(alice)).AssertInvalid("email")
	client.NewBrowser().WithIP("203.0.113.7").Post("/login", login(alice)).AssertValid()

	guest := client.NewBrowser()
	for i := range 5 {
		guest.Post("/forgot-password", url.Values{"email": {fmt.Sprintf("p%d@example.test", i)}}).AssertValid()
	}
	guest.Post("/forgot-password", url.Values{"email": {"p6@example.test"}}).AssertInvalid("email")
}

func TestLimitsFollowTheVisitorBehindAChangingProxy(t *testing.T) {
	t.Setenv("VISITOR_IP_HEADER", "X-Real-IP")
	client := tests.New(t).Freeze()
	alice := register(t, client, "Alice")
	from := func(visitor, proxy string) *laraveltest.Client {
		return client.NewBrowser().WithIP(proxy).WithHeader("X-Real-IP", visitor)
	}
	wrong := url.Values{"email": {alice.Email}, "password": {"wrong"}}
	for i := range 5 {
		from("203.0.113.7", fmt.Sprintf("198.51.100.%d", i+1)).Post("/login", wrong).AssertInvalid("email")
	}
	from("203.0.113.7", "198.51.100.9").Post("/login", login(alice)).AssertInvalid("email")
	from("203.0.113.8", "198.51.100.1").Post("/login", login(alice)).AssertValid()
}

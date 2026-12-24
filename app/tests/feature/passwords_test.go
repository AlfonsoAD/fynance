package feature_test

import (
	"net/url"
	"strings"
	"testing"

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

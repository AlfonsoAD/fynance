package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/hash"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestSessionLifecycle(t *testing.T) {
	client := tests.New(t)
	client.Get("/").AssertRedirect("/login")

	secret, err := hash.Make(client.Context(), "synthetic-pass-1")
	if err != nil {
		t.Fatal(err)
	}
	client.Create(factories.User, func(u *models.User) { u.Name, u.Email, u.Password = "User One", "one@example.test", secret })

	client.Post("/login", url.Values{"email": {"one@example.test"}, "password": {"wrong"}})
	client.Get("/").AssertRedirect("/login")

	client.Post("/login", url.Values{"email": {"one@example.test"}, "password": {"synthetic-pass-1"}}).AssertRedirect("/")
	client.Get("/").AssertOK().AssertInertia("Home").AssertProp("name", "User One")

	client.Post("/logout", nil).AssertRedirect("/login")
	client.Get("/").AssertRedirect("/login")
}

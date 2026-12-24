package feature_test

import (
	"net/url"
	"testing"

	"app/tests"
)

func TestSessionLifecycle(t *testing.T) {
	client := tests.New(t)
	register(t, client, "Alice")

	client.Get("/").AssertRedirect("/login")
	client.Post("/login", url.Values{"email": {"alice@example.test"}, "password": {"wrong"}}).
		AssertInvalidMessage("email", "El correo o la contraseña no coinciden.")
	client.Post("/login", url.Values{"email": {"Alice@example.test"}, "password": {password}}).AssertRedirect("/")
	client.Post("/logout", nil).AssertRedirect("/login")
	client.Get("/").AssertRedirect("/login")
}

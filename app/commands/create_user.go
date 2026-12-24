package commands

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"go.laravel.com/console"

	"app/internal/workspaces"
)

// CreateUser adds a user with a personal workspace. Everyone else joins by invitation.
type CreateUser struct{}

func (*CreateUser) Name() string        { return "user:create" }
func (*CreateUser) Description() string { return "Create a user with a personal workspace" }

func (*CreateUser) Run(ctx context.Context, c *console.Console) error {
	name, err := c.Ask(ctx, "Name", console.Required())
	if err != nil {
		return err
	}
	email, err := c.Ask(ctx, "Email", console.Required())
	if err != nil {
		return err
	}
	password, err := c.Secret(ctx, "Password (10 characters or more)", console.Required())
	if err != nil {
		return err
	}
	if utf8.RuneCountInString(password) < 10 {
		return errors.New("the password needs 10 characters or more")
	}
	if _, err := workspaces.Register(ctx, strings.TrimSpace(name), strings.ToLower(strings.TrimSpace(email)), password); err != nil {
		return err
	}
	c.Success("User created.")
	return nil
}

package commands

import (
	"context"
	"crypto/rand"
	"errors"
	"os"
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
	if email := os.Getenv("NEW_USER_EMAIL"); email != "" {
		return createWithoutPassword(ctx, c, os.Getenv("NEW_USER_NAME"), email)
	}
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
	if err := register(ctx, name, email, password); err != nil {
		return err
	}
	c.Success("User created.")
	return nil
}

// createWithoutPassword is for hosts without a terminal. Nobody ever sees the random password: the person picks one by email.
func createWithoutPassword(ctx context.Context, c *console.Console, name, email string) error {
	if strings.TrimSpace(name) == "" {
		return errors.New("NEW_USER_NAME is required")
	}
	if err := register(ctx, name, email, rand.Text()); err != nil {
		return err
	}
	c.Success("User created. Choose the password from the forgotten password page.")
	return nil
}

func register(ctx context.Context, name, email, password string) error {
	_, err := workspaces.Register(ctx, strings.TrimSpace(name), strings.ToLower(strings.TrimSpace(email)), password)
	return err
}

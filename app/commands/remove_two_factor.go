package commands

import (
	"context"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/db"

	"app/internal/audit"
	"app/internal/twofactor"
)

// RemoveTwoFactor is for someone who lost both the phone and the recovery codes. Confirm who is asking first.
type RemoveTwoFactor struct{}

func (*RemoveTwoFactor) Name() string { return "user:remove-two-factor" }
func (*RemoveTwoFactor) Description() string {
	return "Let a user sign in with only the password again"
}

func (*RemoveTwoFactor) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "email", Description: "The user's email", Required: true}}
}

func (*RemoveTwoFactor) Run(ctx context.Context, c *console.Console) error {
	user, err := db.SelectOne[int64](ctx, `select id from users where email = ?`, strings.ToLower(c.Args[0]))
	if err != nil {
		return err
	}
	err = audit.Do(ctx, audit.Event{Actor: user, Action: "two_factor.remove_by_operator"}, func(ctx context.Context) error {
		return twofactor.Remove(ctx, user)
	})
	if err != nil {
		return err
	}
	c.Success("Two-factor removed.")
	return nil
}

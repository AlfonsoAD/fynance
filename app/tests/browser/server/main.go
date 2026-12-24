// The browser tests run this server: the same app plus a command that creates synthetic people.
package main

import (
	"context"
	"os"
	"uuid"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/numeric"

	"app/bootstrap"
	"app/internal/accounts"
	"app/internal/workspaces"
)

func main() {
	options := bootstrap.Options()
	options.Commands = append(options.Commands, &createPeople{})
	laravel.Run(options)
}

type createPeople struct{}

func (*createPeople) Name() string        { return "browser:people" }
func (*createPeople) Description() string { return "Create synthetic people for one browser test" }

func (*createPeople) Run(ctx context.Context, _ *console.Console) error {
	email, password := os.Getenv("BROWSER_EMAIL"), os.Getenv("BROWSER_PASSWORD")
	owner, err := workspaces.Register(ctx, "Demo", email, password)
	if err != nil {
		return err
	}
	if os.Getenv("BROWSER_ACCOUNTS") == "1" {
		personal, err := workspaces.Personal(ctx, owner.ID)
		if err != nil {
			return err
		}
		for _, a := range []struct{ name, subtype, balance string }{
			{"Nu", "bank", "14365"}, {"Cartera", "cash", "919"}, {"Ahorro", "savings", "5000"}, {"Tarjeta BBVA", "credit", "2300.50"},
		} {
			opening := accounts.Opening{ID: uuid.New(), Name: a.name, Subtype: a.subtype, Balance: numeric.MustParse(a.balance)}
			if err := accounts.Open(ctx, owner.ID, personal.ID, opening); err != nil {
				return err
			}
		}
	}
	if os.Getenv("BROWSER_FAMILY") != "1" {
		return nil
	}
	mother, err := workspaces.Register(ctx, "Mamá", "mama-"+email, password)
	if err != nil {
		return err
	}
	home, err := workspaces.CreateFamily(ctx, owner.ID, "Casa")
	if err != nil {
		return err
	}
	token, err := workspaces.Invite(ctx, home, owner.ID, mother.Email, "member")
	if err != nil {
		return err
	}
	_, err = workspaces.AcceptInvitation(ctx, token, mother)
	return err
}

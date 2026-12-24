package seeders

import (
	"context"

	laravel "go.laravel.com"

	"app/internal/workspaces"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
}

func database(ctx context.Context) error {
	_, err := workspaces.Register(ctx, "Demo", "demo@example.test", "demo-password")
	return err
}

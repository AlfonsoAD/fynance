package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/internal/push"
)

type Services struct {
	Push *push.Sender
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Push: push.NewSender(env.String("VAPID_PUBLIC_KEY"), env.String("VAPID_PRIVATE_KEY"), env.String("APP_URL")),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

package commands

import (
	"context"

	"github.com/SherClockHolmes/webpush-go"
	"go.laravel.com/console"
)

// GeneratePushKeys prints them without saving. New keys stop every device until its owner turns notifications on again.
type GeneratePushKeys struct{}

func (*GeneratePushKeys) Name() string { return "push:keys" }
func (*GeneratePushKeys) Description() string {
	return "Print a new pair of keys for push notifications"
}

func (*GeneratePushKeys) Run(_ context.Context, c *console.Console) error {
	private, public, err := webpush.GenerateVAPIDKeys()
	if err != nil {
		return err
	}
	c.Line("VAPID_PUBLIC_KEY=" + public)
	c.Line("VAPID_PRIVATE_KEY=" + private)
	return nil
}

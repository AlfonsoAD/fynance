package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createTwoFactorTable(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
-- The secret is encrypted with APP_KEY. Recovery codes are hashes, and last_step stops a code from working twice.
create table two_factor (
  user_id bigint primary key references users(id) on delete cascade,
  secret text not null,
  recovery_codes text[] not null default '{}',
  last_step bigint not null default 0,
  created_at timestamptz not null,
  confirmed_at timestamptz
);
`)
	return err
}

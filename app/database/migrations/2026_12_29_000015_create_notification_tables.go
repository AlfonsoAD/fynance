package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createNotificationTables(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
-- One row per browser. An endpoint is an address that anyone holding our keys can write to, so it is never shown.
create table push_devices (
  id uuid primary key default uuidv7(),
  user_id bigint not null references users(id) on delete cascade,
  endpoint text not null unique,
  p256dh text not null,
  auth text not null,
  created_at timestamptz not null default now()
);
create index push_devices_user on push_devices (user_id);

-- reminded_on is the last day with a morning summary, so several servers never send it twice.
create table notification_settings (
  user_id bigint primary key references users(id) on delete cascade,
  payments boolean not null default true,
  chores boolean not null default true,
  swaps boolean not null default true,
  reminded_on date
);
`)
	return err
}

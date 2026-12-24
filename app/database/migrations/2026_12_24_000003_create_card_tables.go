package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createCardTables(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
create table card_settings (
  account_id uuid primary key,
  workspace_id uuid not null,
  closing_day integer not null check (closing_day between 1 and 31),
  payment_days integer not null check (payment_days between 1 and 27),
  updated_at timestamptz not null default now(),
  foreign key (workspace_id, account_id) references accounts (workspace_id, id)
);

create table card_statements (
  account_id uuid not null,
  workspace_id uuid not null,
  closes_on date not null,
  amount numeric(20,2) not null check (amount >= 0),
  confirmed_by bigint not null references users(id),
  updated_at timestamptz not null default now(),
  primary key (account_id, closes_on),
  foreign key (workspace_id, account_id) references accounts (workspace_id, id)
);
`)
	return err
}

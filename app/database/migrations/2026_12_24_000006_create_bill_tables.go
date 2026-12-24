package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createBillTables(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
create table schedules (
  id uuid primary key default uuidv7(),
  workspace_id uuid not null references workspaces(id),
  name text not null check (btrim(name) <> ''),
  amount numeric(20,2) not null check (amount > 0),
  currency char(3) not null check (currency in ('MXN','USD')),
  frequency text not null check (frequency in ('once','weekly','semimonthly','monthly','annual')),
  interval_count integer not null default 1 check (interval_count between 1 and 24),
  anchor_on date not null,
  category_id uuid not null,
  created_by bigint not null references users(id),
  archived_at timestamptz,
  created_at timestamptz not null default now(),
  unique (workspace_id, id),
  foreign key (workspace_id, category_id) references accounts (workspace_id, id)
);

create table scheduled_occurrences (
  id uuid primary key default uuidv7(),
  workspace_id uuid not null,
  schedule_id uuid not null,
  due_on date not null,
  expected_amount numeric(20,2) not null check (expected_amount > 0),
  currency char(3) not null check (currency in ('MXN','USD')),
  cancelled_at timestamptz,
  unique (schedule_id, due_on),
  unique (workspace_id, id),
  foreign key (workspace_id, schedule_id) references schedules (workspace_id, id)
);
create index scheduled_occurrences_due on scheduled_occurrences (workspace_id, due_on) where cancelled_at is null;

create table occurrence_payments (
  id uuid primary key default uuidv7(),
  workspace_id uuid not null,
  occurrence_id uuid not null,
  transaction_id uuid not null,
  applied_amount numeric(20,2) not null check (applied_amount > 0),
  reversed_at timestamptz,
  created_at timestamptz not null default now(),
  foreign key (workspace_id, occurrence_id) references scheduled_occurrences (workspace_id, id),
  foreign key (workspace_id, transaction_id) references transactions (workspace_id, id)
);
create unique index occurrence_payments_transaction on occurrence_payments (transaction_id) where reversed_at is null;
create index occurrence_payments_occurrence on occurrence_payments (occurrence_id) where reversed_at is null;
`)
	return err
}

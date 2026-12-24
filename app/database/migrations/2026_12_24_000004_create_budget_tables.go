package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createBudgetTables(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
create table budgets (
  id uuid primary key default uuidv7(),
  workspace_id uuid not null references workspaces(id),
  month_start date not null check (extract(day from month_start) = 1),
  updated_by bigint not null references users(id),
  updated_at timestamptz not null default now(),
  unique (workspace_id, month_start),
  unique (workspace_id, id)
);

create table budget_items (
  budget_id uuid not null,
  workspace_id uuid not null,
  account_id uuid not null,
  limit_amount numeric(20,2) not null check (limit_amount >= 0),
  primary key (budget_id, account_id),
  foreign key (workspace_id, budget_id) references budgets (workspace_id, id),
  foreign key (workspace_id, account_id) references accounts (workspace_id, id)
);
`)
	return err
}

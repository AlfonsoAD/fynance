package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createReconciliationsTable(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
create table reconciliations (
  id uuid primary key default uuidv7(),
  workspace_id uuid not null references workspaces(id),
  account_id uuid not null,
  request_key uuid not null,
  as_of date not null,
  book_balance_before numeric(20,2) not null,
  observed_balance numeric(20,2) not null,
  adjustment_tx_id uuid unique,
  note text,
  reconciled_by bigint not null references users(id),
  created_at timestamptz not null default now(),
  unique (reconciled_by, request_key),
  foreign key (workspace_id, account_id) references accounts (workspace_id, id),
  foreign key (workspace_id, adjustment_tx_id) references transactions (workspace_id, id),
  check ((observed_balance = book_balance_before) = (adjustment_tx_id is null)),
  check (adjustment_tx_id is null or btrim(coalesce(note, '')) <> '')
);
create index reconciliations_account on reconciliations (workspace_id, account_id, created_at desc);
`)
	return err
}

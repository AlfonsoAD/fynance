package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createConceptTables(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
create table concepts (
  id uuid primary key default uuidv7(),
  workspace_id uuid not null references workspaces(id),
  category_id uuid not null,
  name text not null check (btrim(name) <> ''),
  archived_at timestamptz,
  created_at timestamptz not null default now(),
  unique (workspace_id, id),
  foreign key (workspace_id, category_id) references accounts (workspace_id, id)
);
create unique index concepts_name on concepts (category_id, lower(name));

create table budget_details (
  budget_id uuid not null,
  workspace_id uuid not null,
  concept_id uuid not null,
  limit_amount numeric(20,2) not null check (limit_amount >= 0),
  primary key (budget_id, concept_id),
  foreign key (workspace_id, budget_id) references budgets (workspace_id, id),
  foreign key (workspace_id, concept_id) references concepts (workspace_id, id)
);
create index budget_details_concept on budget_details (concept_id);

alter table transactions add column concept_id uuid,
  add foreign key (workspace_id, concept_id) references concepts (workspace_id, id);
create index transactions_concept on transactions (concept_id, occurred_on) where concept_id is not null;

alter table schedules add column concept_id uuid,
  add foreign key (workspace_id, concept_id) references concepts (workspace_id, id);
`)
	return err
}

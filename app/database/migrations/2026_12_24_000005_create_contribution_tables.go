package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createContributionTables(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
alter table workspace_members add constraint workspace_members_workspace_id_id_key unique (workspace_id, id);

create table contribution_plans (
  id uuid primary key default uuidv7(),
  workspace_id uuid not null references workspaces(id),
  method text not null check (method in ('equal','fixed','weighted')),
  frequency text not null check (frequency in ('weekly','semimonthly','monthly')),
  anchor_on date not null,
  active_until date,
  total_target numeric(20,2) check (total_target > 0),
  created_by bigint not null references users(id),
  created_at timestamptz not null default now(),
  unique (workspace_id, id),
  check ((method = 'weighted') = (total_target is not null))
);
create unique index contribution_plans_one_active on contribution_plans (workspace_id) where active_until is null;

create table contribution_plan_members (
  workspace_id uuid not null,
  plan_id uuid not null,
  member_id uuid not null,
  amount numeric(20,2) not null check (amount > 0),
  weight integer check (weight > 0),
  primary key (plan_id, member_id),
  foreign key (workspace_id, plan_id) references contribution_plans (workspace_id, id),
  foreign key (workspace_id, member_id) references workspace_members (workspace_id, id)
);

create table contribution_dues (
  id uuid primary key default uuidv7(),
  workspace_id uuid not null,
  plan_id uuid not null,
  member_id uuid not null,
  due_on date not null,
  expected_amount numeric(20,2) not null check (expected_amount > 0),
  cancelled_at timestamptz,
  unique (plan_id, member_id, due_on),
  unique (workspace_id, id),
  foreign key (plan_id, member_id) references contribution_plan_members (plan_id, member_id),
  foreign key (workspace_id, member_id) references workspace_members (workspace_id, id)
);
create index contribution_dues_member on contribution_dues (workspace_id, member_id, due_on);

create table contributions (
  id uuid primary key default uuidv7(),
  workspace_id uuid not null references workspaces(id),
  member_id uuid not null,
  origin_workspace_id uuid,
  personal_transaction_id uuid unique,
  family_transaction_id uuid not null unique,
  amount numeric(20,2) not null check (amount > 0),
  occurred_on date not null,
  recorded_by bigint not null references users(id),
  reversed_at timestamptz,
  created_at timestamptz not null default now(),
  unique (workspace_id, id),
  foreign key (workspace_id, member_id) references workspace_members (workspace_id, id),
  foreign key (workspace_id, family_transaction_id) references transactions (workspace_id, id),
  foreign key (origin_workspace_id, personal_transaction_id) references transactions (workspace_id, id),
  check ((origin_workspace_id is null) = (personal_transaction_id is null)),
  check (origin_workspace_id <> workspace_id)
);
create index contributions_member on contributions (workspace_id, member_id, occurred_on);

create table contribution_allocations (
  id uuid primary key default uuidv7(),
  workspace_id uuid not null,
  contribution_id uuid not null,
  due_id uuid not null,
  amount numeric(20,2) not null check (amount > 0),
  reversed_at timestamptz,
  foreign key (workspace_id, contribution_id) references contributions (workspace_id, id),
  foreign key (workspace_id, due_id) references contribution_dues (workspace_id, id)
);
create unique index contribution_allocations_once on contribution_allocations (contribution_id, due_id) where reversed_at is null;
create index contribution_allocations_due on contribution_allocations (due_id) where reversed_at is null;
`)
	return err
}

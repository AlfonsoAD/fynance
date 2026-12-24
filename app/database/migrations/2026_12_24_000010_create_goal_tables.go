package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createGoalTables(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
create table goals (
  id uuid primary key,
  workspace_id uuid not null references workspaces(id),
  name text not null check (btrim(name) <> ''),
  target_amount numeric(20,2) not null check (target_amount > 0),
  target_on date,
  created_by bigint not null references users(id),
  created_at timestamptz not null default now(),
  closed_at timestamptz,
  unique (workspace_id, id)
);

create table goal_entries (
  id uuid primary key default uuidv7(),
  workspace_id uuid not null,
  goal_id uuid not null,
  account_workspace_id uuid not null,
  account_id uuid not null,
  kind text not null check (kind in ('reserve','release','spend')),
  amount numeric(20,2) not null check (amount > 0),
  occurred_on date not null,
  transaction_id uuid,
  created_by bigint not null references users(id),
  created_at timestamptz not null default now(),
  reversed_at timestamptz,
  foreign key (workspace_id, goal_id) references goals (workspace_id, id),
  foreign key (account_workspace_id, account_id) references accounts (workspace_id, id),
  foreign key (account_workspace_id, transaction_id) references transactions (workspace_id, id),
  check ((kind = 'spend') = (transaction_id is not null))
);
create index goal_entries_goal on goal_entries (goal_id, account_id);
create index goal_entries_account on goal_entries (account_workspace_id, account_id);
create index goal_entries_transaction on goal_entries (transaction_id) where transaction_id is not null;

-- What someone set aside for a family goal stops counting when they leave the family: the money was always theirs.
create view goal_balances as
select e.goal_id, e.workspace_id, e.account_workspace_id, e.account_id, g.closed_at is not null as closed,
  (case when e.account_workspace_id = e.workspace_id or exists (select 1 from workspace_members m
      where m.workspace_id = e.workspace_id and m.user_id = o.owner_id and m.revoked_at is null)
    then sum(case e.kind when 'reserve' then e.amount else -e.amount end) else 0 end)::numeric(20,2) as held,
  coalesce(sum(e.amount) filter (where e.kind = 'spend'), 0)::numeric(20,2) as used
from goal_entries e
join goals g on g.id = e.goal_id
join workspaces o on o.id = e.account_workspace_id
where e.reversed_at is null
group by e.goal_id, e.workspace_id, e.account_workspace_id, e.account_id, g.closed_at, o.owner_id;
`)
	return err
}

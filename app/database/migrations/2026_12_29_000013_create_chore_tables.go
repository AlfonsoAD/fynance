package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createChoreTables(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
-- Weekdays is a bit mask where Sunday is 1. Turns exist up to generated_until, and next_position is whose turn comes after.
create table chores (
  id uuid primary key,
  workspace_id uuid not null references workspaces(id),
  name text not null check (btrim(name) <> ''),
  effort smallint not null check (effort between 1 and 3),
  frequency text not null check (frequency in ('daily','weekdays','weekly','biweekly','monthly')),
  weekdays smallint not null default 0 check (weekdays between 0 and 127),
  starts_on date not null,
  assignment text not null check (assignment in ('fixed','rotation','anyone')),
  next_position integer not null default 0,
  generated_until date not null,
  created_by bigint not null references users(id),
  created_at timestamptz not null default now(),
  archived_at timestamptz,
  unique (workspace_id, id),
  check ((frequency = 'weekdays') = (weekdays > 0))
);
create index chores_workspace on chores (workspace_id) where archived_at is null;

create table chore_members (
  workspace_id uuid not null,
  chore_id uuid not null,
  member_id uuid not null,
  position integer not null,
  primary key (chore_id, member_id),
  foreign key (workspace_id, chore_id) references chores (workspace_id, id),
  foreign key (workspace_id, member_id) references workspace_members (workspace_id, id)
);

-- A turn without a member is for whoever can. Effort is copied so later changes don't rewrite past work.
create table chore_turns (
  id uuid primary key default uuidv7(),
  workspace_id uuid not null,
  chore_id uuid not null,
  due_on date not null,
  effort smallint not null check (effort between 1 and 3),
  member_id uuid,
  asked_id uuid,
  declined_id uuid,
  done_by uuid,
  done_on date,
  skipped_at timestamptz,
  unique (chore_id, due_on),
  foreign key (workspace_id, chore_id) references chores (workspace_id, id),
  foreign key (workspace_id, member_id) references workspace_members (workspace_id, id),
  foreign key (workspace_id, asked_id) references workspace_members (workspace_id, id),
  foreign key (workspace_id, declined_id) references workspace_members (workspace_id, id),
  foreign key (workspace_id, done_by) references workspace_members (workspace_id, id),
  check ((done_by is null) = (done_on is null)),
  check (done_by is null or skipped_at is null),
  check (asked_id is null or (member_id is not null and asked_id <> member_id and done_by is null and skipped_at is null))
);
create index chore_turns_open on chore_turns (workspace_id, due_on) where done_by is null and skipped_at is null;
create index chore_turns_done on chore_turns (workspace_id, done_on) where done_by is not null;
`)
	return err
}

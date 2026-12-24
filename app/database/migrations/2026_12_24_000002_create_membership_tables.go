package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createMembershipTables(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
create unique index accounts_unique_name on accounts (workspace_id, (case when kind in ('income','expense') then kind else 'balance' end), lower(btrim(name)))
  where archived_at is null;

create table invitations (
  id uuid primary key default uuidv7(),
  workspace_id uuid not null references workspaces(id),
  email text not null check (email = lower(email)),
  role text not null check (role in ('admin','member')),
  token_hash text not null unique,
  invited_by bigint not null references users(id),
  expires_at timestamptz not null,
  consumed_at timestamptz,
  revoked_at timestamptz,
  created_at timestamptz not null default now()
);
create unique index invitations_one_pending on invitations (workspace_id, email) where consumed_at is null and revoked_at is null;

alter table users
  add column personal_color text not null default 'corn',
  add column family_color text not null default 'sky',
  add constraint users_personal_color_check check (personal_color in ('corn','sky','mint','pink','peach','lilac','lime','silver')),
  add constraint users_family_color_check check (family_color in ('corn','sky','mint','pink','peach','lilac','lime','silver')),
  add constraint users_distinct_colors check (personal_color <> family_color);
`)
	return err
}

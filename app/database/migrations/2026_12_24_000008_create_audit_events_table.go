package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createAuditEventsTable(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
create table audit_events (
  id uuid primary key default uuidv7(),
  workspace_id uuid references workspaces(id),
  actor_id bigint references users(id),
  action text not null check (btrim(action) <> ''),
  entity_id uuid,
  occurred_at timestamptz not null default now()
);
create index audit_events_workspace on audit_events (workspace_id, occurred_at desc);

create function audit_append_only() returns trigger language plpgsql as $$
begin
  raise exception 'audit: events are append-only' using errcode = 'restrict_violation';
end $$;
create trigger audit_events_append_only before update or delete or truncate on audit_events
  for each statement execute function audit_append_only();
`)
	return err
}

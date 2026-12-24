// Package audit records who changed settings and access. Movements already carry their own author and history.
package audit

import (
	"context"
	"uuid"

	"go.laravel.com/db"
)

// Event never carries amounts, emails, or secrets.
type Event struct {
	Actor     int64
	Workspace uuid.UUID
	Action    string
	Entity    uuid.UUID
}

func Record(ctx context.Context, e Event) error {
	_, err := db.Exec(ctx, `insert into audit_events (workspace_id, actor_id, action, entity_id) values (?, ?, ?, ?)`,
		optional(e.Workspace), e.Actor, e.Action, optional(e.Entity))
	return err
}

// Do makes the change and its record succeed or fail together.
func Do(ctx context.Context, e Event, change func(ctx context.Context) error) error {
	return db.TransactionWithAttempts(ctx, 3, func(ctx context.Context) error {
		if err := change(ctx); err != nil {
			return err
		}
		return Record(ctx, e)
	})
}

func optional(id uuid.UUID) *uuid.UUID {
	if id == uuid.Nil() {
		return nil
	}
	return &id
}

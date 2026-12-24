// Package workspaces manages personal and family spaces and who can use them.
package workspaces

import (
	"context"
	"errors"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

const sessionKey = "workspace_id"

var ErrAlreadyInFamily = errors.New("workspaces: user already belongs to a family")

type Workspace struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	Kind string    `json:"kind"`
	Role string    `json:"role"`
}

func (w Workspace) IsFamily() bool  { return w.Kind == "family" }
func (w Workspace) CanManage() bool { return w.Role == "owner" || w.Role == "admin" }

const selectWorkspaces = `select w.id, w.name, w.kind, m.role from workspaces w
	join workspace_members m on m.workspace_id = w.id
	where m.user_id = ? and m.revoked_at is null and w.archived_at is null`

func ForUser(ctx context.Context, userID int64) ([]Workspace, error) {
	return db.Select[Workspace](ctx, selectWorkspaces+` order by w.kind desc, m.joined_at`, userID)
}

func Find(ctx context.Context, userID int64, id uuid.UUID) (Workspace, error) {
	return db.SelectOne[Workspace](ctx, selectWorkspaces+` and w.id = ?`, userID, id)
}

// FromRequest loads the workspace in the URL, or fails with a 404 when the user isn't a member.
func FromRequest(r *web.Request) (Workspace, error) {
	id, err := uuid.Parse(r.PathValue("workspace"))
	if err != nil {
		return Workspace{}, web.Errorf(404, "workspace not found")
	}
	w, err := Find(r, models.CurrentUser(r).ID, id)
	if err == nil {
		r.Session().Put(sessionKey, w.ID.String())
	}
	return w, err
}

func ManagedFromRequest(r *web.Request) (Workspace, error) {
	w, err := FromRequest(r)
	if err == nil && !w.CanManage() {
		return w, web.Errorf(403, "not allowed")
	}
	return w, err
}

// FamilyFromRequest is FromRequest for pages that only make sense in a household.
func FamilyFromRequest(r *web.Request) (Workspace, error) {
	w, err := FromRequest(r)
	if err == nil && !w.IsFamily() {
		return w, web.Errorf(404, "not a household")
	}
	return w, err
}

func Personal(ctx context.Context, userID int64) (Workspace, error) {
	return db.SelectOne[Workspace](ctx, selectWorkspaces+` and w.kind = 'personal'`, userID)
}

// Current returns the last workspace the user opened, or their personal one.
func Current(r *web.Request) (Workspace, error) {
	user := models.CurrentUser(r)
	if last, ok := r.Session().Get(sessionKey).(string); ok {
		if id, err := uuid.Parse(last); err == nil {
			if w, err := Find(r, user.ID, id); err == nil {
				return w, nil
			}
		}
	}
	return Personal(r, user.ID)
}

func Register(ctx context.Context, name, email, password string) (models.User, error) {
	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return models.User{}, err
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (models.User, error) {
		user := models.User{Name: name, Email: email, Password: hashed}
		if err := model.Create(ctx, &user); err != nil {
			return user, err
		}
		_, err := create(ctx, user.ID, "personal", name)
		return user, err
	})
}

func CreateFamily(ctx context.Context, userID int64, name string) (uuid.UUID, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (uuid.UUID, error) {
		if err := requireNoFamily(ctx, userID); err != nil {
			return uuid.Nil(), err
		}
		return create(ctx, userID, "family", name)
	})
}

// requireNoFamily locks the user so two concurrent requests can't both join one.
func requireNoFamily(ctx context.Context, userID int64) error {
	if _, err := db.SelectOne[int64](ctx, `select id from users where id = ? for update`, userID); err != nil {
		return err
	}
	found, err := db.Select[Workspace](ctx, selectWorkspaces+` and w.kind = 'family'`, userID)
	if err != nil {
		return err
	}
	if len(found) > 0 {
		return ErrAlreadyInFamily
	}
	return nil
}

type seedAccount struct{ name, kind, subtype string }

var seedAccounts = map[string][]seedAccount{
	"personal": {
		{"Despensa", "expense", "category"}, {"Comida", "expense", "category"}, {"Gasolina", "expense", "category"},
		{"Salud", "expense", "category"}, {"Otros", "expense", "category"}, {"Servicios", "expense", "category"},
		{"Suscripciones", "expense", "category"}, {"Aportación al hogar", "expense", "contribution"},
		{"Sueldo", "income", "category"}, {"Otros ingresos", "income", "category"},
	},
	"family": {
		{"Despensa", "expense", "category"}, {"Luz", "expense", "category"}, {"Agua", "expense", "category"},
		{"Gas", "expense", "category"}, {"Otros", "expense", "category"}, {"Internet", "expense", "category"},
		{"Mantenimiento", "expense", "category"}, {"Aportaciones", "income", "contribution"},
		{"Otros ingresos", "income", "category"},
	},
}

func create(ctx context.Context, ownerID int64, kind, name string) (uuid.UUID, error) {
	id, err := db.SelectOne[uuid.UUID](ctx, `insert into workspaces (name, kind, owner_id) values (?, ?, ?) returning id`, name, kind, ownerID)
	if err != nil {
		return id, err
	}
	if _, err := db.Exec(ctx, `insert into workspace_members (workspace_id, user_id, role) values (?, ?, 'owner')`, id, ownerID); err != nil {
		return id, err
	}
	seeds := append([]seedAccount{{"Saldo inicial", "equity", "opening"}, {"Ajustes", "equity", "adjustment"}}, seedAccounts[kind]...)
	for i, a := range seeds {
		if _, err := db.Exec(ctx, `insert into accounts (workspace_id, name, kind, subtype, display_order) values (?, ?, ?, ?, ?)`,
			id, a.name, a.kind, a.subtype, i); err != nil {
			return id, err
		}
	}
	return id, nil
}

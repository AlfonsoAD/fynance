package workspaces

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"uuid"

	"go.laravel.com/db"

	"app/internal/contributions"
	"app/models"
)

var (
	ErrInvitationInvalid = errors.New("workspaces: invitation is invalid, used, or expired")
	ErrAlreadyMember     = errors.New("workspaces: that person is already a member")
)

type Member struct {
	ID     uuid.UUID `json:"id"`
	UserID int64     `json:"user_id"`
	Name   string    `json:"name"`
	Role   string    `json:"role"`
}

type Invitation struct {
	ID            uuid.UUID `json:"id"`
	WorkspaceID   uuid.UUID `json:"-"`
	WorkspaceName string    `json:"workspace_name"`
	Email         string    `json:"email"`
	Role          string    `json:"role"`
}

func Members(ctx context.Context, workspace uuid.UUID) ([]Member, error) {
	return db.Select[Member](ctx, `select m.id, m.user_id, u.name, m.role from workspace_members m
		join users u on u.id = m.user_id where m.workspace_id = ? and m.revoked_at is null order by m.joined_at, m.id`, workspace)
}

func MemberOf(ctx context.Context, workspace uuid.UUID, userID int64) (Member, error) {
	return db.SelectOne[Member](ctx, `select m.id, m.user_id, u.name, m.role from workspace_members m
		join users u on u.id = m.user_id where m.workspace_id = ? and m.user_id = ? and m.revoked_at is null`, workspace, userID)
}

// RemoveMember also revokes the invitations the person created or could accept, so none of them is a way back in.
func RemoveMember(ctx context.Context, workspace, member uuid.UUID) error {
	return db.TransactionWithAttempts(ctx, 3, func(ctx context.Context) error {
		if _, err := db.SelectOne[uuid.UUID](ctx, `select id from workspaces where id = ? for update`, workspace); err != nil {
			return err
		}
		if err := contributions.LockPlan(ctx, workspace); err != nil {
			return err
		}
		user, err := db.SelectOne[int64](ctx, `update workspace_members set revoked_at = now()
			where id = ? and workspace_id = ? and role <> 'owner' and revoked_at is null returning user_id`, member, workspace)
		if err != nil {
			return err
		}
		if _, err := db.Exec(ctx, `update invitations set revoked_at = now() where workspace_id = ? and consumed_at is null and revoked_at is null
			and (invited_by = ? or email = (select email from users where id = ?))`, workspace, user, user); err != nil {
			return err
		}
		return contributions.Leave(ctx, workspace, member)
	})
}

const selectInvitations = `select i.id, i.workspace_id, w.name as workspace_name, i.email, i.role
	from invitations i join workspaces w on w.id = i.workspace_id
	where i.consumed_at is null and i.revoked_at is null and i.expires_at > now() and w.archived_at is null`

func PendingInvitations(ctx context.Context, workspace uuid.UUID) ([]Invitation, error) {
	return db.Select[Invitation](ctx, selectInvitations+` and i.workspace_id = ? order by i.created_at`, workspace)
}

func FindInvitation(ctx context.Context, token string) (Invitation, error) {
	return findInvitation(ctx, token, "")
}

func findInvitation(ctx context.Context, token, lock string) (Invitation, error) {
	found, err := db.Select[Invitation](ctx, selectInvitations+` and i.token_hash = ? `+lock, hashToken(token))
	if err != nil {
		return Invitation{}, err
	}
	if len(found) == 0 {
		return Invitation{}, ErrInvitationInvalid
	}
	return found[0], nil
}

// Invite replaces any pending invitation for the email. The token is only returned here; the database keeps its hash.
func Invite(ctx context.Context, workspace uuid.UUID, actor int64, email, role string) (string, error) {
	raw := make([]byte, 32)
	rand.Read(raw)
	token := base64.RawURLEncoding.EncodeToString(raw)
	err := db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.SelectOne[uuid.UUID](ctx, `select id from workspaces where id = ? for update`, workspace); err != nil {
			return err
		}
		member, err := db.SelectOne[bool](ctx, `select exists (select 1 from workspace_members m join users u on u.id = m.user_id
			where m.workspace_id = ? and u.email = ? and m.revoked_at is null)`, workspace, email)
		if err != nil {
			return err
		}
		if member {
			return ErrAlreadyMember
		}
		if _, err := db.Exec(ctx, `update invitations set revoked_at = now()
			where workspace_id = ? and email = ? and consumed_at is null and revoked_at is null`, workspace, email); err != nil {
			return err
		}
		_, err = db.Exec(ctx, `insert into invitations (workspace_id, email, role, token_hash, invited_by, expires_at)
			values (?, ?, ?, ?, ?, now() + interval '7 days')`, workspace, email, role, hashToken(token), actor)
		return err
	})
	return token, err
}

func RevokeInvitation(ctx context.Context, workspace, id uuid.UUID) error {
	_, err := db.SelectOne[uuid.UUID](ctx, `update invitations set revoked_at = now()
		where id = ? and workspace_id = ? and consumed_at is null and revoked_at is null returning id`, id, workspace)
	return err
}

func AcceptInvitation(ctx context.Context, token string, user models.User) (uuid.UUID, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (uuid.UUID, error) {
		return accept(ctx, token, user)
	})
}

func RegisterInvited(ctx context.Context, token, name, password string) (models.User, uuid.UUID, error) {
	var user models.User
	workspace, err := db.TransactionValue(ctx, func(ctx context.Context) (uuid.UUID, error) {
		inv, err := FindInvitation(ctx, token)
		if err != nil {
			return uuid.Nil(), err
		}
		if user, err = Register(ctx, name, inv.Email, password); err != nil {
			return uuid.Nil(), err
		}
		return accept(ctx, token, user)
	})
	return user, workspace, err
}

func accept(ctx context.Context, token string, user models.User) (uuid.UUID, error) {
	inv, err := findInvitation(ctx, token, "for update of i")
	if err != nil {
		return uuid.Nil(), err
	}
	if inv.Email != user.Email {
		return uuid.Nil(), ErrInvitationInvalid
	}
	if err := requireNoFamily(ctx, user.ID); err != nil {
		return uuid.Nil(), err
	}
	if err := contributions.LockPlan(ctx, inv.WorkspaceID); err != nil {
		return uuid.Nil(), err
	}
	member, err := db.SelectOne[uuid.UUID](ctx, `insert into workspace_members (workspace_id, user_id, role) values (?, ?, ?)
		on conflict (workspace_id, user_id) do update set role = excluded.role, revoked_at = null, joined_at = now() returning id`,
		inv.WorkspaceID, user.ID, inv.Role)
	if err != nil {
		return uuid.Nil(), err
	}
	if err := contributions.Return(ctx, inv.WorkspaceID, member); err != nil {
		return uuid.Nil(), err
	}
	_, err = db.Exec(ctx, `update invitations set consumed_at = now() where id = ?`, inv.ID)
	return inv.WorkspaceID, err
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

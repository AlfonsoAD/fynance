// Package twofactor asks for a code from the person's phone after the password.
package twofactor

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
)

const (
	recoveryCodes = 8
	// A setup left open expires, so nobody confirms a secret that someone else saw earlier.
	setupLifetime = 15 * time.Minute
)

type State struct {
	Enabled   bool `json:"enabled"`
	CodesLeft int  `json:"codesLeft"`
}

func Of(ctx context.Context, user int64) (State, error) {
	found, err := db.Select[State](ctx, `select true as enabled, cardinality(recovery_codes) as codes_left
		from two_factor where user_id = ? and confirmed_at is not null`, user)
	if err != nil || len(found) == 0 {
		return State{}, err
	}
	return found[0], nil
}

// Begin creates a new secret, which protects nothing until Confirm.
func Begin(ctx context.Context, user int64) error {
	raw := make([]byte, 20)
	rand.Read(raw)
	_, err := db.Exec(ctx, `insert into two_factor (user_id, secret, created_at) values (?, ?, ?)
		on conflict (user_id) do update set secret = excluded.secret, created_at = excluded.created_at
		where two_factor.confirmed_at is null`, user, crypt.NewEncrypted(encoding.EncodeToString(raw)), date.Now(ctx))
	return err
}

// Pending returns the secret waiting for confirmation, or an empty string.
func Pending(ctx context.Context, user int64) (string, error) {
	return secret(ctx, `confirmed_at is null and created_at > ?`, user, date.Now(ctx).Add(-setupLifetime))
}

func secret(ctx context.Context, condition string, args ...any) (string, error) {
	found, err := db.Select[crypt.Encrypted[string]](ctx, `select secret from two_factor where user_id = ? and `+condition, args...)
	if err != nil || len(found) == 0 {
		return "", err
	}
	return found[0].Value, nil
}

// Confirm turns it on once the phone proves it has the secret. It returns no recovery codes when the code is wrong.
func Confirm(ctx context.Context, user int64, code string) ([]string, error) {
	pending, err := Pending(ctx, user)
	if err != nil || pending == "" {
		return nil, err
	}
	now := date.Now(ctx)
	step, ok := matchingStep(pending, clean(code), now)
	if !ok {
		return nil, nil
	}
	codes, hashes := newRecoveryCodes()
	changed, err := affects(ctx, `update two_factor set confirmed_at = ?, last_step = ?, recovery_codes = ?
		where user_id = ? and confirmed_at is null`, now, step, hashes, user)
	if err != nil || !changed {
		return nil, err
	}
	return codes, nil
}

type Result int

const (
	Rejected Result = iota
	ByPhone
	ByRecoveryCode
)

// Verify spends the code: neither a phone code nor a recovery code works a second time.
func Verify(ctx context.Context, user int64, code string) (Result, error) {
	code = clean(code)
	if len(code) != 6 {
		used, err := affects(ctx, `update two_factor set recovery_codes = array_remove(recovery_codes, ?)
			where user_id = ? and confirmed_at is not null and ? = any(recovery_codes)`, digest(code), user, digest(code))
		if err != nil || !used {
			return Rejected, err
		}
		return ByRecoveryCode, nil
	}
	current, err := secret(ctx, `confirmed_at is not null`, user)
	if err != nil || current == "" {
		return Rejected, err
	}
	step, ok := matchingStep(current, code, date.Now(ctx))
	if !ok {
		return Rejected, nil
	}
	fresh, err := affects(ctx, `update two_factor set last_step = ? where user_id = ? and last_step < ?`, step, user, step)
	if err != nil || !fresh {
		return Rejected, err
	}
	return ByPhone, nil
}

// RenewCodes replaces every recovery code. It returns none when two-factor is off.
func RenewCodes(ctx context.Context, user int64) ([]string, error) {
	codes, hashes := newRecoveryCodes()
	changed, err := affects(ctx, `update two_factor set recovery_codes = ? where user_id = ? and confirmed_at is not null`, hashes, user)
	if err != nil || !changed {
		return nil, err
	}
	return codes, nil
}

func Remove(ctx context.Context, user int64) error {
	_, err := db.Exec(ctx, `delete from two_factor where user_id = ?`, user)
	return err
}

func affects(ctx context.Context, query string, args ...any) (bool, error) {
	result, err := db.Exec(ctx, query, args...)
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	return n > 0, err
}

func newRecoveryCodes() (codes, hashes []string) {
	for range recoveryCodes {
		text := rand.Text()[:12]
		codes = append(codes, text[:4]+"-"+text[4:8]+"-"+text[8:])
		hashes = append(hashes, digest(text))
	}
	return codes, hashes
}

func digest(code string) string {
	sum := sha256.Sum256([]byte(code))
	return hex.EncodeToString(sum[:])
}

func clean(code string) string {
	return strings.ToUpper(strings.NewReplacer(" ", "", "-", "").Replace(code))
}

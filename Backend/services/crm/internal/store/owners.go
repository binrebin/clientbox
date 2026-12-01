package store

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// SessionTTL is how long an owner stays signed in.
const SessionTTL = 12 * time.Hour

// ErrDenied means a wrong sign-in or an unknown or expired session. It does not
// say which, so nothing reveals whether a username exists.
var ErrDenied = errors.New("sign-in refused")

func digest(secret string) []byte {
	sum := sha256.Sum256([]byte(secret))
	return sum[:]
}

// newPassword has 20 characters in four groups, about 99 bits.
func newPassword() (string, error) {
	groups := make([]string, 4)
	for i := range groups {
		g, err := randomCode(5)
		if err != nil {
			return "", err
		}
		groups[i] = g
	}
	return strings.Join(groups, "-"), nil
}

// SetOwnerPassword creates or resets a vendor's owner account and returns the
// new password. The account's sessions end.
func (s *Store) SetOwnerPassword(ctx context.Context, vendor, username string) (string, error) {
	password, err := newPassword()
	if err != nil {
		return "", err
	}
	err = s.inTenant(ctx, vendor, func(tx pgx.Tx) error {
		var id string
		err := tx.QueryRow(ctx, `UPDATE crm.owner_accounts SET password_hash = $3
			WHERE vendor_id = $1 AND username = $2 RETURNING id`, vendor, username, digest(password)).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			// Another vendor's username fails here on the unique index.
			_, err = tx.Exec(ctx, "INSERT INTO crm.owner_accounts (vendor_id, username, password_hash) VALUES ($1, $2, $3)",
				vendor, username, digest(password))
			return err
		}
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, "DELETE FROM crm.owner_sessions WHERE vendor_id = $1 AND account_id = $2", vendor, id)
		return err
	})
	if err != nil {
		return "", err
	}
	return password, nil
}

// RemoveOwner deletes an owner account and its sessions.
func (s *Store) RemoveOwner(ctx context.Context, vendor, username string) error {
	return s.inTenant(ctx, vendor, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, "DELETE FROM crm.owner_accounts WHERE vendor_id = $1 AND username = $2", vendor, username)
		if err == nil && tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		return err
	})
}

// SignIn checks a password and starts a session.
func (s *Store) SignIn(ctx context.Context, username, password string, now time.Time) (token string, expires time.Time, err error) {
	var vendor, account string
	var want []byte
	err = s.Pool.QueryRow(ctx, "SELECT vendor_id, account_id, password_hash FROM crm.owner_login($1)", username).
		Scan(&vendor, &account, &want)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return "", time.Time{}, translate(err)
	}
	// Compared even for an unknown username.
	if subtle.ConstantTimeCompare(digest(password), want) != 1 {
		return "", time.Time{}, ErrDenied
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", time.Time{}, err
	}
	token, expires = base64.RawURLEncoding.EncodeToString(raw), now.Add(SessionTTL)
	err = s.inTenant(ctx, vendor, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, "INSERT INTO crm.owner_sessions (token_hash, vendor_id, account_id, expires_at) VALUES ($1, $2, $3, $4)",
			digest(token), vendor, account, expires)
		return err
	})
	if err != nil {
		return "", time.Time{}, err
	}
	return token, expires, nil
}

// Session returns the vendor a live session belongs to.
func (s *Store) Session(ctx context.Context, token string, now time.Time) (string, error) {
	if token == "" {
		return "", ErrDenied
	}
	var vendor *string
	if err := s.Pool.QueryRow(ctx, "SELECT crm.owner_session($1, $2)", digest(token), now).Scan(&vendor); err != nil {
		return "", translate(err)
	}
	if vendor == nil {
		return "", ErrDenied
	}
	return *vendor, nil
}

// SignOut ends a session.
func (s *Store) SignOut(ctx context.Context, vendor, token string) error {
	return s.inTenant(ctx, vendor, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, "DELETE FROM crm.owner_sessions WHERE vendor_id = $1 AND token_hash = $2", vendor, digest(token))
		return err
	})
}

// DropExpiredSessions removes sessions that have run out.
func (s *Store) DropExpiredSessions(ctx context.Context, now time.Time) error {
	_, err := s.Pool.Exec(ctx, "SELECT crm.drop_expired_sessions($1)", now)
	return translate(err)
}

// Shop is a vendor's own name and branches.
type Shop struct {
	Name     string
	Branches []ShopBranch
}

// ShopBranch names one branch.
type ShopBranch struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Locality string `json:"locality"`
}

// Shop reads the vendor's own details.
func (s *Store) Shop(ctx context.Context, vendor string) (out Shop, err error) {
	err = s.inTenant(ctx, vendor, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, "SELECT name FROM crm.vendors WHERE id = $1", vendor).Scan(&out.Name); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, "SELECT id, name, locality FROM crm.branches WHERE vendor_id = $1 ORDER BY name, id", vendor)
		if err != nil {
			return err
		}
		out.Branches, err = pgx.CollectRows(rows, pgx.RowToStructByPos[ShopBranch])
		return err
	})
	return out, err
}

// Package tenancy runs database work as one vendor. Row-level security policies
// read app.vendor_id; without it, tenant tables show no rows.
package tenancy

import (
	"context"
	"errors"
	"regexp"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrBadVendor means the vendor ID is not a UUID.
var ErrBadVendor = errors.New("tenancy: vendor id must be a UUID")

var uuidRE = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// IsUUID reports whether s is a lowercase canonical UUID.
func IsUUID(s string) bool { return uuidRE.MatchString(s) }

// InTx runs fn in a transaction scoped to vendorID. The setting is local to the
// transaction, so a pooled connection never carries it to the next request.
func InTx(ctx context.Context, pool *pgxpool.Pool, vendorID string, fn func(pgx.Tx) error) error {
	if !IsUUID(vendorID) {
		return ErrBadVendor
	}
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT set_config('app.vendor_id', $1, true)", vendorID); err != nil {
			return err
		}
		return fn(tx)
	})
}

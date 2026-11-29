// Package db holds the Postgres plumbing shared by the Go services.
package db

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// migrationLock serialises migrations across processes sharing a database.
const migrationLock = 0x766372 // "vcr"

// Migrate applies every *.sql file in files that has not run yet, in name order,
// each in its own transaction. component keeps services' histories apart.
func Migrate(ctx context.Context, url, component string, files fs.FS) error {
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		return fmt.Errorf("connect: %w", err)
	}
	defer conn.Close(context.WithoutCancel(ctx))

	if _, err := conn.Exec(ctx, "SELECT pg_advisory_lock($1)", migrationLock); err != nil {
		return err
	}
	// Closing the connection also releases the lock.
	if _, err := conn.Exec(ctx, `CREATE TABLE IF NOT EXISTS public.schema_migrations (
		component text, name text, applied_at timestamptz NOT NULL DEFAULT now(),
		PRIMARY KEY (component, name))`); err != nil {
		return err
	}
	names, err := fs.Glob(files, "*.sql")
	if err != nil {
		return err
	}
	slices.Sort(names)
	for _, name := range names {
		body, err := fs.ReadFile(files, name)
		if err != nil {
			return err
		}
		err = pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
			tag, err := tx.Exec(ctx, `INSERT INTO public.schema_migrations (component, name)
				VALUES ($1, $2) ON CONFLICT DO NOTHING`, component, name)
			if err != nil || tag.RowsAffected() == 0 {
				return err
			}
			_, err = tx.Exec(ctx, string(body))
			return err
		})
		if err != nil {
			return fmt.Errorf("migration %s/%s: %w", component, name, err)
		}
	}
	return nil
}

// EnsureLogin creates a login user in group, for local development and tests. It
// leaves an existing user alone. Cloud deployments create users outside the app.
func EnsureLogin(ctx context.Context, url, user, password, group string) error {
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		return err
	}
	defer conn.Close(context.WithoutCancel(ctx))
	return pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock($1)", migrationLock); err != nil {
			return err
		}
		var exists bool
		if err := tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = $1)", user).Scan(&exists); err != nil || exists {
			return err
		}
		// format() quotes the identifier and the literal safely.
		var stmt string
		if err := tx.QueryRow(ctx, "SELECT format('CREATE ROLE %I LOGIN PASSWORD %L IN ROLE %I', $1::text, $2::text, $3::text)",
			user, password, group).Scan(&stmt); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, stmt)
		return err
	})
}

// ErrPrivileged means the connected user could get round row-level security.
var ErrPrivileged = errors.New("db: user is a superuser, has BYPASSRLS, or owns tables in the schema")

// RequireRestricted fails unless row-level security binds the connected user in
// schema. A service calls it at start, so a wrong connection string cannot
// silently switch tenant isolation off.
func RequireRestricted(ctx context.Context, pool *pgxpool.Pool, schema string) error {
	var privileged bool
	err := pool.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM pg_roles r
		                WHERE (r.rolsuper OR r.rolbypassrls) AND pg_has_role(current_user, r.oid, 'MEMBER'))
		    OR EXISTS (SELECT 1 FROM pg_tables
		                WHERE schemaname = $1 AND pg_has_role(current_user, tableowner, 'MEMBER'))`,
		strings.TrimSpace(schema)).Scan(&privileged)
	if err != nil {
		return err
	}
	if privileged {
		return ErrPrivileged
	}
	return nil
}

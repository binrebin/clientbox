// Package dbtest gives each test its own database on a real Postgres.
package dbtest

import (
	"context"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"net/url"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/voicecrm/voicecrm/libs/go/db"
)

// DB is a fresh migrated database.
type DB struct {
	OwnerURL, AppURL string
	Owner, App       *pgxpool.Pool // App is bound by row-level security
}

// New creates a database, applies files and connects a restricted user in group.
// It skips without TEST_DATABASE_URL, and fails instead when REQUIRE_DB=true so
// that CI cannot pass by skipping.
func New(t *testing.T, component, group string, files fs.FS) DB {
	t.Helper()
	admin := os.Getenv("TEST_DATABASE_URL")
	if admin == "" {
		if os.Getenv("REQUIRE_DB") == "true" {
			t.Fatal("TEST_DATABASE_URL is required")
		}
		t.Skip("set TEST_DATABASE_URL, or run `make test-go`")
	}
	ctx := context.Background()
	name := fmt.Sprintf("t_%d", rand.Uint64())
	exec := func(stmt string) {
		conn, err := pgx.Connect(ctx, admin)
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close(ctx)
		if _, err := conn.Exec(ctx, stmt); err != nil {
			t.Fatal(err)
		}
	}
	exec("CREATE DATABASE " + name)
	t.Cleanup(func() {
		exec("DROP DATABASE " + name + " WITH (FORCE)")
		exec("DROP ROLE IF EXISTS " + name)
	})

	u, err := url.Parse(admin)
	if err != nil {
		t.Fatal(err)
	}
	u.Path = "/" + name
	out := DB{OwnerURL: u.String()}
	if err := db.Migrate(ctx, out.OwnerURL, component, files); err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(ctx, out.OwnerURL, component, files); err != nil {
		t.Fatalf("running migrations twice must be harmless: %v", err)
	}
	if err := db.EnsureLogin(ctx, out.OwnerURL, name, "test-only", group); err != nil {
		t.Fatal(err)
	}
	u.User = url.UserPassword(name, "test-only")
	out.AppURL = u.String()
	for pool, target := range map[**pgxpool.Pool]string{&out.Owner: out.OwnerURL, &out.App: out.AppURL} {
		p, err := pgxpool.New(ctx, target)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(p.Close) // runs before the database is dropped
		*pool = p
	}
	return out
}

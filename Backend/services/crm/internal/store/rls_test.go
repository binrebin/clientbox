package store_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/voicecrm/voicecrm/libs/go/db"
	"github.com/voicecrm/voicecrm/libs/go/dbtest"
	"github.com/voicecrm/voicecrm/libs/go/tenancy"
	"github.com/voicecrm/voicecrm/services/crm/migrations"
)

const (
	vendorA = "aaaaaaaa-0000-0000-0000-000000000001"
	vendorB = "bbbbbbbb-0000-0000-0000-000000000002"
)

// seed puts one row for vendor v in every tenant table. A new table needs a line
// here, or TestEveryTableIsIsolated fails.
func seed(t *testing.T, owner *pgxpool.Pool, v, suffix string) {
	t.Helper()
	branch, customer := v[:35]+"b", v[:35]+"c"
	for _, q := range []struct {
		sql  string
		args []any
	}{
		{"INSERT INTO crm.vendors (id, name, default_lang) VALUES ($1, 'v', 'en')", []any{v}},
		{"INSERT INTO crm.branches (id, vendor_id, name) VALUES ($1, $2, 'b')", []any{branch, v}},
		{"INSERT INTO crm.phone_numbers (did, vendor_id, branch_id) VALUES ($1, $2, $3)", []any{"+9100000000" + suffix, v, branch}},
		{"INSERT INTO crm.staff_numbers (vendor_id, caller_hash) VALUES ($1, 'h')", []any{v}},
		{"INSERT INTO crm.customers (id, vendor_id, caller_hash, phone_enc) VALUES ($1, $2, 'h', '\\x00')", []any{customer, v}},
		{"INSERT INTO crm.tickets (vendor_id, branch_id, customer_id, call_id, kind, number) VALUES ($1, $2, $3, 'c', 'complaint', '4071')", []any{v, branch, customer}},
		{"INSERT INTO crm.faqs (vendor_id, lang, questions, answer) VALUES ($1, 'en', '{q}', 'a')", []any{v}},
		{"INSERT INTO crm.owner_accounts (id, vendor_id, username, password_hash) VALUES ($1, $2, $3, '\\x00')", []any{customer, v, "owner" + suffix}},
		{"INSERT INTO crm.owner_sessions (token_hash, vendor_id, account_id, expires_at) VALUES (decode($3, 'escape'), $2, $1, now())", []any{customer, v, "token" + suffix}},
		{"INSERT INTO crm.ticket_alerts (vendor_id, ticket_id) SELECT vendor_id, id FROM crm.tickets WHERE vendor_id = $1", []any{v}},
	} {
		if _, err := owner.Exec(context.Background(), q.sql, q.args...); err != nil {
			t.Fatalf("%s: %v", q.sql, err)
		}
	}
}

func TestEveryTableIsIsolated(t *testing.T) {
	d, ctx := dbtest.New(t, "crm", "crm_app", migrations.Files), context.Background()
	seed(t, d.Owner, vendorA, "01")
	seed(t, d.Owner, vendorB, "02")

	rows, _ := d.Owner.Query(ctx, `SELECT c.relname FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname = 'crm' AND c.relkind IN ('r', 'p', 'v', 'm', 'f') ORDER BY 1`)
	tables, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil || len(tables) < 7 {
		t.Fatal(tables, err)
	}
	for _, table := range tables {
		t.Run(table, func(t *testing.T) {
			column := "vendor_id"
			if table == "vendors" {
				column = "id"
			}
			var secured bool
			var total int
			if err := d.Owner.QueryRow(ctx, `SELECT relrowsecurity AND relkind IN ('r', 'p') AND
				(SELECT count(*) = 1 FROM pg_policy WHERE polrelid = c.oid)
				FROM pg_class c WHERE oid = ('crm.' || $1)::regclass`, table).Scan(&secured); err != nil || !secured {
				t.Fatalf("%s needs row-level security and exactly one policy (%v)", table, err)
			}
			name := pgx.Identifier{"crm", table}.Sanitize()
			if err := d.Owner.QueryRow(ctx, "SELECT count(*) FROM "+name).Scan(&total); err != nil || total != 2 {
				t.Fatalf("add one seed row per vendor for %s: %d %v", table, total, err)
			}
			var mine, theirs int
			if err := tenancy.InTx(ctx, d.App, vendorA, func(tx pgx.Tx) error {
				return tx.QueryRow(ctx, "SELECT count(*) FILTER (WHERE "+column+" = $1), count(*) FILTER (WHERE "+column+" <> $1) FROM "+name, vendorA).Scan(&mine, &theirs)
			}); err != nil || mine != 1 || theirs != 0 {
				t.Fatalf("vendor A sees own=%d other=%d err=%v", mine, theirs, err)
			}
			var unscoped int
			if err := d.App.QueryRow(ctx, "SELECT count(*) FROM "+name).Scan(&unscoped); err != nil || unscoped != 0 {
				t.Fatalf("without a vendor: %d rows, %v", unscoped, err)
			}
			// Vendor A can neither change nor delete B's row.
			for _, stmt := range []string{"UPDATE " + name + " SET " + column + " = " + column, "DELETE FROM " + name} {
				rollback := errors.New("rollback")
				err := tenancy.InTx(ctx, d.App, vendorA, func(tx pgx.Tx) error {
					tag, err := tx.Exec(ctx, stmt+" WHERE "+column+" = $1", vendorB)
					if err == nil && tag.RowsAffected() != 0 {
						t.Errorf("%s touched %d rows of another vendor", stmt, tag.RowsAffected())
					}
					return rollback
				})
				if !errors.Is(err, rollback) {
					t.Fatal(err)
				}
			}
		})
	}
}

func TestCrossTenantWritesAreRefused(t *testing.T) {
	d, ctx := dbtest.New(t, "crm", "crm_app", migrations.Files), context.Background()
	seed(t, d.Owner, vendorA, "01")
	seed(t, d.Owner, vendorB, "02")
	branchB := vendorB[:35] + "b"
	for name, stmt := range map[string]string{
		"insert as the other vendor": "INSERT INTO crm.faqs (vendor_id, lang, questions, answer) VALUES ('" + vendorB + "', 'en', '{q}', 'x')",
		"move own row to them":       "UPDATE crm.faqs SET vendor_id = '" + vendorB + "'",
		// Foreign keys ignore row security; the (vendor_id, id) pairing must stop this.
		"ticket on their branch": "INSERT INTO crm.tickets (vendor_id, branch_id, call_id, kind, number) VALUES ('" + vendorA + "', '" + branchB + "', 'x', 'complaint', '5150')",
		"route their branch":     "INSERT INTO crm.phone_numbers (did, vendor_id, branch_id) VALUES ('+910000000099', '" + vendorA + "', '" + branchB + "')",
	} {
		err := tenancy.InTx(ctx, d.App, vendorA, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, stmt)
			return err
		})
		if err == nil {
			t.Errorf("%s: was allowed", name)
		}
	}
}

// Functions that run as the owner bypass row security, so each is listed here.
func TestOnlyTheKnownFunctionsCrossTenants(t *testing.T) {
	d, ctx := dbtest.New(t, "crm", "crm_app", migrations.Files), context.Background()
	rows, _ := d.Owner.Query(ctx, `SELECT proname FROM pg_proc WHERE pronamespace = 'crm'::regnamespace AND prosecdef ORDER BY 1`)
	got, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil || !slices.Equal(got, []string{
		"ack_ticket_alerts", "branch_vendor", "drop_expired_sessions", "owner_login", "owner_session",
		"pending_ticket_alerts", "public_shops", "resolve_number", "review_directory",
	}) {
		t.Fatal(got, err)
	}
}

func TestServiceRefusesAPrivilegedConnection(t *testing.T) {
	d, ctx := dbtest.New(t, "crm", "crm_app", migrations.Files), context.Background()
	if err := db.RequireRestricted(ctx, d.App, "crm"); err != nil {
		t.Fatalf("restricted user refused: %v", err)
	}
	if err := db.RequireRestricted(ctx, d.Owner, "crm"); !errors.Is(err, db.ErrPrivileged) {
		t.Fatalf("owner accepted: %v", err)
	}
}

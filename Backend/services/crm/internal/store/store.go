// Package store is the CRM's Postgres access. Every tenant query runs inside
// tenancy.InTx, and row-level security enforces the vendor. Queries still filter
// by vendor_id where it keeps intent clear, but isolation does not rely on it.
package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/voicecrm/voicecrm/libs/go/tenancy"
	"github.com/voicecrm/voicecrm/services/crm/internal/kb"
	"github.com/voicecrm/voicecrm/services/crm/internal/pii"
	"github.com/voicecrm/voicecrm/services/crm/internal/ticketno"
)

// Errors callers can act on.
var (
	ErrNotFound = errors.New("not found")
	ErrExists   = errors.New("already exists")
	ErrConflict = errors.New("this call already has a different ticket of this kind")
	ErrInvalid  = errors.New("invalid reference or value")
)

// Store is the CRM data access.
type Store struct {
	Pool *pgxpool.Pool
	PII  *pii.Box
	// NewNumber is replaceable in tests.
	NewNumber func(length int) (string, error)
}

// New returns a Store.
func New(pool *pgxpool.Pool, box *pii.Box) *Store {
	return &Store{Pool: pool, PII: box, NewNumber: ticketno.New}
}

// translate maps Postgres constraint errors to the package's errors.
func translate(err error) error {
	var pg *pgconn.PgError
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return ErrNotFound
	case errors.As(err, &pg):
		switch pg.Code {
		case "23505": // unique_violation
			return ErrExists
		case "23503", "23514", "42501": // foreign key, check, row security
			return fmt.Errorf("%w: %s", ErrInvalid, pg.ConstraintName)
		}
	}
	return err
}

func (s *Store) inTenant(ctx context.Context, vendor string, fn func(pgx.Tx) error) error {
	return translate(tenancy.InTx(ctx, s.Pool, vendor, fn))
}

// CreateVendor adds a vendor. The transaction is scoped to the new ID, so row
// security admits the insert without any bypass.
func (s *Store) CreateVendor(ctx context.Context, id, name, lang string) error {
	return s.inTenant(ctx, id, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, "INSERT INTO crm.vendors (id, name, default_lang) VALUES ($1, $2, $3)", id, name, lang)
		return err
	})
}

// CreateBranch adds a branch and returns its ID.
func (s *Store) CreateBranch(ctx context.Context, vendor, name, category, address string) (id string, err error) {
	err = s.inTenant(ctx, vendor, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `INSERT INTO crm.branches (vendor_id, name, category, address)
			VALUES ($1, $2, $3, $4) RETURNING id`, vendor, name, category, address).Scan(&id)
	})
	return id, err
}

// AssignNumber routes a platform number (E.164) to a branch.
func (s *Store) AssignNumber(ctx context.Context, vendor, branch, did, provider string) error {
	return s.inTenant(ctx, vendor, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO crm.phone_numbers (did, vendor_id, branch_id, provider)
			VALUES ($1, $2, $3, $4)`, did, vendor, branch, provider)
		return err
	})
}

// AddStaffHash marks a number as the vendor's own. Repeats are harmless.
func (s *Store) AddStaffHash(ctx context.Context, vendor, hash string) error {
	return s.inTenant(ctx, vendor, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO crm.staff_numbers (vendor_id, caller_hash)
			VALUES ($1, $2) ON CONFLICT DO NOTHING`, vendor, hash)
		return err
	})
}

// Route is where an inbound call goes.
type Route struct{ VendorID, BranchID, DefaultLang, DisplayName string }

// ResolveNumber finds the active branch behind a dialled number.
func (s *Store) ResolveNumber(ctx context.Context, did string) (r Route, err error) {
	err = s.Pool.QueryRow(ctx, "SELECT vendor_id, branch_id, default_lang, display_name FROM crm.resolve_number($1)", did).
		Scan(&r.VendorID, &r.BranchID, &r.DefaultLang, &r.DisplayName)
	return r, translate(err)
}

// DirectoryEntry is one branch for the reviews fraud rules.
type DirectoryEntry struct {
	BranchID, VendorID string
	Staff              []string
}

// ReviewDirectory lists every branch with its owner and staff hashes.
func (s *Store) ReviewDirectory(ctx context.Context) ([]DirectoryEntry, error) {
	rows, err := s.Pool.Query(ctx, "SELECT branch_id, vendor_id, staff FROM crm.review_directory() ORDER BY 1")
	if err != nil {
		return nil, translate(err)
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[DirectoryEntry])
}

// CreateFAQ adds an FAQ with its phrasings.
func (s *Store) CreateFAQ(ctx context.Context, vendor, lang string, questions []string, answer string) (id string, err error) {
	err = s.inTenant(ctx, vendor, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `INSERT INTO crm.faqs (vendor_id, lang, questions, answer)
			VALUES ($1, $2, $3, $4) RETURNING id`, vendor, lang, questions, answer).Scan(&id)
	})
	return id, err
}

// FAQs returns a vendor's FAQs in one language.
func (s *Store) FAQs(ctx context.Context, vendor, lang string) (out []kb.Entry, err error) {
	err = s.inTenant(ctx, vendor, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT id, questions, answer FROM crm.faqs
			WHERE vendor_id = $1 AND lang = $2 ORDER BY id`, vendor, lang)
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, pgx.RowToStructByPos[kb.Entry])
		return err
	})
	return out, err
}

// NewTicket is the input of CreateTicket.
type NewTicket struct {
	VendorID, BranchID, CallID, Kind string
	Product, PurchaseDate, Issue     string
	Priority                         bool
	CallerHash, CallerNumber         string // both empty when withheld
}

// numberAttempts tries are made per length before numbers get one digit longer.
const (
	numberAttempts = 8
	maxNumberLen   = ticketno.MinLength + 4
)

// CreateTicket records a ticket and returns its ID and number. Repeating the
// same request returns the first ticket.
func (s *Store) CreateTicket(ctx context.Context, t NewTicket) (id, number string, err error) {
	err = s.inTenant(ctx, t.VendorID, func(tx pgx.Tx) error {
		// One writer per call and kind, so concurrent retries cannot race.
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1, 0))",
			t.VendorID+"/"+t.CallID+"/"+t.Kind); err != nil {
			return err
		}
		var old NewTicket
		err := tx.QueryRow(ctx, `SELECT id, number, branch_id, product, purchase_date, issue, priority
			FROM crm.tickets WHERE vendor_id = $1 AND call_id = $2 AND kind = $3`, t.VendorID, t.CallID, t.Kind).
			Scan(&id, &number, &old.BranchID, &old.Product, &old.PurchaseDate, &old.Issue, &old.Priority)
		if err == nil {
			if old.BranchID != t.BranchID || old.Product != t.Product || old.PurchaseDate != t.PurchaseDate ||
				old.Issue != t.Issue || old.Priority != t.Priority {
				return ErrConflict
			}
			return nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}

		var customer *string
		if t.CallerHash != "" {
			if err := tx.QueryRow(ctx, `INSERT INTO crm.customers (vendor_id, caller_hash, phone_enc)
				VALUES ($1, $2, $3)
				ON CONFLICT (vendor_id, caller_hash) DO UPDATE SET caller_hash = excluded.caller_hash
				RETURNING id`, t.VendorID, t.CallerHash, s.PII.Seal(t.VendorID, t.CallerNumber)).Scan(&customer); err != nil {
				return err
			}
		}
		for length := ticketno.MinLength; length <= maxNumberLen; length++ {
			for range numberAttempts {
				candidate, err := s.NewNumber(length)
				if err != nil {
					return err
				}
				err = tx.QueryRow(ctx, `INSERT INTO crm.tickets (vendor_id, branch_id, customer_id, call_id, kind,
						number, product, purchase_date, issue, priority)
					VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
					ON CONFLICT (vendor_id, number) DO NOTHING RETURNING id`,
					t.VendorID, t.BranchID, customer, t.CallID, t.Kind, candidate,
					t.Product, t.PurchaseDate, t.Issue, t.Priority).Scan(&id)
				if errors.Is(err, pgx.ErrNoRows) {
					continue // number taken
				}
				if err != nil {
					return err
				}
				number = candidate
				_, err = tx.Exec(ctx, "INSERT INTO crm.ticket_alerts (vendor_id, ticket_id) VALUES ($1, $2)", t.VendorID, id)
				return err
			}
		}
		return errors.New("no free ticket number")
	})
	if err != nil {
		return "", "", err
	}
	return id, number, nil
}

// Ticket is a ticket as the vendor sees it: no caller identity.
type Ticket struct {
	ID, Number, BranchID, Kind, Product, PurchaseDate, Issue string
	Priority                                                 bool
	Status                                                   string
	CreatedAt                                                time.Time
}

// maxTickets bounds one listing; paging is not built.
const maxTickets = 200

// Tickets lists a vendor's newest tickets.
func (s *Store) Tickets(ctx context.Context, vendor string) (out []Ticket, err error) {
	err = s.inTenant(ctx, vendor, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT id, number, branch_id, kind, product, purchase_date, issue,
				priority, status, created_at
			FROM crm.tickets WHERE vendor_id = $1 ORDER BY created_at DESC, number LIMIT $2`, vendor, maxTickets)
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, pgx.RowToStructByPos[Ticket])
		return err
	})
	return out, err
}

// SetTicketStatus changes a ticket's status and keeps closed_at in step.
func (s *Store) SetTicketStatus(ctx context.Context, vendor, number, status string) error {
	return s.inTenant(ctx, vendor, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE crm.tickets SET status = $3,
				closed_at = CASE WHEN $3 = 'closed' THEN COALESCE(closed_at, now()) END
			WHERE vendor_id = $1 AND number = $2`, vendor, number, status)
		if err == nil && tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		return err
	})
}

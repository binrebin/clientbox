package store

import (
	"context"
	"crypto/rand"
	"errors"
	"math/big"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// Listing is what the public may see about a branch.
type Listing struct {
	Listed           bool
	Locality, Region string
	Lat, Lng         float64
	Languages        []string
}

// codeAlphabet leaves out characters that are easily misread on a sticker.
const codeAlphabet = "abcdefghjkmnpqrstuvwxyz23456789"

func randomCode(n int) (string, error) {
	out := make([]byte, n)
	for i := range out {
		k, err := rand.Int(rand.Reader, big.NewInt(int64(len(codeAlphabet))))
		if err != nil {
			return "", err
		}
		out[i] = codeAlphabet[k.Int64()]
	}
	return string(out), nil
}

// slugBase keeps ASCII letters and digits. Names in other scripts leave nothing,
// so they become "shop"; the random suffix keeps slugs distinct.
func slugBase(s string) string {
	words := strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9')
	})
	base := strings.Join(words, "-")
	if len(base) > 60 {
		base = strings.Trim(base[:60], "-")
	}
	if base == "" {
		return "shop"
	}
	return base
}

// SetListing saves a branch's public details. The slug and QR code are created
// the first time and then kept.
func (s *Store) SetListing(ctx context.Context, vendor, branch string, l Listing) (slug, qr string, err error) {
	suffix, err := randomCode(5)
	if err != nil {
		return "", "", err
	}
	newQR, err := randomCode(8)
	if err != nil {
		return "", "", err
	}
	if l.Languages == nil {
		l.Languages = []string{}
	}
	err = s.inTenant(ctx, vendor, func(tx pgx.Tx) error {
		var name string
		if err := tx.QueryRow(ctx, "SELECT name FROM crm.branches WHERE vendor_id = $1 AND id = $2",
			vendor, branch).Scan(&name); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `UPDATE crm.branches SET listed = $3, locality = $4, region = $5,
				geo = public.ST_SetSRID(public.ST_MakePoint($6, $7), 4326)::public.geography,
				languages = $8, slug = COALESCE(slug, $9), qr_code = COALESCE(qr_code, $10), updated_at = now()
			WHERE vendor_id = $1 AND id = $2 RETURNING slug, qr_code`,
			vendor, branch, l.Listed, l.Locality, l.Region, l.Lng, l.Lat, l.Languages,
			slugBase(name+" "+l.Locality)+"-"+suffix, newQR).Scan(&slug, &qr)
	})
	if errors.Is(err, ErrExists) {
		return "", "", errors.New("could not create a unique code, retry")
	}
	return slug, qr, err
}

// PublicShop is one listed branch.
type PublicShop struct {
	BranchID, Slug, QRCode, Name, Category, Locality, Region string
	Lat, Lng                                                 float64
	Languages                                                []string
	Phone                                                    string
	UpdatedAt                                                time.Time
}

// PublicShops lists every listed branch of active vendors.
func (s *Store) PublicShops(ctx context.Context) ([]PublicShop, error) {
	rows, err := s.Pool.Query(ctx, "SELECT * FROM crm.public_shops() ORDER BY name, slug")
	if err != nil {
		return nil, translate(err)
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[PublicShop])
}

// TicketAlert is a new ticket waiting to be delivered. It names no caller.
type TicketAlert struct {
	ID                                   int64
	VendorID, BranchID, TicketID, Number string
	Kind, Product                        string
	Urgent                               bool
	CreatedAt                            time.Time
}

// TicketAlerts returns up to limit waiting alerts, oldest first.
func (s *Store) TicketAlerts(ctx context.Context, limit int) ([]TicketAlert, error) {
	rows, err := s.Pool.Query(ctx, "SELECT * FROM crm.pending_ticket_alerts($1)", limit)
	if err != nil {
		return nil, translate(err)
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[TicketAlert])
}

// AckTicketAlerts removes delivered alerts. Unknown IDs are ignored.
func (s *Store) AckTicketAlerts(ctx context.Context, ids []int64) error {
	_, err := s.Pool.Exec(ctx, "SELECT crm.ack_ticket_alerts($1)", ids)
	return translate(err)
}

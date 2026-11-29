// Package numberpool lends phone numbers to shops one call at a time (ADR 0014).
//
//  1. Reserve: a QR tap links the free number that has been free the longest
//     (least recently used) to one shop. The page tells the customer to start
//     the call within DialWithin (30 s); the link is withdrawn at LinkTTL (35 s).
//  2. Route: the first call on a linked number goes to that shop and holds the
//     line. Any other call, or a call on an unlinked number, is rejected with
//     "scan the ClientBox QR code and call".
//  3. End: when the linked call ends the link is withdrawn and the number is
//     free at once. Only the call that holds the line can end it.
//
// Every operation takes the current time as an argument, so tests control it.
package numberpool

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Errors callers can act on.
var (
	ErrPoolFull    = errors.New("numberpool: all numbers are in use")
	ErrRateLimited = errors.New("numberpool: too many reservations, try again shortly")
	ErrNoShop      = errors.New("numberpool: unknown or inactive shop")
)

// Why a call was rejected. The caller hears the same message in every case.
const (
	NotLinked     = "not_linked"     // no live link on this number
	LineBusy      = "line_busy"      // the linked call is in progress
	UnknownNumber = "unknown_number" // not a pool number, or retired
)

// Config holds the timings and limits.
type Config struct {
	DialWithin   time.Duration // what the page tells the customer
	LinkTTL      time.Duration // when an unused link is withdrawn
	MaxCall      time.Duration // a line whose end event is lost frees itself after this
	ClientLimit  int           // reservations per browser key...
	ClientWindow time.Duration // ...within this window
	ShopLimit    int           // reservations per shop...
	ShopWindow   time.Duration // ...within this window
}

// DefaultConfig returns the agreed settings.
func DefaultConfig() Config {
	return Config{
		DialWithin: 30 * time.Second, LinkTTL: 35 * time.Second, MaxCall: 30 * time.Minute,
		ClientLimit: 5, ClientWindow: 10 * time.Minute, ShopLimit: 30, ShopWindow: time.Minute,
	}
}

// Pool is the number pool.
type Pool struct {
	DB     *pgxpool.Pool
	Config Config
}

// Reservation is what the call page shows.
type Reservation struct {
	Number    string
	DialBy    time.Time // shown to the customer
	ExpiresAt time.Time // when the link is actually withdrawn
}

// Route is where a call goes.
type Route struct {
	Matched            bool
	VendorID, BranchID string
	CallID             int64  // pass to End; zero when not matched
	Reason             string // why not matched
}

// AddNumbers puts numbers (E.164) into the pool, or brings retired ones back.
func (p *Pool) AddNumbers(ctx context.Context, numbers []string) error {
	_, err := p.DB.Exec(ctx, `INSERT INTO telephony.pool_numbers (number) SELECT unnest($1::text[])
		ON CONFLICT (number) DO UPDATE SET retired = false`, numbers)
	return err
}

// Retire stops a number being lent again. A call in progress on it is unaffected.
func (p *Pool) Retire(ctx context.Context, number string) error {
	_, err := p.DB.Exec(ctx, "UPDATE telephony.pool_numbers SET retired = true WHERE number = $1", number)
	return err
}

// Reserve links a number to a shop. clientHash identifies the browser, for limits.
func (p *Pool) Reserve(ctx context.Context, branchID, clientHash string, now time.Time) (r Reservation, err error) {
	c := p.Config
	err = pgx.BeginFunc(ctx, p.DB, func(tx pgx.Tx) error {
		var vendor *string
		if err := tx.QueryRow(ctx, "SELECT crm.branch_vendor($1)", branchID).Scan(&vendor); err != nil {
			return err
		}
		if vendor == nil {
			return ErrNoShop
		}
		// One browser's taps are counted one at a time, so parallel taps cannot slip past the limit.
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1, 1))", clientHash); err != nil {
			return err
		}
		var byClient, byShop int
		if err := tx.QueryRow(ctx, `SELECT
				count(*) FILTER (WHERE client_hash = $1 AND created_at > $3),
				count(*) FILTER (WHERE branch_id = $2 AND created_at > $4)
			FROM telephony.reservations
			WHERE (client_hash = $1 AND created_at > $3) OR (branch_id = $2 AND created_at > $4)`,
			clientHash, branchID, now.Add(-c.ClientWindow), now.Add(-c.ShopWindow)).Scan(&byClient, &byShop); err != nil {
			return err
		}
		if byClient >= c.ClientLimit || byShop >= c.ShopLimit {
			return ErrRateLimited
		}
		// Least recently used free number. A withdrawn link or a lost call counts as
		// released when it lapsed. SKIP LOCKED lets parallel taps take different numbers.
		err := tx.QueryRow(ctx, `SELECT number FROM telephony.pool_numbers
			WHERE NOT retired
			  AND (reserved_until IS NULL OR reserved_until <= $1)
			  AND (in_call_until IS NULL OR in_call_until <= $1)
			ORDER BY greatest(last_released_at, coalesce(reserved_until, '-infinity'), coalesce(in_call_until, '-infinity')), number
			LIMIT 1 FOR UPDATE SKIP LOCKED`, now).Scan(&r.Number)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrPoolFull
		} else if err != nil {
			return err
		}
		r.DialBy, r.ExpiresAt = now.Add(c.DialWithin), now.Add(c.LinkTTL)
		var id int64
		if err := tx.QueryRow(ctx, `INSERT INTO telephony.reservations (number, vendor_id, branch_id, client_hash, created_at, expires_at)
			VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`, r.Number, *vendor, branchID, clientHash, now, r.ExpiresAt).Scan(&id); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE telephony.pool_numbers SET reserved_until = $2, reservation_id = $3, in_call_until = NULL
			WHERE number = $1`, r.Number, r.ExpiresAt, id)
		return err
	})
	return r, err
}

// Route decides where a call on a pool number goes. callerHash may be empty
// when the caller ID is withheld; it is only logged.
func (p *Pool) Route(ctx context.Context, number, callerHash string, now time.Time) (r Route, err error) {
	err = pgx.BeginFunc(ctx, p.DB, func(tx pgx.Tx) error {
		// One routing decision per number at a time.
		var reservedUntil, inCallUntil *time.Time
		var reservationID *int64
		err := tx.QueryRow(ctx, `SELECT reserved_until, in_call_until, reservation_id FROM telephony.pool_numbers
			WHERE number = $1 AND NOT retired FOR UPDATE`, number).Scan(&reservedUntil, &inCallUntil, &reservationID)
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			r.Reason = UnknownNumber
		case err != nil:
			return err
		case inCallUntil != nil && inCallUntil.After(now):
			r.Reason = LineBusy
		case reservationID == nil || reservedUntil == nil || !reservedUntil.After(now):
			r.Reason = NotLinked
		}
		if r.Reason != "" {
			_, err := tx.Exec(ctx, "INSERT INTO telephony.unmatched_calls (at, number, caller_hash, reason) VALUES ($1, $2, $3, $4)",
				now, number, callerHash, r.Reason)
			return err
		}
		// The first call uses the link and holds the line until it ends.
		if err := tx.QueryRow(ctx, `UPDATE telephony.reservations SET used_at = $2 WHERE id = $1 AND used_at IS NULL
			RETURNING vendor_id, branch_id`, *reservationID, now).Scan(&r.VendorID, &r.BranchID); err != nil {
			return err
		}
		r.Matched, r.CallID = true, *reservationID
		_, err = tx.Exec(ctx, `UPDATE telephony.pool_numbers SET reserved_until = NULL, in_call_until = $2 WHERE number = $1`,
			number, now.Add(p.Config.MaxCall))
		return err
	})
	return r, err
}

// End withdraws the link when the linked call ends. Ending any other call,
// such as a rejected one, changes nothing.
func (p *Pool) End(ctx context.Context, number string, callID int64, now time.Time) error {
	if callID == 0 {
		return nil
	}
	_, err := p.DB.Exec(ctx, `UPDATE telephony.pool_numbers
		SET in_call_until = NULL, reservation_id = NULL, last_released_at = $3
		WHERE number = $1 AND reservation_id = $2 AND in_call_until IS NOT NULL`, number, callID, now)
	return err
}

// Stats describes the pool at a moment.
type Stats struct{ Total, Free, Reserved, InCall, Retired int }

// Stats counts numbers by state.
func (p *Pool) Stats(ctx context.Context, now time.Time) (s Stats, err error) {
	err = p.DB.QueryRow(ctx, `SELECT count(*),
		count(*) FILTER (WHERE NOT retired AND (reserved_until IS NULL OR reserved_until <= $1) AND (in_call_until IS NULL OR in_call_until <= $1)),
		count(*) FILTER (WHERE NOT retired AND reserved_until > $1),
		count(*) FILTER (WHERE NOT retired AND in_call_until > $1),
		count(*) FILTER (WHERE retired)
		FROM telephony.pool_numbers`, now).Scan(&s.Total, &s.Free, &s.Reserved, &s.InCall, &s.Retired)
	return s, err
}

// Cleanup deletes history older than keep. Withdrawn links need no cleanup:
// Reserve already treats them as free.
func (p *Pool) Cleanup(ctx context.Context, now time.Time, keep time.Duration) error {
	for _, q := range []string{
		"DELETE FROM telephony.reservations WHERE created_at < $1 AND id NOT IN (SELECT reservation_id FROM telephony.pool_numbers WHERE reservation_id IS NOT NULL)",
		"DELETE FROM telephony.unmatched_calls WHERE at < $1",
	} {
		if _, err := p.DB.Exec(ctx, q, now.Add(-keep)); err != nil {
			return err
		}
	}
	return nil
}

package notify

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Item is one message for a shop owner.
type Item struct {
	ID           int64
	DedupeKey    string
	VendorID     string
	BranchID     string
	Kind         string
	Urgent       bool
	Body         string
	DeliverAfter time.Time
	Attempts     int
}

// Store keeps items in Postgres.
type Store struct{ Pool *pgxpool.Pool }

// Add saves an item. A second item with the same dedupe key changes nothing.
func (s *Store) Add(ctx context.Context, it Item, now time.Time) error {
	_, err := s.Pool.Exec(ctx, `INSERT INTO notify.items
			(dedupe_key, vendor_id, branch_id, kind, urgent, body, deliver_after, created_at, visible_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $7) ON CONFLICT (dedupe_key) DO NOTHING`,
		it.DedupeKey, it.VendorID, it.BranchID, it.Kind, it.Urgent, it.Body, it.DeliverAfter, now)
	return err
}

// Has returns which of keys are already stored.
func (s *Store) Has(ctx context.Context, keys []string) (map[string]bool, error) {
	rows, err := s.Pool.Query(ctx, "SELECT dedupe_key FROM notify.items WHERE dedupe_key = ANY ($1)", keys)
	if err != nil {
		return nil, err
	}
	found, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	out := make(map[string]bool, len(found))
	for _, k := range found {
		out[k] = true
	}
	return out, nil
}

// Claim takes the due items, urgent ones first and then the oldest. A claimed
// item is hidden for lease, so another worker cannot send it at the same time;
// if this worker dies, it becomes due again.
func (s *Store) Claim(ctx context.Context, now time.Time, lease time.Duration, limit int) ([]Item, error) {
	rows, err := s.Pool.Query(ctx, `WITH due AS (
			SELECT id, deliver_after FROM notify.items
			 WHERE status = 'pending' AND deliver_after <= $1
			 ORDER BY urgent DESC, created_at, id LIMIT $3 FOR UPDATE SKIP LOCKED
		), claimed AS (
			UPDATE notify.items i SET deliver_after = $2 FROM due WHERE i.id = due.id
			RETURNING i.id, i.dedupe_key, i.vendor_id::text, i.branch_id::text, i.kind, i.urgent, i.body,
			          due.deliver_after, i.attempts, i.created_at
		)
		SELECT id, dedupe_key, vendor_id, branch_id, kind, urgent, body, deliver_after, attempts
		  FROM claimed ORDER BY urgent DESC, created_at, id`, now, now.Add(lease), limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Item])
}

// Sent records a delivery.
func (s *Store) Sent(ctx context.Context, id int64, via string, now time.Time) error {
	_, err := s.Pool.Exec(ctx, `UPDATE notify.items SET status = 'sent', sent_at = $2, sent_via = $3,
		attempts = attempts + 1 WHERE id = $1`, id, now, via)
	return err
}

// Failed records a failed attempt: try again at retryAt, or give up.
func (s *Store) Failed(ctx context.Context, id int64, retryAt time.Time, giveUp bool) error {
	_, err := s.Pool.Exec(ctx, `UPDATE notify.items SET attempts = attempts + 1, deliver_after = $2,
		status = CASE WHEN $3 THEN 'failed' ELSE 'pending' END WHERE id = $1`, id, retryAt, giveUp)
	return err
}

// Entry is an item as its owner sees it.
type Entry struct {
	ID        int64
	BranchID  string
	Kind      string
	Urgent    bool
	Body      string
	VisibleAt time.Time
	Heard     bool
}

// Inbox lists a vendor's items that are due, newest first. An item waiting for
// its delivery time stays hidden, so the inbox cannot get round that timing.
func (s *Store) Inbox(ctx context.Context, vendor string, now time.Time, limit int) ([]Entry, error) {
	rows, err := s.Pool.Query(ctx, `SELECT id, branch_id::text, kind, urgent, body, visible_at, heard_at IS NOT NULL
		FROM notify.items WHERE vendor_id = $1 AND visible_at <= $2 ORDER BY visible_at DESC, id DESC LIMIT $3`,
		vendor, now, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Entry])
}

// MarkHeard records that the owner heard a due item of their own. Repeats keep
// the first time. It reports whether the item exists.
func (s *Store) MarkHeard(ctx context.Context, vendor string, id int64, now time.Time) (bool, error) {
	tag, err := s.Pool.Exec(ctx, `UPDATE notify.items SET heard_at = COALESCE(heard_at, $3)
		WHERE id = $2 AND vendor_id = $1 AND visible_at <= $3`, vendor, id, now)
	return err == nil && tag.RowsAffected() == 1, err
}

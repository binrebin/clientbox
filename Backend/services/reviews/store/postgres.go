package store

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/voicecrm/voicecrm/services/reviews/scoring"
)

// Postgres keeps signals in reviews.signals.
type Postgres struct{ Pool *pgxpool.Pool }

const columns = "call_id, branch_id, caller_hash, at, opinions, call_seconds, had_speech, suspect_number, rating, rating_confidence, rated_by"

func scan(row pgx.CollectableRow) (scoring.Signal, error) {
	var s scoring.Signal
	var opinions []byte
	if err := row.Scan(&s.CallID, &s.BranchID, &s.CallerHash, &s.At, &opinions,
		&s.CallSeconds, &s.HadSpeech, &s.SuspectNumber, &s.Rating, &s.RatingConfidence, &s.RatedBy); err != nil {
		return s, err
	}
	if err := json.Unmarshal(opinions, &s.Opinions); err != nil {
		return s, err
	}
	return canonical(s), nil
}

// Add implements Store.
func (p *Postgres) Add(ctx context.Context, s scoring.Signal) error {
	s = canonical(s)
	opinions, err := json.Marshal(s.Opinions)
	if err != nil {
		return err
	}
	tag, err := p.Pool.Exec(ctx, "INSERT INTO reviews.signals ("+columns+
		") VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11) ON CONFLICT (call_id) DO NOTHING",
		s.CallID, s.BranchID, s.CallerHash, s.At, string(opinions), s.CallSeconds, s.HadSpeech, s.SuspectNumber,
		s.Rating, s.RatingConfidence, s.RatedBy)
	if err != nil || tag.RowsAffected() == 1 {
		return err
	}
	rows, err := p.Pool.Query(ctx, "SELECT "+columns+" FROM reviews.signals WHERE call_id = $1", s.CallID)
	if err != nil {
		return err
	}
	old, err := pgx.CollectExactlyOneRow(rows, scan)
	if err != nil {
		return err
	}
	if !same(old, s) {
		return ErrConflict
	}
	return nil
}

// All implements Store. It loads every signal, which suits a stub only.
func (p *Postgres) All(ctx context.Context) ([]scoring.Signal, error) {
	rows, err := p.Pool.Query(ctx, "SELECT "+columns+" FROM reviews.signals")
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scan)
}

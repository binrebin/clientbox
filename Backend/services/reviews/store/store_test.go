package store

import (
	"context"
	"errors"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/voicecrm/voicecrm/libs/go/db"
	"github.com/voicecrm/voicecrm/libs/go/dbtest"
	"github.com/voicecrm/voicecrm/services/reviews/migrations"
	"github.com/voicecrm/voicecrm/services/reviews/scoring"
)

// contract is what every Store must do.
func contract(t *testing.T, st Store) {
	ctx := context.Background()
	// Nanoseconds and a non-UTC zone must not break replay detection.
	at := time.Date(2026, 3, 1, 12, 0, 0, 123456789, time.FixedZone("IST", 19800))
	s := scoring.Signal{
		CallID: "1", BranchID: "b", CallerHash: "h", At: at, CallSeconds: 60, HadSpeech: true,
		Rating: 4, RatingConfidence: float64(float32(0.9)), RatedBy: "bedrock:model:p1",
		Opinions: []scoring.Opinion{{Kind: scoring.Liked, Aspect: "staff", Intensity: 0.1, Confidence: float64(float32(0.9)), Detail: "நல்ல സേവനം"}},
	}
	var wg sync.WaitGroup
	for range 30 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := st.Add(ctx, s); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	changed := s
	changed.Opinions = []scoring.Opinion{{Kind: scoring.Disliked, Aspect: "staff"}}
	if err := st.Add(ctx, changed); !errors.Is(err, ErrConflict) {
		t.Fatalf("got %v", err)
	}
	all, err := st.All(ctx)
	if err != nil || len(all) != 1 || !reflect.DeepEqual(all[0], canonical(s)) {
		t.Fatalf("got %+v %v", all, err)
	}
	// A call with no opinions, nil or empty, replays cleanly.
	quiet := scoring.Signal{CallID: "2", BranchID: "b", At: at}
	for _, ops := range [][]scoring.Opinion{nil, {}, nil} {
		quiet.Opinions = ops
		if err := st.Add(ctx, quiet); err != nil {
			t.Fatal(err)
		}
	}
}

func TestMemory(t *testing.T) { contract(t, NewMemory()) }

func TestPostgres(t *testing.T) {
	d, ctx := dbtest.New(t, "reviews", "reviews_app", migrations.Files), context.Background()
	contract(t, &Postgres{Pool: d.App})

	// A new connection, as after a restart, sees the same signals.
	fresh, err := pgxpool.New(ctx, d.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	defer fresh.Close()
	if all, err := (&Postgres{Pool: fresh}).All(ctx); err != nil || len(all) != 2 {
		t.Fatal(all, err)
	}
	if _, err := d.App.Exec(ctx, "UPDATE reviews.signals SET opinions = '[]'"); err == nil {
		t.Fatal("the service role must not rewrite recorded calls")
	}
	if err := db.RequireRestricted(ctx, d.App, "reviews"); err != nil {
		t.Fatal(err)
	}
}

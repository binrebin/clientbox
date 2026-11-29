// Package store keeps review signals, in Postgres or, for tests, in memory.
package store

import (
	"context"
	"errors"
	"maps"
	"reflect"
	"slices"
	"sync"
	"time"

	"github.com/voicecrm/voicecrm/services/reviews/scoring"
)

// ErrConflict means a call ID was reused with different content.
var ErrConflict = errors.New("store: call already recorded with different content")

// Store keeps at most one signal per call ID.
type Store interface {
	// Add records s. Replaying an identical signal is a no-op.
	Add(ctx context.Context, s scoring.Signal) error
	// All returns every signal, in no particular order.
	All(ctx context.Context) ([]scoring.Signal, error)
}

// Memory is a concurrency-safe in-process Store. It is lost on restart.
type Memory struct {
	mu     sync.RWMutex
	byCall map[string]scoring.Signal
}

// NewMemory returns an empty store.
func NewMemory() *Memory { return &Memory{byCall: map[string]scoring.Signal{}} }

// Add implements Store.
func (m *Memory) Add(_ context.Context, s scoring.Signal) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	s = canonical(s)
	if old, ok := m.byCall[s.CallID]; ok {
		if !same(old, s) {
			return ErrConflict
		}
		return nil
	}
	m.byCall[s.CallID] = s
	return nil
}

// All implements Store.
func (m *Memory) All(context.Context) ([]scoring.Signal, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return slices.Collect(maps.Values(m.byCall)), nil
}

// canonical makes a signal comparable after any round trip: UTC at the
// microsecond precision Postgres keeps, and no empty-but-present opinion list.
func canonical(s scoring.Signal) scoring.Signal {
	s.At = s.At.UTC().Truncate(time.Microsecond)
	if len(s.Opinions) == 0 {
		s.Opinions = nil
	} else {
		s.Opinions = slices.Clone(s.Opinions)
	}
	return s
}

func same(a, b scoring.Signal) bool { return reflect.DeepEqual(a, b) }

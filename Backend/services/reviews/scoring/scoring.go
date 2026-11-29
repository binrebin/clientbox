// Package scoring turns calls into per-caller votes and branch ratings (PLAN 6.1 to 6.3).
// Everything here is a pure function of its inputs.
package scoring

import (
	"math"
	"slices"
	"strings"
	"time"
)

// Config holds the tunable constants of the rating method.
type Config struct {
	HalfLife             time.Duration // decay between two calls of the same caller
	MinOpinionConfidence float64       // less certain opinions are ignored
	PriorStrength        float64       // C in the Bayesian average
	DefaultPrior         float64       // m when no category mean is available
	MinVotes             int           // callers with an opinion needed to publish
}

// DefaultConfig returns the values in PLAN section 6.
func DefaultConfig() Config {
	return Config{
		HalfLife:             90 * 24 * time.Hour,
		MinOpinionConfidence: 0.6,
		PriorStrength:        10,
		DefaultPrior:         3.5,
		MinVotes:             5,
	}
}

// Kind says what sort of thing the caller said.
type Kind string

// Kinds of opinion.
const (
	Liked      Kind = "liked"
	Disliked   Kind = "disliked"
	Suggestion Kind = "suggestion"
)

// Opinion is one thing a caller said about a shop, extracted from the transcript.
type Opinion struct {
	Kind       Kind    `json:"kind"`
	Aspect     string  `json:"aspect"`
	Intensity  float64 `json:"intensity"`        // 0..1, how strongly it was said
	Confidence float64 `json:"confidence"`       // 0..1, how sure the extractor is
	Detail     string  `json:"detail,omitempty"` // owner-only, must not identify the caller
}

// Signal is what one call says about one branch.
type Signal struct {
	CallID     string    `json:"call_id"`
	BranchID   string    `json:"branch_id"`
	CallerHash string    `json:"caller_hash"` // empty when the caller ID was withheld or lost
	At         time.Time `json:"at"`
	Opinions   []Opinion `json:"opinions,omitempty"`
	// Rating is the model's 1..5 reading of the caller's words; 0 means none.
	Rating           int     `json:"rating,omitempty"`
	RatingConfidence float64 `json:"rating_confidence,omitempty"`
	RatedBy          string  `json:"rated_by,omitempty"` // model and prompt version
	CallSeconds      int     `json:"call_seconds"`
	HadSpeech        bool    `json:"had_speech"`
	// SuspectNumber is set at ingestion, the only place that sees the raw number
	// (sequential SIM series, known VoIP ranges). A hash cannot reveal these.
	SuspectNumber bool `json:"suspect_number,omitempty"`
}

// CallScore returns a call's 1..5 score and weight. The score is the rating a
// model gave the caller's words (ADR 0012); callers are never asked for a
// number. It counts only when the model was confident enough and also reported
// something the caller liked or disliked, so no rating stands without a reason.
// A zero weight means the call does not vote.
func CallScore(s Signal, c Config) (score, weight float64) {
	if s.Rating < 1 || s.Rating > 5 || s.RatingConfidence < c.MinOpinionConfidence {
		return 0, 0
	}
	supported := slices.ContainsFunc(s.Opinions, func(o Opinion) bool {
		return (o.Kind == Liked || o.Kind == Disliked) && o.Confidence >= c.MinOpinionConfidence
	})
	if !supported {
		return 0, 0
	}
	return float64(s.Rating), min(s.RatingConfidence, 1)
}

// Vote is one caller's single vote for one branch.
type Vote struct {
	BranchID   string    `json:"branch_id"`
	CallerHash string    `json:"caller_hash"`
	Value      float64   `json:"value"`
	Strength   float64   `json:"strength"` // the caller's most confident call, 0..1
	Trust      float64   `json:"trust"`    // fraud multiplier, 0..1
	Calls      int       `json:"calls"`
	LastCallAt time.Time `json:"last_call_at"`
}

// NewVote folds one caller's counted calls to one branch into a vote.
//
// Calls are decayed relative to the caller's newest call. This equals decaying
// from "now", because that common factor cancels in the weighted average, and it
// cannot underflow. A vote therefore changes only when a call arrives.
//
// The average also cancels the confidence of a caller with one call, so
// Strength carries it into the branch rating. Without it, a doubtful reading of
// one call would count as much as a certain one.
func NewVote(signals []Signal, c Config) (Vote, bool) {
	counted := make([]Signal, 0, len(signals))
	for _, s := range signals {
		if _, w := CallScore(s, c); w > 0 {
			counted = append(counted, s)
		}
	}
	if len(counted) == 0 {
		return Vote{}, false
	}
	// A fixed order keeps floating-point sums identical however signals arrived.
	slices.SortFunc(counted, func(a, b Signal) int { return strings.Compare(a.CallID, b.CallID) })

	var newest time.Time
	for _, s := range counted {
		if s.At.After(newest) {
			newest = s.At
		}
	}
	v := Vote{BranchID: counted[0].BranchID, CallerHash: counted[0].CallerHash, Trust: 1, Calls: len(counted), LastCallAt: newest}
	var num, den float64
	for _, s := range counted {
		score, weight := CallScore(s, c)
		w := weight * math.Exp2(-float64(newest.Sub(s.At))/float64(c.HalfLife))
		num += w * score
		den += w
		v.Strength = math.Max(v.Strength, weight)
	}
	if den == 0 {
		return Vote{}, false
	}
	v.Value = clamp(num/den, 1, 5)
	return v, true
}

// Rating is the public aggregate of one branch.
type Rating struct {
	Rating       *float64  `json:"rating"`       // nil below MinVotes
	Votes        int       `json:"votes"`        // callers who expressed an opinion
	Distribution [5]uint32 `json:"distribution"` // 1..5 stars
}

// NewRating is the Bayesian average of the votes, each counted with
// trust x strength, pulled toward prior. votes must be in a stable order.
func NewRating(votes []Vote, prior float64, c Config) Rating {
	var r Rating
	var num, den float64
	for _, v := range votes {
		w := clamp(v.Trust, 0, 1) * clamp(v.Strength, 0, 1)
		if w == 0 {
			continue
		}
		num += w * v.Value
		den += w
		r.Votes++
		r.Distribution[int(math.Round(clamp(v.Value, 1, 5)))-1]++
	}
	if r.Votes > 0 && r.Votes >= c.MinVotes {
		value := clamp((c.PriorStrength*clamp(prior, 1, 5)+num)/(c.PriorStrength+den), 1, 5)
		r.Rating = &value
	}
	return r
}

func clamp(x, lo, hi float64) float64 { return math.Min(math.Max(x, lo), hi) }

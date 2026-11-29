package engine

import (
	"fmt"
	"maps"
	"math"
	"math/rand/v2"
	"reflect"
	"testing"
	"time"

	"github.com/voicecrm/voicecrm/services/reviews/fraud"
	"github.com/voicecrm/voicecrm/services/reviews/scoring"
)

const rounds = 300

var t0 = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

func randomSignal(r *rand.Rand, id, caller string) scoring.Signal {
	s := scoring.Signal{
		CallID: id, BranchID: fmt.Sprintf("b%d", r.IntN(3)), CallerHash: caller,
		At:          t0.Add(time.Duration(r.IntN(400*24*60)) * time.Minute),
		CallSeconds: r.IntN(120), HadSpeech: r.IntN(10) > 0, SuspectNumber: r.IntN(20) == 0,
	}
	for range r.IntN(4) {
		s.Opinions = append(s.Opinions, scoring.Opinion{
			Kind:      []scoring.Kind{scoring.Liked, scoring.Disliked, scoring.Suggestion}[r.IntN(3)],
			Aspect:    []string{"staff", "price", "quality"}[r.IntN(3)],
			Intensity: r.Float64(), Confidence: 0.4 + 0.6*r.Float64(),
		})
	}
	if r.IntN(4) > 0 {
		s.Rating, s.RatingConfidence = r.IntN(6), 0.4+0.6*r.Float64()
	}
	return s
}

// opinions returns one certain opinion, liked (top) or disliked.
func opinions(top bool) []scoring.Opinion {
	kind := scoring.Disliked
	if top {
		kind = scoring.Liked
	}
	return []scoring.Opinion{{Kind: kind, Aspect: "staff", Intensity: 1, Confidence: 1}}
}

func randomInput(r *rand.Rand) Input {
	in := Input{Directory: fraud.Directory{
		Staff: map[string]map[string]bool{"b0": {"c0": true}},
		Owner: map[string]string{"b0": "v", "b1": "v", "b2": "v"},
	}}
	for i := range r.IntN(120) {
		in.Signals = append(in.Signals, randomSignal(r, fmt.Sprintf("call%03d", i), fmt.Sprintf("c%d", r.IntN(30))))
	}
	return in
}

func TestRatingStaysInRange(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 1))
	for range rounds {
		in := randomInput(r)
		in.Priors = map[string]float64{"b0": 1, "b1": 5}
		res := Evaluate(in, DefaultConfig())
		for b, rating := range res.Ratings {
			var total uint32
			for _, n := range rating.Distribution {
				total += n
			}
			if (rating.Rating != nil) != (rating.Votes >= 5) {
				t.Fatalf("%s: publication rule broken: %+v", b, rating)
			}
			if int(total) != rating.Votes {
				t.Fatalf("%s: distribution %v does not add to %d", b, rating.Distribution, rating.Votes)
			}
			if v := rating.Rating; v != nil && (math.IsNaN(*v) || *v < 1 || *v > 5) {
				t.Fatalf("%s: rating %v", b, *v)
			}
		}
		for _, v := range res.Votes {
			if v.Value < 1 || v.Value > 5 || v.Trust <= 0 || v.Trust > 1 || v.Strength <= 0 || v.Strength > 1 {
				t.Fatalf("bad vote %+v", v)
			}
		}
	}
}

func TestOrderDoesNotMatter(t *testing.T) {
	r := rand.New(rand.NewPCG(2, 2))
	for range rounds {
		in := randomInput(r)
		want := Evaluate(in, DefaultConfig())
		r.Shuffle(len(in.Signals), func(i, j int) { in.Signals[i], in.Signals[j] = in.Signals[j], in.Signals[i] })
		if got := Evaluate(in, DefaultConfig()); !reflect.DeepEqual(got, want) {
			t.Fatal("result depends on arrival order")
		}
	}
}

func TestExcludedSignalsNeverChangeRatings(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 3))
	for range rounds {
		in := randomInput(r)
		in.Signals = append(in.Signals, scoring.Signal{
			CallID: "anchor", BranchID: "b0", CallerHash: "anchor", At: t0, Opinions: opinions(true), Rating: 3, RatingConfidence: 1, CallSeconds: 60, HadSpeech: true,
		})
		for _, b := range []string{"b1", "b2"} {
			s := in.Signals[len(in.Signals)-1]
			s.CallID, s.BranchID = "anchor"+b, b
			in.Signals = append(in.Signals, s)
		}
		before := Evaluate(in, DefaultConfig())
		var kept []scoring.Signal
		for _, s := range in.Signals {
			if _, excluded := before.Excluded[s.CallID]; !excluded {
				kept = append(kept, s)
			}
		}
		in.Signals = kept
		after := Evaluate(in, DefaultConfig())
		// A branch whose every call was excluded disappears; it had no votes.
		maps.DeleteFunc(before.Ratings, func(b string, v scoring.Rating) bool { _, ok := after.Ratings[b]; return !ok && v.Votes == 0 })
		if !reflect.DeepEqual(before.Ratings, after.Ratings) {
			t.Fatalf("excluded calls changed ratings:\n%+v\n%+v", before.Ratings, after.Ratings)
		}
	}
}

// However many times one number calls, the rating stays within one vote's worth,
// 4/(C+1), of where it would be without that caller.
func TestOneCallerIsWorthAtMostOneVote(t *testing.T) {
	r := rand.New(rand.NewPCG(4, 4))
	c := DefaultConfig()
	c.Scoring.MinVotes = 1
	bound := 4 / (c.Scoring.PriorStrength + 1)
	good := func(id, caller string, top bool) scoring.Signal {
		rating := 1
		if top {
			rating = 5
		}
		return scoring.Signal{CallID: id, BranchID: "b", CallerHash: caller, At: t0, Opinions: opinions(top),
			Rating: rating, RatingConfidence: 1, CallSeconds: 60, HadSpeech: true}
	}
	for range rounds {
		var in Input
		for i := range 1 + r.IntN(40) {
			s := good(fmt.Sprint("base", i), fmt.Sprint("p", i), r.IntN(2) == 0)
			s.At = t0.Add(time.Duration(i) * 24 * time.Hour) // no burst
			in.Signals = append(in.Signals, s)
		}
		without := *Evaluate(in, c).Ratings["b"].Rating
		for i := range 1 + r.IntN(200) {
			s := good(fmt.Sprint("spam", i), "spammer", r.IntN(2) == 0)
			s.At = t0.Add(time.Duration(r.IntN(10000)) * time.Hour)
			in.Signals = append(in.Signals, s)
			res := Evaluate(in, c).Ratings["b"]
			if d := math.Abs(*res.Rating - without); d > bound+1e-9 {
				t.Fatalf("after %d calls the caller moved the rating by %v (bound %v)", i+1, d, bound)
			}
		}
	}
}

package scoring

import (
	"fmt"
	"math"
	"testing"
	"time"
)

var (
	cfg = DefaultConfig()
	t0  = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func like(aspect string, intensity float64) Opinion {
	return Opinion{Kind: Liked, Aspect: aspect, Intensity: intensity, Confidence: 1}
}

func dislike(aspect string, intensity float64) Opinion {
	return Opinion{Kind: Disliked, Aspect: aspect, Intensity: intensity, Confidence: 1}
}

func call(id string, rating int, confidence float64, at time.Time) Signal {
	s := rated(rating, confidence)
	s.CallID, s.At = id, at
	return s
}

// rated is a call the model rated, with one opinion behind the rating.
func rated(rating int, confidence float64) Signal {
	return Signal{Rating: rating, RatingConfidence: confidence, Opinions: []Opinion{like("staff", 1)}}
}

func TestCallScore(t *testing.T) {
	idea := Opinion{Kind: Suggestion, Aspect: "hours", Intensity: 1, Confidence: 1}
	unsure := dislike("price", 1)
	unsure.Confidence = 0.59
	withOpinions := func(ops ...Opinion) Signal {
		s := rated(4, 0.9)
		s.Opinions = ops
		return s
	}
	cases := []struct {
		name          string
		s             Signal
		score, weight float64
	}{
		{"the model's rating is the score", rated(2, 0.9), 2, 0.9},
		{"confidence at the threshold", rated(5, 0.6), 5, 0.6},
		{"unsure rating does not vote", rated(5, 0.59), 0, 0},
		{"no rating", rated(0, 0.9), 0, 0},
		{"out of range", rated(6, 0.9), 0, 0},
		{"rating with no opinion behind it", withOpinions(), 0, 0},
		{"only a suggestion behind it", withOpinions(idea), 0, 0},
		{"only an unsure opinion behind it", withOpinions(unsure), 0, 0},
		{"the rating is used, not recomputed from opinions", withOpinions(dislike("staff", 1)), 4, 0.9},
	}
	for _, c := range cases {
		score, weight := CallScore(c.s, cfg)
		if !near(score, c.score) || !near(weight, c.weight) {
			t.Errorf("%s: got %v %v", c.name, score, weight)
		}
	}
}

// Two calls n half-lives apart: the older one has weight 2^-n.
func TestVoteDecayExactValues(t *testing.T) {
	for _, c := range []struct {
		halfLives int
		want      float64
	}{
		{0, 3},                   // (1 + 5) / 2
		{1, (0.5*1 + 5) / 1.5},   // older weight 1/2
		{2, (0.25*1 + 5) / 1.25}, // older weight 1/4
		{5000, 5},                // no underflow to NaN
	} {
		v, ok := NewVote([]Signal{
			call("a", 1, 1, t0),
			call("b", 5, 1, t0.Add(time.Duration(min(c.halfLives, 1000))*cfg.HalfLife)),
		}, cfg)
		if !ok || !near(v.Value, c.want) {
			t.Errorf("%d half-lives: got %v want %v", c.halfLives, v.Value, c.want)
		}
	}
}

func TestVoteStrengthKeepsDoubtfulVotesLighter(t *testing.T) {
	v, _ := NewVote([]Signal{call("a", 1, 0.7, t0)}, cfg)
	if !near(v.Value, 1) || !near(v.Strength, 0.7) {
		t.Fatalf("got value %v strength %v", v.Value, v.Strength)
	}
	mixed, _ := NewVote([]Signal{call("a", 5, 1, t0), call("b", 1, 0.7, t0)}, cfg)
	if !near(mixed.Value, (5+0.7*1)/1.7) || mixed.Strength != 1 || mixed.Calls != 2 {
		t.Fatalf("got %+v", mixed)
	}
	if _, ok := NewVote([]Signal{{CallID: "a"}}, cfg); ok {
		t.Fatal("a call without a rating must not vote")
	}
}

func votes(n int, value, strength float64) []Vote {
	var out []Vote
	for i := range n {
		out = append(out, Vote{CallerHash: fmt.Sprint(i), Value: value, Strength: strength, Trust: 1})
	}
	return out
}

func TestRating(t *testing.T) {
	if r := NewRating(votes(4, 5, 1), 3.5, cfg); r.Rating != nil || r.Votes != 4 {
		t.Fatalf("4 voters must stay unrated: %+v", r)
	}
	r := NewRating(votes(5, 5, 1), 3.5, cfg)
	if r.Rating == nil || !near(*r.Rating, (10*3.5+25)/15) || r.Distribution != [5]uint32{0, 0, 0, 0, 5} {
		t.Fatalf("got %+v", r)
	}
	// Five doubtful 1-star votes move the score less than five certain ones.
	doubtful := NewRating(votes(5, 1, 0.6), 3.5, cfg)
	if !near(*doubtful.Rating, (35+3)/13.0) {
		t.Fatalf("got %v", *doubtful.Rating)
	}
	zero := votes(9, 5, 1)
	for i := range zero {
		zero[i].Trust = 0
	}
	if z := NewRating(zero, 3.5, cfg); z.Votes != 0 || z.Rating != nil {
		t.Fatalf("zero-weight votes must not count: %+v", z)
	}
	// 2.5 rounds up into the 3-star bucket.
	if h := NewRating(votes(1, 2.5, 1), 3.5, cfg); h.Distribution != [5]uint32{0, 0, 1, 0, 0} {
		t.Fatalf("got %v", h.Distribution)
	}
}

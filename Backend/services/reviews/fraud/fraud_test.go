package fraud

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/voicecrm/voicecrm/services/reviews/scoring"
)

var (
	cfg = DefaultConfig()
	sc  = scoring.DefaultConfig()
	t0  = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
)

func praise(intensity float64) []scoring.Opinion {
	return []scoring.Opinion{{Kind: scoring.Liked, Aspect: "staff", Intensity: intensity, Confidence: 0.9}}
}

func call(branch, caller string, minute int) scoring.Signal {
	return scoring.Signal{
		CallID: fmt.Sprintf("%s-%s-%d", branch, caller, minute), BranchID: branch, CallerHash: caller,
		At: t0.Add(time.Duration(minute) * time.Minute), Opinions: praise(0.5), Rating: 4, RatingConfidence: 0.9,
		CallSeconds: 60, HadSpeech: true,
	}
}

func TestExclude(t *testing.T) {
	d := Directory{Staff: map[string]map[string]bool{"b1": {"boss": true}}}
	cases := []struct {
		name   string
		change func(*scoring.Signal)
		want   string
	}{
		{"good call", func(*scoring.Signal) {}, ""},
		{"withheld caller ID", func(s *scoring.Signal) { s.CallerHash = "" }, ReasonNoCallerID},
		{"staff", func(s *scoring.Signal) { s.CallerHash = "boss" }, ReasonStaff},
		{"staff of another branch only", func(s *scoring.Signal) { s.CallerHash, s.BranchID = "boss", "b2" }, ""},
		{"19 s", func(s *scoring.Signal) { s.CallSeconds = 19 }, ReasonTooShort},
		{"exactly 20 s", func(s *scoring.Signal) { s.CallSeconds = 20 }, ""},
		{"silent", func(s *scoring.Signal) { s.HadSpeech = false }, ReasonNoSpeech},
		{"enquiry with no opinion", func(s *scoring.Signal) { s.Opinions, s.Rating = nil, 0 }, ReasonNoOpinion},
	}
	for _, c := range cases {
		s := call("b1", "a", 0)
		c.change(&s)
		if got := Exclude(s, d, cfg, sc); got != c.want {
			t.Errorf("%s: got %q want %q", c.name, got, c.want)
		}
	}
}

func rules(flags []Flag, k Key) []string {
	var out []string
	for _, f := range flags {
		if f.Key == k {
			out = append(out, f.Rule)
		}
	}
	return out
}

func burst(n, gapMinutes int) []scoring.Signal {
	var out []scoring.Signal
	for i := range n {
		out = append(out, call("b1", fmt.Sprintf("c%02d", i), i*gapMinutes))
	}
	return out
}

func TestRules(t *testing.T) {
	owner := Directory{Owner: map[string]string{"b1": "v", "b2": "v", "b3": "v", "x": "other"}}
	fiveStars := func(branches ...string) []scoring.Signal {
		var out []scoring.Signal
		for i, b := range branches {
			s := call(b, "fan", i*500)
			s.Opinions, s.Rating = praise(1), 5
			out = append(out, s)
		}
		return out
	}
	mild := fiveStars("b1", "b2", "b3")
	for i := range mild {
		mild[i].Rating = 4 // below top praise
	}
	suspect := call("b1", "s", 0)
	suspect.SuspectNumber = true

	// Established callers called another branch earlier, so they are not fresh.
	var established []scoring.Signal
	for _, s := range burst(11, 1) {
		established = append(established, call("elsewhere", s.CallerHash, -1000), s)
	}

	cases := []struct {
		name    string
		signals []scoring.Signal
		key     Key
		want    []string
	}{
		{"burst: 11 new callers in an hour", burst(11, 6), Key{"b1", "c00"}, []string{RuleBurst}},
		{"burst: 10 is allowed", burst(10, 1), Key{"b1", "c00"}, nil},
		{"burst: 11 spread beyond an hour", burst(11, 7), Key{"b1", "c00"}, nil},
		{"burst: established callers are not fresh", established, Key{"b1", "c00"}, nil},
		{"owner: 5 stars on three branches", fiveStars("b1", "b2", "b3"), Key{"b2", "fan"}, []string{RuleOwnerPraise}},
		{"owner: two branches and another owner", fiveStars("b1", "b2", "x"), Key{"b1", "fan"}, nil},
		{"suspect number", []scoring.Signal{suspect}, Key{"b1", "s"}, []string{RuleSuspectNumber}},
		{"ordinary number", []scoring.Signal{call("b1", "s", 0)}, Key{"b1", "s"}, nil},
		{"owner: mild praise is not top praise", mild, Key{"b1", "fan"}, nil},
	}
	for _, c := range cases {
		d := Directory{}
		if c.key.CallerHash == "fan" {
			d = owner
		}
		if got := rules(Assess(c.signals, d, cfg, sc), c.key); !slices.Equal(got, c.want) {
			t.Errorf("%s: got %v want %v", c.name, got, c.want)
		}
	}
}

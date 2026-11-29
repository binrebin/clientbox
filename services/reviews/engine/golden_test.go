package engine

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/voicecrm/voicecrm/services/reviews/fraud"
	"github.com/voicecrm/voicecrm/services/reviews/scoring"
)

var update = flag.Bool("update", false, "rewrite the golden files")

type golden struct {
	Ratings  map[string]scoring.Rating `json:"ratings"`
	Excluded map[string]int            `json:"excluded_by_reason"`
	Flags    map[string]int            `json:"flags_by_rule"`
}

type fixture struct {
	Staff   map[string]map[string]bool `json:"staff"`
	Owner   map[string]string          `json:"owner"`
	Signals []scoring.Signal           `json:"signals"`
}

// randomOpinions returns what one caller said: at least one like or dislike,
// sometimes a second one or a suggestion.
func randomOpinions(r *rand.Rand) []scoring.Opinion {
	one := func(kind scoring.Kind) scoring.Opinion {
		return scoring.Opinion{
			Kind: kind, Aspect: []string{"staff", "price", "quality", "timeliness"}[r.IntN(4)],
			Intensity: float64(3+r.IntN(8)) / 10, Confidence: float64(6+r.IntN(5)) / 10,
		}
	}
	either := []scoring.Kind{scoring.Liked, scoring.Disliked}
	out := []scoring.Opinion{one(either[r.IntN(2)])}
	if r.IntN(3) == 0 {
		out = append(out, one(either[r.IntN(2)]))
	}
	if r.IntN(4) == 0 {
		out = append(out, one(scoring.Suggestion))
	}
	return out
}

// makeFixture builds 200 calls that hit every rule. It runs only with -update.
func makeFixture() fixture {
	r := rand.New(rand.NewPCG(200, 7))
	f := fixture{
		Staff: map[string]map[string]bool{"kochi": {"staff": true}},
		Owner: map[string]string{"kochi": "v1", "aluva": "v1", "thrissur": "v1", "chennai": "v2", "quiet": "v3"},
	}
	add := func(branch, caller string, at time.Duration, edit func(*scoring.Signal)) {
		s := scoring.Signal{
			CallID: fmt.Sprintf("call%03d", len(f.Signals)), BranchID: branch, CallerHash: caller,
			At: t0.Add(at), Opinions: randomOpinions(r), CallSeconds: 30 + r.IntN(200), HadSpeech: true,
			Rating: 1 + r.IntN(5), RatingConfidence: []float64{0.7, 0.9}[r.IntN(2)], RatedBy: "fixture",
		}
		if edit != nil {
			edit(&s)
		}
		f.Signals = append(f.Signals, s)
	}
	day := 24 * time.Hour
	add("kochi", "staff", day, nil)
	add("kochi", "", 2*day, nil)
	add("kochi", "short", 3*day, func(s *scoring.Signal) { s.CallSeconds = 5 })
	add("kochi", "mute", 4*day, func(s *scoring.Signal) { s.HadSpeech = false })
	add("kochi", "blank", 5*day, func(s *scoring.Signal) { s.Opinions, s.Rating = nil, 0 })
	add("chennai", "voip", 6*day, func(s *scoring.Signal) { s.SuspectNumber = true })
	top := func(s *scoring.Signal) {
		s.Rating, s.RatingConfidence = 5, 0.9
		s.Opinions = []scoring.Opinion{{Kind: scoring.Liked, Aspect: "staff", Intensity: 1, Confidence: 0.9}}
	}
	for i, b := range []string{"kochi", "aluva", "thrissur"} {
		add(b, "fan", time.Duration(10+i)*day, top)
	}
	for i := range 12 {
		add("aluva", fmt.Sprint("wave", i), 50*day+time.Duration(i)*time.Minute, top)
	}
	for i := range 3 {
		add("quiet", fmt.Sprint("q", i), time.Duration(i)*day, nil)
	}
	branches := []string{"kochi", "aluva", "thrissur", "chennai"}
	for len(f.Signals) < 200 {
		n := len(f.Signals)
		add(branches[r.IntN(4)], fmt.Sprint("p", r.IntN(90)), time.Duration(100+2*n)*day, nil)
	}
	return f
}

func writeJSON(t *testing.T, path string, v any) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(b, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readJSON(t *testing.T, path string, v any) {
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		t.Fatal(err)
	}
}

func TestGolden(t *testing.T) {
	const input, output = "testdata/calls.json", "testdata/branch_ratings.json"
	if *update {
		writeJSON(t, input, makeFixture())
	}
	var f fixture
	readJSON(t, input, &f)
	if len(f.Signals) != 200 {
		t.Fatalf("fixture has %d calls", len(f.Signals))
	}
	res := Evaluate(Input{Signals: f.Signals, Directory: fraud.Directory{Staff: f.Staff, Owner: f.Owner}}, DefaultConfig())
	got := golden{Ratings: res.Ratings, Excluded: map[string]int{}, Flags: map[string]int{}}
	for _, reason := range res.Excluded {
		got.Excluded[reason]++
	}
	for _, fl := range res.Flags {
		got.Flags[fl.Rule]++
	}
	if *update {
		writeJSON(t, output, got)
	}
	var want golden
	readJSON(t, output, &want)

	if len(got.Excluded) != 5 || len(got.Flags) != 3 {
		t.Fatalf("fixture must exercise every rule: %v %v", got.Excluded, got.Flags)
	}
	if fmt.Sprint(got.Excluded, got.Flags) != fmt.Sprint(want.Excluded, want.Flags) {
		t.Fatalf("rule counts changed: %v %v", got.Excluded, got.Flags)
	}
	if len(got.Ratings) != len(want.Ratings) {
		t.Fatalf("branches changed: %v", got.Ratings)
	}
	for b, w := range want.Ratings {
		g := got.Ratings[b]
		same := (g.Rating == nil) == (w.Rating == nil) && (g.Rating == nil || math.Abs(*g.Rating-*w.Rating) < 1e-9)
		if !same || g.Votes != w.Votes || !slices.Equal(g.Distribution[:], w.Distribution[:]) {
			t.Errorf("%s: got %+v want %+v", b, g, w)
		}
	}
}

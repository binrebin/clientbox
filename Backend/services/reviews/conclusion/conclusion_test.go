package conclusion

import (
	"fmt"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/voicecrm/voicecrm/services/reviews/fraud"
	"github.com/voicecrm/voicecrm/services/reviews/scoring"
)

var (
	sc = scoring.DefaultConfig()
	at = time.Date(2026, 3, 10, 6, 0, 0, 0, time.UTC) // 11:30 IST
)

func op(kind scoring.Kind, aspect, detail string, intensity float64) scoring.Opinion {
	return scoring.Opinion{Kind: kind, Aspect: aspect, Detail: detail, Intensity: intensity, Confidence: 0.9}
}

func call(id, caller string, when time.Time, ops ...scoring.Opinion) scoring.Signal {
	return scoring.Signal{CallID: id, BranchID: "b", CallerHash: caller, At: when, Opinions: ops, HadSpeech: true, CallSeconds: 60}
}

func TestCallSaysDislikesThenSuggestionsThenLikes(t *testing.T) {
	unsure := op(scoring.Disliked, "price", "too costly", 1)
	unsure.Confidence = 0.3
	s := call("1", "hash-abc", at,
		op(scoring.Liked, "staff", "friendly staff.", 0.8),
		op(scoring.Suggestion, "hours", "open earlier", 0.5),
		op(scoring.Disliked, "timeliness", "repair was late", 0.9),
		op(scoring.Disliked, "cleanliness", "", 0.4),
		unsure)
	want := "Customer feedback. Not liked: repair was late, cleanliness. Suggested: open earlier. Liked: friendly staff."
	if got := Call(s, fraud.Directory{}, sc); got != want {
		t.Fatalf("got %q", got)
	}
}

func TestCallIsShortAndKeepsEveryKind(t *testing.T) {
	var ops []scoring.Opinion
	for i := range 20 {
		ops = append(ops, op(scoring.Disliked, "quality", fmt.Sprintf("problem number %c with the product", 'a'+i), 1))
	}
	ops = append(ops, op(scoring.Suggestion, "hours", "open earlier", 0.1), op(scoring.Liked, "staff", "kind staff", 0.1))
	got := Call(call("1", "x", at, ops...), fraud.Directory{}, sc)
	if utf8.RuneCountInString(got) > MaxChars {
		t.Fatalf("%d chars: %q", utf8.RuneCountInString(got), got)
	}
	for _, part := range []string{"Not liked: problem number", "Suggested: open earlier.", "Liked: kind staff."} {
		if !strings.Contains(got, part) {
			t.Errorf("missing %q in %q", part, got)
		}
	}
}

func TestCallStaysSilent(t *testing.T) {
	good := op(scoring.Liked, "staff", "", 1)
	staff := fraud.Directory{Staff: map[string]map[string]bool{"b": {"boss": true}}}
	silent := call("1", "x", at, good)
	silent.HadSpeech = false
	for name, s := range map[string]scoring.Signal{
		"no opinions": call("1", "x", at), "staff": call("1", "boss", at, good), "no speech": silent,
	} {
		if got := Call(s, staff, sc); got != "" {
			t.Errorf("%s: %q", name, got)
		}
	}
}

func TestDailyCountsEachCallerOnceAndStaysAnonymous(t *testing.T) {
	late := op(scoring.Disliked, "timeliness", "Suresh says repair was late", 1)
	nice := op(scoring.Liked, "staff", "", 1)
	signals := []scoring.Signal{
		call("1", "hash-a", at, late),
		call("2", "hash-a", at, late), // same caller again
		call("3", "hash-b", at, late, nice),
		call("4", "", at, nice),
		call("5", "", at, nice),
		call("6", "hash-c", at.AddDate(0, 0, -1), late),
		// 19:00 UTC is already the next day in India.
		call("7", "hash-d", time.Date(2026, 3, 10, 19, 0, 0, 0, time.UTC), late),
	}
	other := call("8", "hash-e", at, late)
	other.BranchID = "other"
	got := Daily(append(signals, other), "b", at, fraud.Directory{}, sc)
	if got.Calls != 5 {
		t.Fatalf("calls %d", got.Calls)
	}
	want := "Feedback calls on 10 Mar: 5. Not liked: timeliness 2. Liked: staff 3."
	if got.Spoken != want {
		t.Fatalf("got %q", got.Spoken)
	}
	// Free text never reaches the digest.
	if text := fmt.Sprintf("%+v", got); strings.Contains(text, "hash-") || strings.Contains(text, "Suresh") {
		t.Fatalf("digest leaks: %s", text)
	}
	if empty := Daily(nil, "b", at, fraud.Directory{}, sc); empty.Spoken != "" {
		t.Fatalf("got %q", empty.Spoken)
	}
}

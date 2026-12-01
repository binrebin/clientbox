// Package conclusion tells the shop owner what callers liked, disliked and
// suggested. It is anonymous: no function here receives a caller's name or
// number, and the caller hash is used only to count each caller once.
//
// The wording is an English template. The vendor's language and speech come with
// the LLM and TTS stubs; delivery and quiet hours belong to the notifier.
package conclusion

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/voicecrm/voicecrm/services/reviews/fraud"
	"github.com/voicecrm/voicecrm/services/reviews/scoring"
)

// MaxChars keeps speech within about 15 seconds at 14 characters per second, a
// rough rate to be replaced by measured TTS durations.
const MaxChars = 15 * 14

// IST is India time, which has no daylight saving.
var IST = time.FixedZone("IST", 5*3600+1800)

// The owner hears problems first, then ideas, then praise.
var order = []scoring.Kind{scoring.Disliked, scoring.Suggestion, scoring.Liked}

var heading = map[scoring.Kind]string{
	scoring.Disliked: "Not liked", scoring.Suggestion: "Suggested", scoring.Liked: "Liked",
}

// usable keeps opinions the extractor was reasonably sure of.
func usable(o scoring.Opinion, c scoring.Config) bool {
	_, known := heading[o.Kind]
	return known && o.Confidence >= c.MinOpinionConfidence
}

// speak builds at most MaxChars of speech. It takes one phrase per kind in turn,
// so a long list of one kind cannot push out the others, and never cuts a phrase.
func speak(title string, phrases map[scoring.Kind][]string) string {
	chosen := map[scoring.Kind][]string{}
	render := func() string {
		parts := []string{title}
		for _, k := range order {
			if len(chosen[k]) > 0 {
				parts = append(parts, heading[k]+": "+strings.Join(chosen[k], ", ")+".")
			}
		}
		return strings.Join(parts, " ")
	}
	for i, more := 0, true; more; i++ {
		more = false
		for _, k := range order {
			if i >= len(phrases[k]) {
				continue
			}
			more = true
			chosen[k] = append(chosen[k], phrases[k][i])
			if utf8.RuneCountInString(render()) > MaxChars {
				chosen[k] = chosen[k][:len(chosen[k])-1]
			}
		}
	}
	if len(chosen) == 0 {
		return ""
	}
	for _, list := range chosen {
		if len(list) > 0 {
			return render()
		}
	}
	return ""
}

// Call is the conclusion of one call, or "" when there is nothing to tell. It
// includes suggestions and calls that do not count toward the rating, except
// calls from staff.
func Call(s scoring.Signal, d fraud.Directory, c scoring.Config) string {
	if !s.HadSpeech || d.Staff[s.BranchID][s.CallerHash] {
		return ""
	}
	opinions := slices.Clone(s.Opinions)
	slices.SortStableFunc(opinions, func(a, b scoring.Opinion) int { return cmp.Compare(b.Intensity, a.Intensity) })
	phrases := map[scoring.Kind][]string{}
	for _, o := range opinions {
		if !usable(o, c) {
			continue
		}
		text := strings.TrimRight(strings.TrimSpace(o.Detail), ".")
		if text == "" {
			text = o.Aspect
		}
		if !slices.Contains(phrases[o.Kind], text) {
			phrases[o.Kind] = append(phrases[o.Kind], text)
		}
	}
	return speak("Customer feedback.", phrases)
}

// Item counts the callers who said one kind of thing about one aspect.
type Item struct {
	Kind    scoring.Kind
	Aspect  string
	Callers int
}

// Digest is one day's combined conclusion.
type Digest struct {
	Callers int // distinct callers with feedback
	Calls   int // calls with feedback
	Items   []Item
	Spoken  string
}

// Daily combines a branch's calls on one day in India. Each caller counts once
// per kind and aspect. Free-text details are left out of the digest.
func Daily(signals []scoring.Signal, branch string, day time.Time, d fraud.Directory, c scoring.Config) Digest {
	want := day.In(IST).Format(time.DateOnly)
	type key struct {
		kind   scoring.Kind
		aspect string
	}
	who := map[key]map[string]bool{}
	all := map[string]bool{}
	var out Digest
	for _, s := range signals {
		if s.BranchID != branch || s.At.In(IST).Format(time.DateOnly) != want || Call(s, d, c) == "" {
			continue
		}
		out.Calls++
		caller := s.CallerHash
		if caller == "" { // withheld numbers cannot be matched to each other
			caller = "call:" + s.CallID
		}
		all[caller] = true
		for _, o := range s.Opinions {
			if !usable(o, c) {
				continue
			}
			k := key{o.Kind, o.Aspect}
			if who[k] == nil {
				who[k] = map[string]bool{}
			}
			who[k][caller] = true
		}
	}
	out.Callers = len(all)
	for k, callers := range who {
		out.Items = append(out.Items, Item{k.kind, k.aspect, len(callers)})
	}
	slices.SortFunc(out.Items, func(a, b Item) int {
		return cmp.Or(
			cmp.Compare(slices.Index(order, a.Kind), slices.Index(order, b.Kind)),
			cmp.Compare(b.Callers, a.Callers),
			cmp.Compare(a.Aspect, b.Aspect))
	})
	phrases := map[scoring.Kind][]string{}
	for _, it := range out.Items {
		phrases[it.Kind] = append(phrases[it.Kind], fmt.Sprintf("%s %d", it.Aspect, it.Callers))
	}
	if out.Calls > 0 {
		out.Spoken = speak(fmt.Sprintf("Feedback calls on %s: %d.", day.In(IST).Format("2 Jan"), out.Calls), phrases)
	}
	return out
}

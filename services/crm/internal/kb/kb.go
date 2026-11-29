// Package kb answers enquiries from a vendor's FAQ. It prefers "I don't know"
// to a near match: the answer for a grinder must never be given for a mixer, so
// fuzzy similarity is not used.
//
// A match needs the question's meaningful words to equal those of one stored
// phrasing. Vendors add phrasings to widen coverage; semantic matching, with its
// own safety evaluation, can come with the real models.
package kb

import (
	"slices"
	"strings"
	"unicode"
)

// filler words carry no meaning that could change an answer. Question words,
// negations, numbers and product words must never be added here. Only English
// has a list so far; other languages must match every word.
var filler = map[string]bool{
	"a": true, "an": true, "the": true, "is": true, "are": true, "do": true, "does": true,
	"you": true, "your": true, "please": true, "tell": true, "me": true, "of": true, "sir": true,
}

// Words returns the sorted, unique meaningful words of text. Combining marks are
// kept, so Indian scripts are not split at their vowel signs.
func Words(text string) []string {
	fields := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		// Zero-width joiners occur inside Indic words.
		return !(unicode.IsLetter(r) || unicode.IsMark(r) || unicode.IsDigit(r) || r == '‌' || r == '‍')
	})
	out := fields[:0]
	for _, w := range fields {
		if !filler[w] {
			out = append(out, w)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// Entry is one FAQ.
type Entry struct {
	ID        string
	Questions []string
	Answer    string
}

// Find returns the entry matching question. It returns false when nothing
// matches, or when entries with different answers both do.
func Find(question string, entries []Entry) (Entry, bool) {
	asked := Words(question)
	if len(asked) == 0 {
		return Entry{}, false
	}
	var found Entry
	ok := false
	for _, e := range entries {
		if !slices.ContainsFunc(e.Questions, func(q string) bool { return slices.Equal(Words(q), asked) }) {
			continue
		}
		if ok && e.Answer != found.Answer {
			return Entry{}, false // contradictory FAQs: ask the owner
		}
		found, ok = e, true
	}
	return found, ok
}

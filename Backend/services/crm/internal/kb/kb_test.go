package kb

import (
	"slices"
	"testing"
)

func TestWords(t *testing.T) {
	got := Words("Do you have the 500W Mixer, please? mixer!")
	if !slices.Equal(got, []string{"500w", "have", "mixer"}) {
		t.Fatal(got)
	}
	// Vowel signs and viramas stay inside their words.
	for text, want := range map[string]int{"दुकान कब खुलती है?": 4, "கடை எப்போது திறக்கும்?": 3, "കട എപ്പോൾ തുറക്കും?": 3} {
		if got := Words(text); len(got) != want {
			t.Errorf("%q: %v", text, got)
		}
	}
}

func TestFind(t *testing.T) {
	faqs := []Entry{
		{"price", []string{"What is the price of a mixer?", "How much is a mixer?"}, "2500"},
		{"sunday", []string{"Are you open on Sunday?"}, "Yes"},
	}
	for q, want := range map[string]string{
		"how much is the mixer":                "price",
		"What is the price of your mixer sir?": "price",
		"Do you open on Sunday":                "sunday", // "do", "are" and "you" are filler
		"Are you open on Monday?":              "",
		"Are you not open on Sunday?":          "",
		"How much is a mixer grinder?":         "",
		"How much is it?":                      "",
		"mixer":                                "",
		"":                                     "",
	} {
		got, ok := Find(q, faqs)
		if ok != (want != "") || got.ID != want {
			t.Errorf("%q: got %q %v", q, got.ID, ok)
		}
	}
	clash := []Entry{{"1", []string{"mixer price"}, "2500"}, {"2", []string{"price mixer"}, "2700"}}
	if _, ok := Find("mixer price", clash); ok {
		t.Fatal("contradictory FAQs must not be answered")
	}
	same := []Entry{{"1", []string{"mixer price"}, "2500"}, {"2", []string{"price mixer"}, "2500"}}
	if _, ok := Find("mixer price", same); !ok {
		t.Fatal("agreeing duplicates are answerable")
	}
}

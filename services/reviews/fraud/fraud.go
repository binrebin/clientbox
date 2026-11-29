// Package fraud holds the genuineness rules of PLAN 6.4. Rules are recomputed
// from the full set of signals, so results never depend on arrival order and a
// newly registered staff number also removes that number's earlier calls.
package fraud

import (
	"cmp"
	"slices"
	"time"

	"github.com/voicecrm/voicecrm/services/reviews/scoring"
)

// Exclusion reasons: the call never counts.
const (
	ReasonNoCallerID = "no_caller_id"
	ReasonStaff      = "staff_number"
	ReasonTooShort   = "call_too_short"
	ReasonNoSpeech   = "no_speech"
	ReasonNoOpinion  = "no_opinion" // e.g. a plain price or timing enquiry
)

// Penalty rules: the vote counts with less trust and goes to the review queue.
const (
	RuleBurst         = "burst_of_new_callers"
	RuleOwnerPraise   = "top_praise_across_one_owner"
	RuleSuspectNumber = "suspect_number"
)

// Config holds rule thresholds. The multipliers are starting guesses to be tuned
// on pilot data; PLAN only says that trust goes down.
type Config struct {
	MinCallSeconds int
	BurstWindow    time.Duration
	BurstMax       int     // new callers allowed per branch within the window
	OwnerBranches  int     // same-owner branches given top praise that trigger the rule
	TopScore       float64 // a call scoring at least this is top praise

	BurstTrust, OwnerTrust, SuspectTrust float64
}

// DefaultConfig returns the starting thresholds.
func DefaultConfig() Config {
	return Config{
		MinCallSeconds: 20, BurstWindow: time.Hour, BurstMax: 10,
		OwnerBranches: 3, TopScore: 4.5,
		BurstTrust: 0.3, OwnerTrust: 0.5, SuspectTrust: 0.5,
	}
}

// Directory is the tenant knowledge the rules need.
type Directory struct {
	Staff map[string]map[string]bool // branch -> staff or owner caller hashes
	Owner map[string]string          // branch -> vendor
}

// Exclude returns why a call must not count, or "".
func Exclude(s scoring.Signal, d Directory, c Config, sc scoring.Config) string {
	switch {
	case s.CallerHash == "":
		return ReasonNoCallerID
	case d.Staff[s.BranchID][s.CallerHash]:
		return ReasonStaff
	case s.CallSeconds < c.MinCallSeconds:
		return ReasonTooShort
	case !s.HadSpeech:
		return ReasonNoSpeech
	}
	if _, w := scoring.CallScore(s, sc); w <= 0 {
		return ReasonNoOpinion
	}
	return ""
}

// Key identifies one vote.
type Key struct{ BranchID, CallerHash string }

// Flag is one rule hit, kept so moderation can be audited.
type Flag struct {
	Key
	Rule  string
	Trust float64 // multiplier applied by this rule
}

// Assess applies the penalty rules to signals that were not excluded.
// Each rule applies at most once to a vote. Flags are returned sorted.
func Assess(counted []scoring.Signal, d Directory, c Config, sc scoring.Config) []Flag {
	hits := map[Key]map[string]float64{}
	hit := func(k Key, rule string, trust float64) {
		if hits[k] == nil {
			hits[k] = map[string]float64{}
		}
		hits[k][rule] = trust
	}

	firstSeen := map[string]time.Time{} // caller -> first counted call anywhere
	firstVote := map[Key]time.Time{}
	praise := map[[2]string]map[string]bool{} // {caller, owner} -> branches
	for _, s := range counted {
		k := Key{s.BranchID, s.CallerHash}
		if t, ok := firstSeen[s.CallerHash]; !ok || s.At.Before(t) {
			firstSeen[s.CallerHash] = s.At
		}
		if t, ok := firstVote[k]; !ok || s.At.Before(t) {
			firstVote[k] = s.At
		}
		if s.SuspectNumber {
			hit(k, RuleSuspectNumber, c.SuspectTrust)
		}
		score, _ := scoring.CallScore(s, sc)
		if owner := d.Owner[s.BranchID]; owner != "" && score >= c.TopScore {
			o := [2]string{s.CallerHash, owner}
			if praise[o] == nil {
				praise[o] = map[string]bool{}
			}
			praise[o][s.BranchID] = true
		}
	}

	for o, branches := range praise {
		if len(branches) >= c.OwnerBranches {
			for b := range branches {
				hit(Key{b, o[0]}, RuleOwnerPraise, c.OwnerTrust)
			}
		}
	}

	// Burst: "fresh" means the caller's first call anywhere is this branch vote.
	type arrival struct {
		k  Key
		at time.Time
	}
	fresh := map[string][]arrival{}
	for k, at := range firstVote {
		if at.Equal(firstSeen[k.CallerHash]) {
			fresh[k.BranchID] = append(fresh[k.BranchID], arrival{k, at})
		}
	}
	for _, list := range fresh {
		slices.SortFunc(list, func(a, b arrival) int {
			return cmp.Or(a.at.Compare(b.at), cmp.Compare(a.k.CallerHash, b.k.CallerHash))
		})
		start := 0
		for end := range list {
			for list[end].at.Sub(list[start].at) > c.BurstWindow {
				start++
			}
			if end-start+1 > c.BurstMax {
				for _, a := range list[start : end+1] {
					hit(a.k, RuleBurst, c.BurstTrust)
				}
			}
		}
	}

	var flags []Flag
	for k, rules := range hits {
		for rule, trust := range rules {
			flags = append(flags, Flag{k, rule, trust})
		}
	}
	slices.SortFunc(flags, func(a, b Flag) int {
		return cmp.Or(cmp.Compare(a.BranchID, b.BranchID), cmp.Compare(a.CallerHash, b.CallerHash), cmp.Compare(a.Rule, b.Rule))
	})
	return flags
}

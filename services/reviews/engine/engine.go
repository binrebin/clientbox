// Package engine combines the fraud rules and scoring into branch ratings.
package engine

import (
	"cmp"
	"slices"

	"github.com/voicecrm/voicecrm/services/reviews/fraud"
	"github.com/voicecrm/voicecrm/services/reviews/scoring"
)

// Config groups the scoring and fraud settings.
type Config struct {
	Scoring scoring.Config
	Fraud   fraud.Config
}

// DefaultConfig returns the PLAN defaults.
func DefaultConfig() Config {
	return Config{scoring.DefaultConfig(), fraud.DefaultConfig()}
}

// Input is everything a rating depends on. There is deliberately no clock.
type Input struct {
	Signals   []scoring.Signal // unique by CallID
	Directory fraud.Directory
	Priors    map[string]float64 // branch -> category mean; missing uses DefaultPrior
}

// Result is the full evaluation.
type Result struct {
	Ratings  map[string]scoring.Rating // every branch that has any signal
	Votes    []scoring.Vote            // sorted by branch, then caller
	Excluded map[string]string         // call ID -> reason
	Flags    []fraud.Flag
}

// Evaluate is pure: the same signals in any order give the same result.
func Evaluate(in Input, c Config) Result {
	signals := slices.Clone(in.Signals)
	slices.SortFunc(signals, func(a, b scoring.Signal) int { return cmp.Compare(a.CallID, b.CallID) })

	res := Result{Ratings: map[string]scoring.Rating{}, Excluded: map[string]string{}}
	var counted []scoring.Signal
	byVote := map[fraud.Key][]scoring.Signal{}
	branches := map[string]bool{}
	for _, s := range signals {
		branches[s.BranchID] = true
		if reason := fraud.Exclude(s, in.Directory, c.Fraud, c.Scoring); reason != "" {
			res.Excluded[s.CallID] = reason
			continue
		}
		counted = append(counted, s)
		k := fraud.Key{BranchID: s.BranchID, CallerHash: s.CallerHash}
		byVote[k] = append(byVote[k], s)
	}

	res.Flags = fraud.Assess(counted, in.Directory, c.Fraud, c.Scoring)
	trust := map[fraud.Key]float64{}
	for _, f := range res.Flags {
		if _, ok := trust[f.Key]; !ok {
			trust[f.Key] = 1
		}
		trust[f.Key] *= f.Trust
	}

	for k, group := range byVote {
		v, ok := scoring.NewVote(group, c.Scoring)
		if !ok {
			continue
		}
		if t, flagged := trust[k]; flagged {
			v.Trust = t
		}
		res.Votes = append(res.Votes, v)
	}
	slices.SortFunc(res.Votes, func(a, b scoring.Vote) int {
		return cmp.Or(cmp.Compare(a.BranchID, b.BranchID), cmp.Compare(a.CallerHash, b.CallerHash))
	})

	perBranch := map[string][]scoring.Vote{}
	for _, v := range res.Votes {
		perBranch[v.BranchID] = append(perBranch[v.BranchID], v)
	}
	for b := range branches {
		prior, ok := in.Priors[b]
		if !ok {
			prior = c.Scoring.DefaultPrior
		}
		res.Ratings[b] = scoring.NewRating(perBranch[b], prior, c.Scoring)
	}
	return res
}

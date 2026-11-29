# ADR 0011: Ratings come from the caller's words; owner feedback is anonymous

Status: accepted (product owner) · 2026-11-29 · replaces ADR 0002 and ADR 0010

## Context
The product owner decided that the rating must come from what customers say, not from a number they give, and that the owner should hear what customers liked, disliked or suggested.

## Decision
No rating question. NLU extracts opinions from the caller's words; the reviews service computes the score from them (PLAN 6.1). A rating is public after 5 distinct callers expressed a like or dislike. The owner hears an anonymous conclusion per call and per day (PLAN 6.5a), and follows up only by ticket number.

## Consequences
- Scores are inferred, so their quality depends on the extraction model. It must be evaluated per language before launch.
- The public site says that AI calculates the score. AggregateRating search markup is off until review-markup policy is confirmed.
- Explaining the method and offering a way to dispute a score matter more than with caller-chosen stars; no dispute process exists yet.
- The mismatch fraud rule is gone (there is no number to compare). Scripted-praise detection is needed and not built.
- ADR 0009 (vote strength, no time-based recompute) still applies, with weight = extraction confidence.

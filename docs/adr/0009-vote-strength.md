# ADR 0009: Vote strength, and no time-based recompute

Status: accepted for the stub, to be confirmed by the product owner · 2026-11-29

## Context
In PLAN 6.2 the signal weight cancels out of the weighted average when a caller has one call. A 10%-confidence AI guess then counted as much as a confirmed spoken rating, contrary to ADR 0002. The `now` term cancels too.

## Decision
Each vote carries strength = the caller's largest undecayed signal weight (1.0 explicit, at most 0.4 AI only). The branch rating weighs a vote by trust x strength. No nightly decay job.

## Consequences
Old votes do not fade relative to other callers' votes. If a shop's old votes should fade, that needs a separate cross-caller decay and then a scheduled recompute. The public vote count still includes AI-only votes. The publication minimum does not (ADR 0010).

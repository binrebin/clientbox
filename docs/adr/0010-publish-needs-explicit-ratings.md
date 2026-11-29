# ADR 0010: Publishing a rating needs five explicit ratings

Status: replaced by ADR 0011 · 2026-11-29

## Context
Five AI-only votes could make a shop's rating public although no caller had rated it, which weakens the "genuine review" promise.

## Decision
A branch rating is public only when at least 5 distinct, counted callers each gave a confirmed spoken or keypad rating. AI-only votes still affect the score at their lower strength.

## Consequences
New shops take longer to get a rating. The API reports `explicit_votes` beside `votes`. `votes` and the star distribution still include AI-only callers, so a public page must not call them ratings that callers gave. A caller flagged by a fraud rule still counts toward the 5, with lower trust.

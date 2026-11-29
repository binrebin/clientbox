# ADR 0003: One time-decayed vote per caller per shop

Status: accepted · 2026-11-29

## Context
Repeat calls must not let one person flood a rating.

## Decision
Each (branch, caller hash) has one vote: a weighted average with a 90-day half-life (PLAN 6.2).

## Consequences
Ratings need caller ID to survive call forwarding (open question 1).

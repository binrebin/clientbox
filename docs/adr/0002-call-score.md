# ADR 0002: Call score = explicit rating blended with AI

Status: replaced by ADR 0011 · 2026-11-29

## Context
Not every caller gives a rating, and AI-only scores are hard to defend as genuine.

## Decision
A confirmed spoken or keypad 1-5 rating wins; the AI score fills gaps at lower weight (PLAN 6.1).

## Consequences
The call flow gains a Rating state.

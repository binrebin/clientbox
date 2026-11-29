# ADR 0005: Transcripts are internal only

Status: accepted · 2026-11-29

## Context
Calls contain personal data.

## Decision
Transcripts and audio are never public. The public sees aggregates and k-anonymised themes.

## Consequences
catalog-api reads only public_* views through a separate DB role.

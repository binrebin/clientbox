# ADR 0007: M0 Helm: one chart with a service map

Status: accepted · 2026-11-29

## Context
PLAN 11 describes an umbrella chart with subcharts, but M0 workloads are identical in shape.

## Decision
Use one chart that loops over a services map, with per-service pool selection.

## Consequences
Split into subcharts when a workload needs its own templates.

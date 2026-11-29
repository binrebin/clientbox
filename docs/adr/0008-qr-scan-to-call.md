# ADR 0008: In-shop QR opens a call page

Status: accepted · 2026-11-29

## Context
Customers in the shop should be able to review by scanning a QR code and calling.

## Decision
The QR holds a permanent /q/{code} link. It redirects to a page with a tel: button, so the call is a normal phone call (PLAN 7.8a). In-browser calling is not built.

## Consequences
Caller ID is kept, so one-number-one-vote still works. The customer taps once more in the dialer. A scan alone never counts as a review.

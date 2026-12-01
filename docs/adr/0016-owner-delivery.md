# ADR 0016: When the owner is told

Date: 2026-12-01. Replaces the delivery timing in PLAN decision D10, which sent a summary after each call with
feedback and a daily one. Content rules in PLAN 6.5a still apply: never a name or number.

## Why
A summary sent right after a call lets an owner who knows who just called work out who said it, with no name needed.

## Decision (chosen by the product owner)
- **Urgent tickets** (priority) are delivered at once.
- **Other tickets** wait for the next delivery time, 08:00 India time.
- **Feedback is not sent per call.** Each complete day gets one summary, at 08:00 the next day.
- A day's summary is **held back unless at least 3 different callers** gave feedback. A held day is not merged into
  another day. It is rechecked for 3 days, in case calls arrive late.
- A ticket alert gives the kind, the ticket number and the product. It **never repeats the caller's words**: they may
  name the caller, and a digit filter cannot find names. A short issue summary can return once a model can write one
  that is shown to leave names out.

## Limits
- This lowers the chance of recognising a caller. It does not remove it: 3 is small, and an urgent ticket arrives
  soon after its call.
- Owners learn less on quiet days.
- The CRM's `ListTickets` still returns each ticket's issue text. It must not reach an owner's screen without the
  same protection.

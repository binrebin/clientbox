-- ADR 0014, revised: a tap links a number to a shop for 35 seconds; the link
-- ends with the call. No caller-to-shop links are kept after a call.
DROP TABLE telephony.caller_links;
ALTER TABLE telephony.unmatched_calls
  ADD COLUMN reason text NOT NULL DEFAULT 'not_linked'
  CHECK (reason IN ('not_linked', 'line_busy', 'unknown_number'));

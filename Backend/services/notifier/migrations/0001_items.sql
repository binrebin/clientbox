-- Everything waiting to reach a shop owner. Items name no caller. The schema is
-- platform internal: only the notifier's role may use it.
DO $$ BEGIN
  CREATE ROLE notify_app NOLOGIN;
EXCEPTION WHEN duplicate_object OR unique_violation THEN NULL;
END $$;

CREATE SCHEMA notify;

CREATE TABLE notify.items (
  id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  dedupe_key    text NOT NULL UNIQUE, -- one item per ticket, and per branch per day
  vendor_id     uuid NOT NULL,
  branch_id     uuid NOT NULL,
  kind          text NOT NULL CHECK (kind IN ('ticket', 'daily_summary')),
  urgent        boolean NOT NULL,
  body          text NOT NULL CHECK (body <> ''),
  deliver_after timestamptz NOT NULL,
  status        text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'sent', 'failed')),
  attempts      integer NOT NULL DEFAULT 0,
  sent_at       timestamptz,
  sent_via      text NOT NULL DEFAULT '',
  created_at    timestamptz NOT NULL
);
CREATE INDEX ON notify.items (deliver_after) WHERE status = 'pending';

GRANT USAGE ON SCHEMA notify TO notify_app;
GRANT SELECT, INSERT, UPDATE ON notify.items TO notify_app;

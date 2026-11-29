-- Platform-internal: fraud rules compare callers across vendors, so this schema
-- is not tenant scoped. Only the reviews service's role may use it.
DO $$ BEGIN
  CREATE ROLE reviews_app NOLOGIN;
EXCEPTION WHEN duplicate_object OR unique_violation THEN NULL;
END $$;

CREATE SCHEMA reviews;

CREATE TABLE reviews.signals (
  call_id        text PRIMARY KEY,
  branch_id      text NOT NULL,
  caller_hash    text NOT NULL, -- empty when withheld
  at             timestamptz NOT NULL,
  opinions       jsonb NOT NULL,
  call_seconds   integer NOT NULL,
  had_speech     boolean NOT NULL,
  suspect_number boolean NOT NULL,
  recorded_at    timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ON reviews.signals (branch_id, at);

GRANT USAGE ON SCHEMA reviews TO reviews_app;
-- No UPDATE: a recorded call is never rewritten.
GRANT SELECT, INSERT, DELETE ON reviews.signals TO reviews_app;

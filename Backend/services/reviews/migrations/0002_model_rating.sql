-- The rating now comes from a model's reading of the caller's words (ADR 0012).
ALTER TABLE reviews.signals
  ADD COLUMN rating            smallint NOT NULL DEFAULT 0 CHECK (rating BETWEEN 0 AND 5),
  ADD COLUMN rating_confidence double precision NOT NULL DEFAULT 0,
  ADD COLUMN rated_by          text NOT NULL DEFAULT '';

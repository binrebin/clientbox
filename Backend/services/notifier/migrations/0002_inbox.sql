-- The owner's inbox. visible_at is when an item was meant to reach the owner; it
-- does not move when delivery is retried, unlike deliver_after.
ALTER TABLE notify.items
  ADD COLUMN visible_at timestamptz,
  ADD COLUMN heard_at   timestamptz;
UPDATE notify.items SET visible_at = COALESCE(sent_at, deliver_after);
ALTER TABLE notify.items ALTER COLUMN visible_at SET NOT NULL;
CREATE INDEX ON notify.items (vendor_id, visible_at DESC);

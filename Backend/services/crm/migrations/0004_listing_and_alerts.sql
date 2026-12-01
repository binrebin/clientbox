-- Public shop data for the website and apps. A branch is private until listed.
-- slug and qr_code are set once and never change: stickers are printed.
ALTER TABLE crm.branches
  ADD COLUMN slug       text UNIQUE CHECK (slug ~ '^[a-z0-9-]{1,80}$'),
  ADD COLUMN qr_code    text UNIQUE CHECK (qr_code ~ '^[a-z0-9]{6,16}$'),
  ADD COLUMN locality   text NOT NULL DEFAULT '',
  ADD COLUMN region     text NOT NULL DEFAULT '',
  ADD COLUMN languages  text[] NOT NULL DEFAULT '{}',
  ADD COLUMN listed     boolean NOT NULL DEFAULT false,
  ADD COLUMN updated_at timestamptz NOT NULL DEFAULT now(),
  ADD CONSTRAINT listed_is_complete CHECK
    (NOT listed OR (slug IS NOT NULL AND qr_code IS NOT NULL AND geo IS NOT NULL AND locality <> ''));

-- New tickets waiting for the notifier. Written in the ticket's transaction, so
-- a saved ticket always has its alert. Removed once the notifier has stored it.
CREATE TABLE crm.ticket_alerts (
  id        bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  vendor_id uuid NOT NULL,
  ticket_id uuid NOT NULL UNIQUE REFERENCES crm.tickets (id) ON DELETE CASCADE
);
ALTER TABLE crm.ticket_alerts ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant ON crm.ticket_alerts USING (vendor_id = crm.current_vendor());
GRANT SELECT, INSERT, DELETE ON crm.ticket_alerts TO crm_app;

-- Cross-tenant reads, returning the minimum (see 0001).
CREATE FUNCTION crm.public_shops()
RETURNS TABLE (branch_id uuid, slug text, qr_code text, name text, category text, locality text,
               region text, lat double precision, lng double precision, languages text[],
               phone text, updated_at timestamptz)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog, pg_temp AS $$
  SELECT b.id, b.slug, b.qr_code, b.name, b.category, b.locality, b.region,
         public.ST_Y(b.geo::public.geometry), public.ST_X(b.geo::public.geometry), b.languages,
         COALESCE((SELECT min(p.did) FROM crm.phone_numbers p WHERE p.branch_id = b.id), ''),
         b.updated_at
    FROM crm.branches b
    JOIN crm.vendors v ON v.id = b.vendor_id
   WHERE b.listed AND v.status = 'active'
$$;

-- No caller identity is returned, and not the issue text: it is the caller's own
-- words and may name them.
CREATE FUNCTION crm.pending_ticket_alerts(p_limit integer)
RETURNS TABLE (id bigint, vendor_id uuid, branch_id uuid, ticket_id uuid, number text, kind text,
               product text, urgent boolean, created_at timestamptz)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog, pg_temp AS $$
  SELECT a.id, a.vendor_id, t.branch_id, t.id, t.number, t.kind, t.product, t.priority,
         t.created_at
    FROM crm.ticket_alerts a JOIN crm.tickets t ON t.id = a.ticket_id
   ORDER BY a.id LIMIT p_limit
$$;

CREATE FUNCTION crm.ack_ticket_alerts(p_ids bigint[])
RETURNS void
LANGUAGE sql SECURITY DEFINER SET search_path = pg_catalog, pg_temp AS $$
  DELETE FROM crm.ticket_alerts WHERE id = ANY (p_ids)
$$;

REVOKE EXECUTE ON FUNCTION crm.public_shops(), crm.pending_ticket_alerts(integer),
  crm.ack_ticket_alerts(bigint[]) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION crm.public_shops(), crm.pending_ticket_alerts(integer),
  crm.ack_ticket_alerts(bigint[]) TO crm_app;

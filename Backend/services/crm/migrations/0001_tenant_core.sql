-- Tenant core (PLAN 4). Every table here carries vendor_id (vendors: id) and has
-- row-level security. A new table without it fails TestEveryTableIsIsolated.
CREATE EXTENSION IF NOT EXISTS postgis WITH SCHEMA public;

DO $$ BEGIN
  CREATE ROLE crm_app NOLOGIN;
EXCEPTION WHEN duplicate_object OR unique_violation THEN NULL;
END $$;

CREATE SCHEMA crm;
GRANT USAGE ON SCHEMA crm TO crm_app;

CREATE FUNCTION crm.current_vendor() RETURNS uuid LANGUAGE sql STABLE AS
$$ SELECT NULLIF(current_setting('app.vendor_id', true), '')::uuid $$;

CREATE TABLE crm.vendors (
  id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  name         text NOT NULL CHECK (name <> ''),
  default_lang text NOT NULL,
  status       text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'suspended')),
  created_at   timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE crm.branches (
  id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  vendor_id  uuid NOT NULL REFERENCES crm.vendors (id) ON DELETE CASCADE,
  name       text NOT NULL CHECK (name <> ''),
  category   text NOT NULL DEFAULT '',
  address    text NOT NULL DEFAULT '',
  geo        public.geography(Point, 4326),
  created_at timestamptz NOT NULL DEFAULT now(),
  -- Referenced with vendor_id, because foreign key checks ignore row security.
  UNIQUE (vendor_id, id)
);

CREATE TABLE crm.phone_numbers (
  did       text PRIMARY KEY, -- E.164; one platform number routes to one branch
  vendor_id uuid NOT NULL,
  branch_id uuid NOT NULL,
  provider  text NOT NULL DEFAULT '',
  FOREIGN KEY (vendor_id, branch_id) REFERENCES crm.branches (vendor_id, id) ON DELETE CASCADE
);

-- Includes the vendor's own registered number. Hashes only.
CREATE TABLE crm.staff_numbers (
  vendor_id   uuid NOT NULL REFERENCES crm.vendors (id) ON DELETE CASCADE,
  caller_hash text NOT NULL,
  PRIMARY KEY (vendor_id, caller_hash)
);

CREATE TABLE crm.customers (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  vendor_id   uuid NOT NULL REFERENCES crm.vendors (id) ON DELETE CASCADE,
  caller_hash text NOT NULL,
  phone_enc   bytea NOT NULL, -- AES-256-GCM, bound to vendor_id; never sent to vendors
  created_at  timestamptz NOT NULL DEFAULT now(),
  UNIQUE (vendor_id, caller_hash),
  UNIQUE (vendor_id, id)
);

CREATE TABLE crm.tickets (
  id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  vendor_id     uuid NOT NULL,
  branch_id     uuid NOT NULL,
  customer_id   uuid, -- NULL when the caller ID was withheld
  call_id       text NOT NULL CHECK (call_id <> ''),
  kind          text NOT NULL CHECK (kind IN ('complaint', 'service_request', 'callback', 'message')),
  number        text NOT NULL CHECK (number ~ '^[1-9][0-9]+$'),
  product       text NOT NULL DEFAULT '',
  purchase_date text NOT NULL DEFAULT '', -- as the caller said it
  issue         text NOT NULL DEFAULT '',
  priority      boolean NOT NULL DEFAULT false,
  status        text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'in_progress', 'closed')),
  created_at    timestamptz NOT NULL DEFAULT now(),
  closed_at     timestamptz,
  UNIQUE (vendor_id, number),
  UNIQUE (vendor_id, call_id, kind), -- a retried call creates no second ticket
  FOREIGN KEY (vendor_id, branch_id) REFERENCES crm.branches (vendor_id, id) ON DELETE CASCADE,
  FOREIGN KEY (vendor_id, customer_id) REFERENCES crm.customers (vendor_id, id)
);
CREATE INDEX ON crm.tickets (vendor_id, created_at DESC);

CREATE TABLE crm.faqs (
  id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  vendor_id  uuid NOT NULL REFERENCES crm.vendors (id) ON DELETE CASCADE,
  lang       text NOT NULL,
  questions  text[] NOT NULL CHECK (cardinality(questions) > 0), -- phrasings
  answer     text NOT NULL CHECK (answer <> ''),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ON crm.faqs (vendor_id, lang);

ALTER TABLE crm.vendors ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant ON crm.vendors USING (id = crm.current_vendor());

DO $$
DECLARE t text;
BEGIN
  FOREACH t IN ARRAY ARRAY['branches', 'phone_numbers', 'staff_numbers', 'customers', 'tickets', 'faqs'] LOOP
    EXECUTE format('ALTER TABLE crm.%I ENABLE ROW LEVEL SECURITY', t);
    EXECUTE format('CREATE POLICY tenant ON crm.%I USING (vendor_id = crm.current_vendor())', t);
  END LOOP;
END $$;

GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA crm TO crm_app;

-- The only reads that cross tenants. They run as the table owner, who is not
-- bound by row security, and return the minimum.

-- Routing an inbound call: the vendor is unknown until the dialled number is.
CREATE FUNCTION crm.resolve_number(p_did text)
RETURNS TABLE (vendor_id uuid, branch_id uuid, default_lang text, display_name text)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog, pg_temp AS $$
  SELECT v.id, b.id, v.default_lang, b.name
    FROM crm.phone_numbers p
    JOIN crm.branches b ON b.id = p.branch_id
    JOIN crm.vendors v ON v.id = p.vendor_id
   WHERE p.did = p_did AND v.status = 'active'
$$;

-- The reviews service's fraud rules need every branch's owner and staff hashes.
CREATE FUNCTION crm.review_directory()
RETURNS TABLE (branch_id uuid, vendor_id uuid, staff text[])
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog, pg_temp AS $$
  SELECT b.id, b.vendor_id,
         ARRAY(SELECT s.caller_hash FROM crm.staff_numbers s
                WHERE s.vendor_id = b.vendor_id ORDER BY 1)
    FROM crm.branches b
$$;

REVOKE EXECUTE ON FUNCTION crm.resolve_number(text), crm.review_directory() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION crm.resolve_number(text), crm.review_directory() TO crm_app;

-- Number pool (ADR 0014). A QR tap reserves the least recently used free number
-- for one shop; the first call on it binds that caller to the shop for 30 minutes.
-- Platform-level data, not tenant data: it lives outside the crm schema and holds
-- caller hashes only.
CREATE SCHEMA telephony;
GRANT USAGE ON SCHEMA telephony TO crm_app;

CREATE TABLE telephony.pool_numbers (
  number           text PRIMARY KEY CHECK (number ~ '^\+[1-9][0-9]{7,14}$'),
  retired          boolean NOT NULL DEFAULT false,
  reserved_until   timestamptz,          -- set while a scan reservation is live
  reservation_id   bigint,
  in_call_until    timestamptz,          -- set during a call; a safety limit if the end event is lost
  last_released_at timestamptz NOT NULL DEFAULT '-infinity'
);

CREATE TABLE telephony.reservations (
  id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  number      text NOT NULL REFERENCES telephony.pool_numbers (number),
  vendor_id   uuid NOT NULL,
  branch_id   uuid NOT NULL,
  client_hash text NOT NULL,             -- hashed browser key, for rate limits
  created_at  timestamptz NOT NULL,
  expires_at  timestamptz NOT NULL,
  used_at     timestamptz
);
CREATE INDEX ON telephony.reservations (client_hash, created_at);
CREATE INDEX ON telephony.reservations (branch_id, created_at);

CREATE TABLE telephony.caller_links (
  number      text NOT NULL REFERENCES telephony.pool_numbers (number),
  caller_hash text NOT NULL,
  vendor_id   uuid NOT NULL,
  branch_id   uuid NOT NULL,
  expires_at  timestamptz NOT NULL,
  PRIMARY KEY (number, caller_hash)
);
CREATE INDEX ON telephony.caller_links (expires_at);

-- Calls that matched nothing: time, number and a caller hash only.
CREATE TABLE telephony.unmatched_calls (
  at          timestamptz NOT NULL,
  number      text NOT NULL,
  caller_hash text NOT NULL
);
CREATE INDEX ON telephony.unmatched_calls (number, at);

GRANT SELECT, INSERT, UPDATE ON telephony.pool_numbers TO crm_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON telephony.reservations, telephony.caller_links, telephony.unmatched_calls TO crm_app;

-- Reserving needs the branch's vendor before any tenant is known. Returns only
-- the vendor of an active branch.
CREATE FUNCTION crm.branch_vendor(p_branch uuid)
RETURNS uuid
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog, pg_temp AS $$
  SELECT b.vendor_id FROM crm.branches b JOIN crm.vendors v ON v.id = b.vendor_id
   WHERE b.id = p_branch AND v.status = 'active'
$$;
REVOKE EXECUTE ON FUNCTION crm.branch_vendor(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION crm.branch_vendor(uuid) TO crm_app;

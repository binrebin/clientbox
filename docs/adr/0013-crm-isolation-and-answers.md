# ADR 0013: CRM tenant isolation, exact FAQ matching, small migration runner

Status: accepted for the stub · 2026-11-29

## Decision
- Postgres row-level security isolates vendors. Services log in as restricted users and refuse to start if the user could bypass it. Two listed SECURITY DEFINER functions cross tenants: number routing and the review directory.
- Foreign keys between tenant tables include vendor_id, because key checks ignore row security.
- FAQ answers need the caller's meaningful words to equal a stored phrasing. PLAN 7.4 proposed trigram similarity, which can answer a question about one product with another's price.
- A short embedded migration runner replaces golang-migrate. There are no down migrations.
- The reviews schema is platform-internal (fraud rules compare vendors) and only its own role can use it.

## Consequences
- Many reworded questions get "I'll check with the owner". Vendors add phrasings; semantic matching needs its own safety evaluation first.
- Row security does not protect against a client of the unauthenticated gRPC port, which chooses its vendor. Authentication is required before any exposure.

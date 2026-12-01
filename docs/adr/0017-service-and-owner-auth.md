# ADR 0017: Who may call what, and how owners sign in

Date: 2026-12-01.

## Services
- Every gRPC call to the CRM and reviews needs a bearer token. Each caller (operator, orchestrator, catalog-api,
  reviews, notifier) has its own, and may use only its listed methods (`grpcapi/policy.go`). Anything else, including
  a method added later, is refused. A service will not start with a token missing, short or shared.
- Only the call flow can add a vote. Only the operator can create shops or owners, or list caller hashes.
- Per-method rules replace the earlier idea of a separate admin port.

## Owners
- The operator creates an owner with `CrmAdminService/SetOwnerAccess`. The server generates the password (about 99
  bits) and returns it once. People do not choose passwords, so a fast hash is enough and guessing is not practical;
  there is therefore no lockout, which an attacker could use to lock an owner out.
- Sessions last 12 hours and end on sign-out, password reset or removal. Only hashes are stored.
- The vendor always comes from the session, never from the request.
- The owner site keeps the session in an `HttpOnly`, `SameSite=Strict`, `Secure` cookie, calls the APIs from its
  server, and refuses form posts from other origins.
- Owners never see a ticket's issue text, for the reason in ADR 0016.

## Not done
- **No TLS between services.** Tokens travel in clear text, so gRPC needs a private network: the Compose network, or
  the Helm NetworkPolicy on a cluster that enforces it. Public traffic needs HTTPS from a proxy or ingress.
- One shared admin token, with no record of who used it. No token rotation without a restart.
- No phone-number or one-time-code sign-in (needs an SMS provider), no owner self-service reset, no second factor.
- No request rate limit on sign-in or the owner API; add one at the proxy.
- ML pods take no token. The text call simulator has none either: local use only.

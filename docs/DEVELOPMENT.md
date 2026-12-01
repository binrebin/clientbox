# Development

Stage: M0 scaffolding plus the reviews and CRM stubs (status: [STUB_STATUS.md](STUB_STATUS.md)). There is no call
handling or on-server model inference yet. See [PLAN.md](PLAN.md).

## Layout
Server code is in `Backend/` (Go workspace, protos, Python pods, models, scripts), web apps in `WebFrontend/`,
phone apps in `Android/` and `Apple/` ([ADR 0015](adr/0015-layout-and-phone-apps.md)). Run `make` from the
project root. Paths such as `services/crm` in older notes are inside `Backend/`.

## Requirements
Go 1.27, uv, Node 24 (`nvm use` in `WebFrontend/`), Docker with Compose, GNU Make.
`buf`, Helm, kubeconform and staticcheck are fetched by `go run`; nothing else needs installing.

## Commands

| Command | Does |
|---|---|
| `make test` | Go, ML and web tests, plus the web type check |
| `make lint` | proto, Go, Python and Helm checks |
| `make build-web` | production builds of both web apps |
| `make proto` | regenerate `Backend/gen/go` after editing `Backend/proto/` |
| `make up` / `make down` | start or stop the local stack; `up` waits for health checks |

Settings and host ports are in `.env.example`. If a port is taken, set it in `.env`.

`make help` lists every command.

## Images, deploy, updates and cleaning
**Push to Amazon ECR** (needs AWS credentials). The tag is the current commit, so uncommitted changes in
`Backend/` or `WebFrontend/` are refused. Image names match the Helm chart.

```bash
make ecr-create
```

```bash
make ecr-push
```

Add `S="crm reviews"` for some images only. Set `AWS_REGION`, `AWS_ACCOUNT_ID`, `ECR_PREFIX` or `TAG` to override.
`ecr-create` makes tags immutable, so a pushed tag cannot be replaced.

**Deploy with Compose.** On the target host, from a checkout of the same commit (Compose also mounts config files
from it), copy `deploy/env.deploy.example` to `.env.deploy`, fill it in, then run:

```bash
make deploy TAG=<pushed tag>
```

It refuses development passwords and keys, and an enabled test page. This is for **private hosts only**: there is
no TLS between services. Ports stay bound to localhost unless you change them.

**Libraries:** `make outdated` and `make vuln` change nothing. `make update` (or `update-go`, `update-py`,
`update-web`) changes lock files and, for Python, regenerates gRPC code. Then run `make lint test build-web`.
Tool versions pinned in the Makefile and base images are not updated.

**Cleaning:** `make clean`, `clean-deps`, `clean-docker`, `distclean`. Only `make clean-data CONFIRM=yes` deletes
the database. None touch `.env` files, `pitch/` or `video/`.

## Ports
gateway 8081, orchestrator 8082, crm 8083, reviews 8084, catalog-api 8085, notifier 8086
(`/healthz`, `/readyz`); catalog web 3000, vendor web 3001 (`/api/healthz`); Jaeger 16686.
ML pods use gRPC health checks and are not published to the host.

## Search indexing
The catalog blocks all crawlers unless `SITE_INDEXABLE=true`, and stays blocked while
`USING_SAMPLE_DATA` in `WebFrontend/catalog/lib/shops.ts` is true. Before launch also:
set `SITE_URL` to the real domain, choose a production tile provider, have native speakers
review the hi, ta and ml text in `WebFrontend/catalog/lib/messages.ts`, and check the crawler list in
`WebFrontend/catalog/lib/crawlers.ts`.

## QR scan-to-call
`/q/<code>` redirects to the shop's call page. Try `/q/demo2kc`. Sample shops show no call button.
Printable QR stickers arrive with the vendor app (M6).

## Manual testing at /test
Copy `.env.example` to `.env`, then set:

| Setting | Value |
|---|---|
| `TEST_PAGE_ENABLED` | `true` |
| `TEST_CALL_NUMBER` | a phone number you own, e.g. `+91XXXXXXXXXX` |
| `SITE_URL` | an address the testing phone can open |
| `CATALOG_WEB_BIND` | `0.0.0.0` to allow other devices |

Run `make up`, open `<SITE_URL>/test`, and scan a QR code.

- **Same Wi-Fi:** `SITE_URL=http://<this machine's LAN IP>:3000`. The host firewall must allow the port.
- **Outside your network:** put a staging deployment or an HTTPS tunnel in front of port 3000 and use its
  URL as `SITE_URL`. Anyone with that URL can see the test page and the test number, so close it afterwards.

This tests scan, redirect, call page and dialer. The platform does not answer calls yet.

## Reviews service
gRPC on `127.0.0.1:9084` (`Backend/proto/voicecrm/v1/reviews.proto`), needs a service token, stored in Postgres.
`go test ./services/reviews/...` runs the unit, property and golden tests. After an intended change to the rating
method, run `go test ./services/reviews/engine -run Golden -update` and review the diff of `testdata/`.

## Ratings from text (ADR 0011, 0012)
The NLU pod rates each call 1-5 from the caller's words and lists likes, dislikes and suggestions. A shop rating is
public after 5 distinct callers expressed an opinion. `FEEDBACK_BACKEND=fake` (default) uses keyword rules.

### Running the Haiku rater (billed)
Needs: access to Claude Haiku 4.5 enabled in the Bedrock console, and AWS credentials allowed to call
`bedrock:InvokeModel` on the `in.` inference profile and the model in ap-south-1 and ap-south-2. Export temporary
credentials in your shell; do not commit them. Then, from `Backend/ml/`:

```bash
uv run python ../scripts/eval_feedback.py --backend bedrock --confirm-billing
```

It sends 32 made-up samples and reports misses, leaked names, latency and tokens. To use Haiku in the local stack,
set `FEEDBACK_BACKEND=bedrock` in `.env` (credentials from your shell or `.env`) and run `make up`.

Least-privilege policy: `deploy/aws/bedrock-haiku-policy.json` (replace `ACCOUNT_ID`; not yet tested against AWS).
Prefix the command with `AWS_PROFILE=<name>` to choose a profile. A failure shows AWS's error code:

| Code | Meaning |
|---|---|
| `ProfileNotFound` | no profile with that name on this machine and user (`aws configure list-profiles`) |
| `NoCredentials` | no credentials found: set `AWS_PROFILE` or export temporary credentials |
| `UnrecognizedClientException` | AWS does not recognise the credentials: wrong, deleted or inactive keys, or an incomplete temporary set |
| `ExpiredTokenException` | temporary credentials have expired |
| `AccessDeniedException` | signed in, but not allowed: check the policy and Bedrock model access |
| `ThrottlingException` | rate limit; wait and retry |

## Shops on the website
`catalog-api` (`:8085`) serves `GET /v1/shops`, `/v1/shops/{slug}`, `/v1/qr/{code}`, `/v1/nearby?lat=&lng=` from the
CRM and reviews, cached for 15 s. If either is down it answers 503, never old data. A branch appears after
`CrmAdminService/SetBranchListing`; its slug and QR code never change. Set `CATALOG_API_URL` for the website.
Ticket statistics (resolution rate, closing time) are not computed yet.

## Typed calls
With `CALL_SIM_ENABLED=true`, reserve a pool number, then `POST :8082/v1/sim/call` with JSON
`{"poolNumber","callerNumber","turns":[...],"seconds":60}`. The orchestrator routes it, answers from the FAQ or
raises a ticket, rates the caller's turns and submits the result (`Backend/services/orchestrator/callflow`).
Intent is a keyword fake and replies are English. If rating fails, the transcript is not kept for a retry.

## Owner delivery
The notifier takes ticket alerts from the CRM (saved in the ticket's transaction), builds daily summaries from stored
ratings, and queues both in `notify.items` ([ADR 0016](adr/0016-owner-delivery.md)). Delivery is at least once.
The only sender is `fake`: it logs item IDs and marks items `sent` via `fake`. Due items also show in the owner inbox. **A real sender will not resend
those**, so clear or reset them before the first real use. Owners can mark inbox items as read.

## Service tokens
Every CRM and reviews gRPC call needs `authorization: Bearer <token>`. Who may call what is in each
`grpcapi/policy.go`, and a test fails if a new method is granted to nobody. A service reads the tokens it accepts from
`TOKEN_<CALLER>` and its own from `SERVICE_TOKEN`. Compose has local-only values.

## Owner sign-in
Create an owner with the operator token. The reply holds the generated password, shown only once:
`CrmAdminService/SetOwnerAccess {"vendor_id":"...","username":"asha"}` (add `"revoke":true` to remove). Calling it
again resets the password and ends the owner's sessions. Then sign in at <http://localhost:3001>. The README's API
walkthrough defines a `grpc` helper for such calls.

## Number pool
`CallRoutingService` on the CRM gRPC port (9083): `AddPoolNumbers`, `ReserveNumber`, `RouteCall`, `EndCall`,
`GetPoolStats`. Rules are in ADR 0014. The call page uses it through `catalog-api` when `CALL_POOL_ENABLED=true`. No telephony gateway calls it yet.

## CRM and database
CRM gRPC is on `127.0.0.1:9083` (`Backend/proto/voicecrm/v1/crm.proto`) and needs a service token. `crm-migrate` and
`reviews-migrate` apply the schema before the services start. Services log in as restricted users and refuse
superuser or table-owner connections. `make test-go` starts a throwaway Postgres in Docker; plain `go test` skips
database tests. Compose has **local-only** encryption keys. In the cloud create the Secrets named in
`deploy/helm/voicecrm/values.yaml`, and the database logins in the `crm_app` and `reviews_app` roles.

## Not in M0
Python gRPC code for pods other than NLU, Prometheus and Grafana, KEDA scalers, NetworkPolicies, External Secrets,
`docker-compose.gpu.yml`, Playwright and Lighthouse checks.


# Stub completion inspection

Date: 2026-11-29. Scope: the working tree (nothing committed). Re-run this after each milestone.

## Verdict
- **M0 (scaffolding): complete on this machine.** CI has never run, because nothing is committed or pushed.
- **Component stubs (PLAN §7): mostly not started.** The plan defines a stub as: real interface, fake backend
  with deterministic output, and green tests. **`reviews` now meets it** (updated after the inspection). The other five Go
  services and the 7 ML pods are health-check shells.

## Verified in this inspection
| Check | Result |
|---|---|
| `make lint` (buf, gofmt, vet, staticcheck, ruff, helm lint, kubeconform) | pass |
| `make test` | pass: 5 Go test functions, 12 Python tests (9 pod, 3 registry), 24 web tests; web type check |
| `make build-web` | pass |
| `make up` | pass: services with a health check report healthy |
| Go ports 8081–8086 | `/healthz` and `/readyz` 200; `/v1/branches` 404 on all (no API routes tried beyond this) |
| Database | 0 application tables |
| QR flow, live | `/q/demo2kc` → 307, language kept, `no-store`; unknown code 404; dialer link in test mode |
| `/test` | 404 by default; with test mode on, 2 QR codes and 7 services shown healthy |
| Indexing off | `robots.txt` disallows all; sitemap empty |
| QR image | the library's module matrix at level Q decodes back to the link (automated; not the on-screen SVG) |

`make test` and `make build-web` need Node 22+. This machine's default is Node 16, so run `nvm use 24` first.

Go coverage (measured before the web changes, no Go changes since): config 100%, phone 92%, health 52.5%.

## Component status
Levels: **Real** = working logic · **Stub** = meets the plan's definition · **Partial** · **Shell** = starts and
answers health only · **Missing**.

| Component | Level | Present | Missing (PLAN §7) |
|---|---|---|---|
| `libs/go` | Partial | config, health, phone, db (migrations, restricted-user check), tenancy, dbtest | otelx, natsx, costledger |
| `proto` | Partial | 26 RPCs, events, generated Go, Python for NLU | Translit; CRM CRUD; soundbox JSON schemas; Python code for other pods |
| `gateway` | Shell | health | WebSocket media, μ-law, resample, DTMF, number routing |
| `orchestrator` | Shell | health | call state machine, confidence, silence, barge-in, escalation, scripts |
| `crm` | **Stub** (logic real) | Postgres schema with row-level security, number routing, tickets, exact-match FAQ answers, staff numbers, encrypted caller numbers, 11 gRPC methods | REST and OpenAPI, authentication, catalogue and price lookup, calls, consents, cost ledger, DPDP erasure, KMS, callback bridge, paging, updating or deleting setup data |
| `reviews` | **Stub** (logic real) | model rating as score, votes, shop rating, 3 trust rules and 5 exclusions, anonymous conclusions, **Postgres**, staff and owners from CRM (fails closed) | NATS consumer, materialised ratings, category means, suspect-number detection, scripted-praise rule, trend and themes, spoken delivery, gRPC authentication |
| `catalog-api` | Shell | health | all read endpoints |
| `notifier` | Shell | health | MQTT, quiet hours, SMS and WhatsApp, voice-reply tasks |
| 7 ML pods | `nlu` Partial, others Shell | `nlu.ExtractFeedback` with a keyword fake and a **Haiku 4.5 (Bedrock India)** rater, not yet run against real Bedrock | ONNX models, other model services, common audio code |
| `models`, `scripts` | Partial | registry and its check | download, export, quantise, parity, prompt pre-render |
| `WebFrontend/catalog` | Partial | 4 languages, home, shop, ratings explainer, SEO and AI files, QR call page, `/test` | catalog-api client (uses 2 sample shops), search, distribution, trend, themes, vendor replies, city pages, OG image, Playwright, Lighthouse |
| `WebFrontend/vendor` | Shell | placeholder page | everything in §7.9 |
| `device/soundbox`, `eval`, `tests/e2e`, `docs/flows` | Missing | README only | everything |

## Found and fixed during inspection
- Without WebGL2 the home page showed an empty map box and threw an uncaught error. The map now hides and the
  shop list remains. Checked in a browser without WebGL2. No automated test covers it.

## Open risks and limits
1. **"Healthy" is shallow.** `/readyz` checks no dependency, and no Go service connects to Postgres, Redis or NATS.
2. jaeger, otel-collector, mqtt and objectstore have no health check; "running" is all that is known.
3. The map has **not** been seen rendering: the test browser has no WebGL2. Check on a real phone and desktop.
4. QR scanning and dialing have **not** been tried with a physical phone.
5. Helm is lint- and schema-checked only. It was never installed on a cluster, no images are published, and the
   ML image user differs from the chart's `runAsUser`.
6. `seaweedfs` (`latest`) and `staticcheck` (`@latest`) are unpinned.
7. No model licence or checksum is verified, so `check_registry.py --release` fails by design.
8. Hindi, Tamil and Malayalam text needs native-speaker review.
9. No call can be answered yet, so the only end-to-end path is scan → call page → dialer.

## Reviews stub verification (updated for text-based ratings, ADR 0011)
| Check | Result |
|---|---|
| `make lint test` | pass |
| `go test -race -cover ./...` in `services/reviews` | pass: conclusion 97.2%, engine 97.5%, fraud 100%, grpcapi 88.9%, scoring 98.4%, store 100%; `main.go` untested |
| Property tests | rating in range; order irrelevant; excluded calls change nothing; one caller moves a rating by at most 4/(C+1); more praise never lowers a call score and more criticism never raises it |
| 200-call golden result | matched by a separate one-off Python implementation of §6 (not committed) |
| Fake feedback extractor | keyword rules with a few sentences each in en, hi, ta and ml; **not a model, accuracy not measured** |
| Live chain | text → NLU gRPC → reviews gRPC → rating and owner conclusion, on the local stack |

Limits: **score quality is unproven until a real extraction model is built and evaluated.** The owner conclusion is
English template text with no speech, and nothing delivers it yet. In the running service the staff and same-owner
rules cannot fire, every branch uses the default prior 3.5, data is lost on restart, and anyone who can reach port
9084 can submit signals. Names in free-text `detail` cannot be detected (the fake extractor leaves it empty).
Scripted-praise detection and a way for shops to dispute a score do not exist.

## CRM, database and rating model (added later)
| Check | Result |
|---|---|
| `make lint test build-web` | pass: 70 Python tests, 26 web tests; Go tests against a throwaway Postgres, none allowed to skip |
| Tenant isolation | every CRM table checked from the catalog; 3 deliberate schema weaknesses each caught |
| Live CRM | routing, exact FAQ answer, no answer for another product, ticket, no caller number in the vendor view |
| Live reviews | ratings survive a full restart; staff caller excluded; same-owner rule fires; CRM down → "unavailable"; reviews login cannot read CRM tables |
| Live rating chain | text → NLU → reviews with the **keyword fake**, in en, hi, ta, ml |
| Haiku rater | tested with the real SDK against an in-process stand-in (request shape, failures, redaction, India-only settings). **No real Bedrock call has been made.** |
| `scripts/eval_feedback.py` | 32 made-up samples; the keyword fake meets 20. Haiku result unknown |

One unexplained failure: the first live reviews call after one rebuild returned "shop directory unavailable". It did not
recur in later restarts and two reruns of the same script. The CRM connection is now opened at start with a 5 s limit;
the cause is unconfirmed. Callers can retry safely.

### Real Bedrock attempt, 2026-11-29
Run with the `cli-admin-bytetale` profile, chosen by the user. AWS rejected the credentials
(`UnrecognizedClientException`; the identity check also failed with `InvalidClientTokenId`). **No request reached
the model; no tokens were used. The prompt and scoring remain untested against Haiku.** Fixed: the failure log now
shows AWS's error code, so bad credentials and missing permission no longer look the same.

Second attempt with `AWS_PROFILE=voicecrm-haiku`: the profile does not exist on this machine (`~/.aws` unchanged
since 2026-05-24). **Nothing was sent.** Fixed: a missing profile or missing credentials used to crash with a
traceback; they now fail with `ProfileNotFound` or `NoCredentials`.

## Recommended next step
Run the 32-sample evaluation on real Bedrock, then label real, consented calls in each language before any score goes public.

## Folder move and phone apps (ADR 0015)
Server code moved to `Backend/` and the web apps to `WebFrontend/`. Earlier sections use the old paths.

| Check | Result |
|---|---|
| `make lint test build-web` after the move | pass: Go tests against a throwaway Postgres, 70 Python tests, 26 web tests, both web builds, 32 Kubernetes resources valid |
| `make proto`, `make up` after the move | pass; the first `make up` failed once with Postgres exited, cause not found; later runs were healthy |
| Web app buttons and app links | pass: 31 web tests; the live page gives an Android phone only the Android button and an iPhone only the Apple button; link files answer 404 while unset |
| Android: unit tests, debug build, lint | pass: 5 tests; lint 0 errors, 7 warnings |
| Android on a temporary API 36 emulator | app link, unknown code, record → send (reports "not sent") → delete leaves no audio, sort by location, scanner screen opens |
| Apple | **Never built or run** (no Swift or Xcode here). Tests have not run |

Not tested: reading a printed QR code with a camera, placing a call, any physical phone, Android App Links and Apple
universal links (they need a domain, signing keys and a team ID), and the web app buttons opening an installed app
from a browser.

Stubs in both apps: two sample shops built into the app; voice messages are recorded but **not sent**; "shops near
you" sorts the samples. The server has no nearby-shops or voice-message API. Neither the web call page nor the apps
use the number pool yet. Android text is English only, as is the Apple app.

## Audit gaps (2026-12-01, ADR 0016)
Built after the [audit](AUDIT_2026-12-01.md): public shop listings and `catalog-api`; website and Android clients
for it; number reservation (off by default); typed-text call flow in the orchestrator; notifier delivery with a
**fake** sender. This replaces the earlier "health checks only" rows for `catalog-api`, `orchestrator` and
`notifier`. No call can be answered by phone yet. Evidence and open items: the audit's gap status table.

## Security (2026-12-01, ADR 0017)
CRM and reviews gRPC now need per-service tokens; shop owners sign in to a connected owner site; Helm has
NetworkPolicies (never applied to a cluster). This replaces earlier "unauthenticated" notes. No TLS between services.

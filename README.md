# GloveBox

**A voice-first customer platform for Indian small businesses, with shop ratings that come from real phone calls.**

GloveBox was first called VoiceCRM. Code, package, container and Helm chart names still use `voicecrm`.

![Go](https://img.shields.io/badge/Go-1.27-00ADD8) ![Python](https://img.shields.io/badge/Python-3.11%2B-3776AB) ![Next.js](https://img.shields.io/badge/Next.js-16-000000) ![Postgres](https://img.shields.io/badge/Postgres-16%20%2B%20PostGIS-4169E1)

> [!IMPORTANT]
> **Early stage: the platform cannot answer a phone call yet.** The rating logic, shop records (CRM), the number pool
> logic and parts of the public website work. The phone apps are stubs. Call handling, speech models, notifications
> and the soundbox are not built.
> See [Project status](#project-status).

**Contents:** [What it is](#what-it-is) · [Why](#why) · [How ratings work](#how-ratings-work) ·
[Number pool](#shared-number-pool) · [Architecture](#architecture) · [Project status](#project-status) · [How we build it](#how-we-build-it) ·
[Run it](#run-it) · [Keys and settings](#keys-and-settings) · [Web interfaces and ports](#web-interfaces-and-ports) ·
[Test it](#test-it) · [Troubleshooting](#troubleshooting) · [Security](#security-and-privacy) · [Docs](#documentation) · [Licence](#licence)

---

## What it is

The goal: a customer scans a QR code in a shop, calls from the web page or the GloveBox app, and speaks in any
Indian language. Shops share a pool of call numbers instead of each having its own. The apps are also planned to
take voice messages and show rated shops nearby.

| Who | Planned experience |
|---|---|
| **Customer** | Gets answers about hours, stock, price and delivery from the shop's own information. For a complaint, hears a ticket number and receives it by SMS. Is never asked for stars. |
| **Shop owner** | Hears a summary of about 15 seconds on a soundbox: what callers disliked, suggested and liked. **No caller is named.** Follows up by ticket number. |
| **Public** | Browses shops on a map, with ratings that can only come from calls that reached the shop's line. |

## Why

**Who benefits.** India has about 6.3 crore MSMEs, almost all of them micro businesses: kirana stores, mobile and
electronics repair shops, tailors, pharmacies, small appliance dealers and local service providers. The first market
is shops that already use a UPI soundbox and sell products that need after-sales care, a few million businesses.
Each serves dozens to hundreds of regular customers, so a pilot of 1,000 shops would reach a few lakh customers,
many of whom would rather speak than type, in Malayalam, Tamil, Hindi or a mix.

**What changes.** Today complaints arrive as missed calls, WhatsApp messages the owner never reads, or in person at
the busiest hour. Most are forgotten, and the customer quietly goes elsewhere. The aim is that every caller is
answered in their own language, the owner hears what matters while still serving customers, and a branch in the next
town gets the same attention as the main shop.

**How we would know it worked.** A 3-month pilot with 50–100 shops in Kerala and Tamil Nadu, measuring:

- the share of calls handled fully without the owner (target: over 60%)
- the share of complaints closed within 48 hours, against each shop's earlier record
- speech recognition accuracy on real calls in each language, and how often callers repeat themselves
- repeat customers and caller satisfaction, taken from what callers say (there is no spoken star rating)
- whether owners keep paying after the free period

**Main risks.** Connecting a pool of ordinary mobile SIMs to servers usually needs SIM gateways, which Indian
telecom rules generally restrict without a licence. Get telecom legal advice before buying numbers or gateways. Speech recognition may fail on noisy phone audio, strong accents and mixed-language speech, and the
rating model may misread what callers meant. If callers feel misunderstood, trust falls faster than with no system.
The plan: read back every number and name, offer the keypad, save the raw message after two failed attempts, and
test on real, consented shop calls in each dialect before launch. The second risk is cost: running models on every
call must stay near the price of a soundbox rental.

*The pilot size, locations and 60% target are suggestions. Check the MSME figure against the latest MSME Ministry
data before quoting it.*

## How ratings work

```mermaid
flowchart LR
  W["Caller's words"] --> X["Extractor<br/>rating 1-5 + liked / disliked / suggested"]
  X --> G{"Genuine call?<br/>enough confidence?"}
  G -- no --> N["No vote"]
  G -- yes --> V["One vote per caller per shop"]
  V --> R["Shop rating<br/>public after 5 callers"]
  X --> O["Anonymous summary for the owner"]
```

| Rule | Detail |
|---|---|
| Source | Only what the caller said. No star or keypad rating. |
| Evidence | A rating counts only if the caller also liked or disliked something. Plain questions and lone suggestions do not vote. |
| Repeat callers | One number, one vote per shop. That caller's newer calls weigh more (90-day half-life). |
| Publication | At least **5 different callers** with an opinion. The rating is pulled toward 3.5 while votes are few. |
| Fake-review checks | Staff numbers, calls under 20 s and silent calls are excluded. Bursts of new callers, top praise across one owner's branches and flagged numbers lose weight. Nothing flags numbers yet. |
| Owner summary | Per call and per day. Never a name or number. A small shop may still recognise someone from what they said. |
| Public view | Planned to show aggregates only. Transcripts and recordings are never public. |

**Two extractors** sit behind the same interface:

| `FEEDBACK_BACKEND` | What it is | State |
|---|---|---|
| `fake` (default) | Keyword rules for short sentences in English, Hindi, Tamil and Malayalam | Meets 20 of 32 smoke-test samples. **Not fit for real ratings.** |
| `bedrock` | Claude Haiku 4.5 on Amazon Bedrock, India-only profile | **Never run successfully against AWS.** Tested only with a stand-in. |

## Shared number pool

Shops get no number of their own. The platform plans to hold about 1,000 numbers and lend one for each call
([ADR 0014](docs/adr/0014-number-pool.md)).

| Step | Rule |
|---|---|
| Customer taps **Call** | The free number used least recently is linked to that shop |
| Waiting | The customer is asked to start the call within 30 seconds. The link is withdrawn at 35 |
| Call in progress | The first call holds the line. It ends the link when it ends |
| Any other call | Calls to an unlinked or busy number are told to scan the shop's QR code and call again |
| Limits | 5 taps per browser in 10 minutes, 30 per shop per minute. A lost end signal frees the line after 30 minutes |

The logic and its gRPC API work in the CRM service. **It is not connected** to the web call page, the apps or a
telephony gateway, and the spoken prompt is written in English only.

## Architecture

Solid lines work today. Dotted lines are planned.

```mermaid
flowchart TB
  S["QR scan"] --> WP["Web call page"]
  S -.-> APP["Android / Apple app"]
  C["Customer call"] -.-> GW[gateway] -.-> OR[orchestrator]
  OR -.-> ML["ML pods: denoise, VAD, LID, ASR, LLM, TTS"]
  OR -.-> NLU["nlu: ExtractFeedback"]
  OR -.-> CRM["crm: shops, tickets, FAQ, number pool"]
  OR -.-> RV["reviews: scoring, fraud checks, summaries"]
  RV --> CRM
  CRM --> PG[("Postgres + PostGIS")]
  RV --> PG
  RV -.-> NT["notifier: soundbox, SMS, WhatsApp"]
  RV -.-> CA[catalog-api] -.-> WEB["Public website"]
```

| Layer | Technology |
|---|---|
| Services | Go, gRPC, Protocol Buffers (`buf`) |
| Language processing | Python gRPC servers. ONNX Runtime is planned; the Haiku rater is a hosted exception. |
| Data | Postgres 16 with row-level security. Redis, NATS and S3-style storage run locally but **no service uses them yet**. |
| Web | React 19, Next.js 16, Tailwind CSS 4, MapLibre with OpenStreetMap tiles. Shared theme, components and SVG icons in `WebFrontend/ui` |
| Phone apps | Kotlin with Jetpack Compose (Android), SwiftUI (Apple). App ID `com.bytetale.glovebox` |
| Deploy | Docker Compose (local), Helm (cloud, not yet installed on a cluster) |

```text
Backend/        proto/ (gRPC contracts), gen/ (generated Go), libs/go/, services/, ml/ (Python pods),
                models/, scripts/, eval/
WebFrontend/    catalog (public site), vendor (shop owner), ui (shared theme and icons)
Android/        Kotlin + Jetpack Compose app (stub)
Apple/          SwiftUI app (stub, never built)
deploy/         Helm, AWS policy, configs      docs/        plan, status, decision records
device/         soundbox (placeholder)         tests/e2e/   end-to-end calls (placeholder)
```

## Project status

| Part | State |
|---|---|
| Review scoring, fraud checks, owner summaries | ✅ Working logic. Summaries are English template text; nothing speaks or delivers them. |
| CRM: shop routing, tickets, FAQ answers, staff numbers | ✅ Working logic over gRPC. No REST API or login. |
| Number pool | 🟡 Logic and gRPC API work. Not connected to the web page, apps or a phone network |
| Feedback extractor | 🟡 Keyword fake works. Haiku rater untested on AWS. |
| Public website | 🟡 Four languages, SEO files, QR call page with app buttons, using **two sample shops** |
| Shop-owner web app | ⚪ Dashboard preview with made-up data, not connected |
| Android app | 🟡 Stub: scan, call, record a voice message, shops by distance. **Sample shops; messages are not sent** |
| Apple app | ⚪ Same stub written, **never built or run** |
| gateway, orchestrator, notifier, catalog-api | ⚪ Health checks only |
| Speech models (VAD, denoise, language ID, ASR, TTS, LLM) | ⚪ Health checks only |
| Soundbox firmware, end-to-end demo calls | ⚪ Not started |

Details and test evidence: [docs/STUB_STATUS.md](docs/STUB_STATUS.md). It is a running log, so later sections
update earlier ones.

---

## How we build it

### Method
1. **Plan first.** [docs/PLAN.md](docs/PLAN.md) turns the brief ([PROMPT.md](PROMPT.md)) into components, data
   model, tests and milestones.
2. **Record decisions.** Product and architecture choices go in [docs/adr/](docs/adr/). A changed decision gets a
   new record that replaces the old one.
3. **Contracts before code.** Services agree on `Backend/proto/` first. `make proto` generates the Go code, and the Python
   code for the NLU pod.
4. **Stub, then replace.** A *stub* has the real interface, a predictable fake backend and passing tests. Real
   models replace fakes behind the same interface.
5. **Fail closed.** If the shop directory is down, no rating is produced. If the model fails, no rating is guessed.
   A service refuses a database login that could bypass tenant isolation.
6. **Test the tests.** For critical rules we broke the code or schema on purpose and checked that tests failed. The
   200-call rating sample was also compared with a separate one-off implementation, which is not committed.
7. **Say what is unproven.** The status log lists what has only been tested against fakes.

### What has been built, in order

| Step | Result |
|---|---|
| 1. Plan | Components, data model, rating method, milestones |
| 2. Scaffold (M0) | Go workspace, gRPC contracts, Python pods, two Next.js apps, Compose, Helm, CI file |
| 3. QR and test page | Scan → call page → phone dialer; a `/test` page that is off by default |
| 4. Reviews | Scoring, one vote per caller, fraud rules, anonymous owner summaries |
| 5. Ratings from text | No rating question; the score comes from the caller's words |
| 6. CRM and database | Tenant isolation, tickets, exact FAQ answers, durable ratings |
| 7. Haiku rater | Bedrock India-only extractor and a 32-sample evaluation script |
| 8. Web redesign | Shared Tailwind theme, components and SVG icons |
| 9. Number pool | Shared call numbers lent for one call at a time |
| 10. Folder split | `Backend/` and `WebFrontend/` |
| 11. Phone apps | App buttons on the call page, Android stub, Apple stub (not built) |

### What comes next
The original build order is *models and evaluation → orchestrator → gateway → CRM → notifier → device*. Reviews and
CRM, the number pool and the app stubs were built early because they need no GPU or phone provider.

| Still to build | Needs |
|---|---|
| Speech models, export and parity scripts, accuracy reports | GPU; access to gated Hugging Face models |
| Call state machine, then phone media gateway | An Exotel or Plivo account for the gateway |
| Notifier, owner app, soundbox firmware | SMS/WhatsApp provider; ESP32 hardware |
| `catalog-api` feeding the website and apps, including nearby shops | Nothing external |
| Number pool on the call page and in the apps | A server route between them and the CRM; for real calls, a legal way to get the numbers |
| Voice messages from the apps | An upload API. Before one can count toward a rating, a way to verify the sender's phone number ([ADR 0015](docs/adr/0015-layout-and-phone-apps.md)) |
| First Apple build; testing both apps on real phones | A Mac with Xcode; physical phones |
| App Links and universal links; store release | A web domain, signing keys, an Apple developer team |
| Login for APIs, DPDP data erasure, cloud rollout | Legal review; a cloud account |

### Key decisions

| Decision | Reason |
|---|---|
| One vote per number per shop | Repeat calls cannot flood a rating |
| Ratings from the caller's words | Product choice; the extractor's accuracy therefore needs proof before launch |
| Summaries never name the caller | Lets callers speak honestly |
| QR leads to a normal phone call | A browser call has no caller ID, so one-number-one-vote would fail |
| Shops share a pool of numbers | No number per shop; the QR tap says which shop a call is for |
| Native phone apps | Kotlin for Android and Swift for Apple |
| FAQ answers need an exact match of key words | A near match could give one product's price for another |
| Haiku 4.5, not 5.5 | When checked on 2026-11-29, AWS listed 5.5 as global routing only from Mumbai ([ADR 0012](docs/adr/0012-bedrock-haiku-rating.md)) |
| Search rating markup is off | Scores are AI-inferred; search engines' review rules need checking first |

### How a build works

| Command | What happens |
|---|---|
| `make proto` | `buf` generates Go code; `grpc_tools` generates the NLU Python code. Commit both. |
| `make up` | Docker builds one image per Go service from `Backend/services/Dockerfile`, one per Python pod from `Backend/ml/Dockerfile` and one per web app from `WebFrontend/Dockerfile`; runs database migrations; waits for health checks. |
| `make build-web` | Production build of both Next.js apps |
| `make lint` | `buf`, `gofmt`, `go vet`, staticcheck, ruff, Helm lint and manifest validation |
| `make test` | Go tests against a throwaway Postgres, Python tests, web tests and type check |

CI is defined in [.github/workflows/ci.yml](.github/workflows/ci.yml). **Its results on GitHub have not been checked,** and it does not build the Android or Apple app.

**To add a change:** edit `Backend/proto/` if the interface changes → `make proto` → write the code and tests →
`make lint test` → update the plan, status or a decision record.

---

## Run it

### Requirements

| To… | You need |
|---|---|
| Run the stack | Linux (tested), Docker with Compose, GNU Make |
| Also develop and test | Go 1.27, [uv](https://docs.astral.sh/uv/), Node.js 22 or later (24 recommended) |
| Build the Android app | JDK 21 and an Android SDK with platform 37 |
| Build the Apple app | A Mac with Xcode and XcodeGen |

`buf`, Helm, kubeconform and staticcheck are downloaded on first use with `go run`.

### Quick start
**No API keys are needed.** From the project folder:

```bash
make up
```

Then open <http://localhost:3000>. The first run downloads and builds many images.

| Command | Does |
|---|---|
| `make ps` | Show container status |
| `docker compose logs -f reviews crm ml-nlu` | Follow logs |
| `make down` | Stop the stack. Database data is kept in a Docker volume. |

### Web app development with live reload
Use this instead of the web containers. If the stack is running, stop them first so ports 3000 and 3001 are free:
`docker compose stop web-catalog web-vendor`.

```bash
cd WebFrontend && nvm use && npm ci && npm run dev -w catalog
```

For the owner app, replace `catalog` with `vendor`.

### Phone apps
The Android app builds with JDK 21 and an Android SDK (platform 37):

```bash
cd Android && ANDROID_HOME=$HOME/Android/Sdk ./gradlew :app:testDebugUnitTest :app:assembleDebug
```

The Apple app needs a Mac with Xcode and XcodeGen. It has not been built yet.
See [Android/README.md](Android/README.md) and [Apple/README.md](Apple/README.md).

Both apps use built-in sample shops and need no running server.

---

## Keys and settings

| Scenario | Keys needed |
|---|---|
| Local stack and tests with the keyword fake | **None** |
| Haiku rating | AWS credentials for Amazon Bedrock |
| Phone calls, SMS, WhatsApp, speech models | Nothing to enter yet: **those integrations are not built** |

To change settings, copy the example file. Compose reads `.env`, which Git ignores.

```bash
cp .env.example .env
```

### Settings

| Variable | Default | Purpose |
|---|---|---|
| `POSTGRES_PASSWORD` | local value | Database owner password. Takes effect when the database is first created. |
| `CRM_DB_PASSWORD`, `REVIEWS_DB_PASSWORD` | local values | Restricted service logins. Set when each login is first created. |
| `CALLER_HASH_KEY` | **local-only** key | Hashes phone numbers. Changing it breaks matching of returning callers and staff. |
| `PHONE_ENC_KEY` | **local-only** key | Encrypts stored phone numbers. Changing it makes stored numbers unreadable. |
| `FEEDBACK_BACKEND` | `fake` | `fake` or `bedrock` |
| `BEDROCK_REGION` | `ap-south-1` | `ap-south-1` or `ap-south-2` |
| `BEDROCK_MODEL_ID` | empty | Empty means `in.anthropic.claude-haiku-4-5-20251001-v1:0` |
| `SITE_URL` | `http://localhost:3000` | Public address, used in links and QR codes |
| `SITE_INDEXABLE` | `false` | Search indexing. Stays blocked while the site shows sample data. |
| `MAP_TILE_URL` | OpenStreetMap | Use your own tile provider in production |
| `TEST_PAGE_ENABLED` | `false` | Turns on `/test`. Never in production. |
| `TEST_CALL_NUMBER` | empty | A number **you own**, as `+91…`, that test call buttons dial |
| `CATALOG_WEB_BIND` | `127.0.0.1` | `0.0.0.0` lets other devices reach the website |
| `ANDROID_CERT_SHA256` | empty | Android signing fingerprint. Serves `/.well-known/assetlinks.json` |
| `APPLE_TEAM_ID` | empty | Apple team ID. Serves `/.well-known/apple-app-site-association` |
| `ANDROID_STORE_URL`, `APPLE_STORE_URL` | empty | `https` store pages for the "Get the app" link |
| `*_PORT` | see below | Change a host port if it is taken |

To generate a real encryption or hash key (use a different one for each):

```bash
openssl rand -base64 32
```

### AWS setup for Haiku (optional, billed)
1. In the Bedrock console, enable access to Claude Haiku 4.5.
2. Create an identity with [deploy/aws/bedrock-haiku-policy.json](deploy/aws/bedrock-haiku-policy.json), replacing
   `ACCOUNT_ID`. The policy has not been tested against AWS.
3. Create a local profile, here called `voicecrm-haiku`, with region `ap-south-1`:

```bash
aws configure --profile voicecrm-haiku
```

4. Run the 32 made-up samples. This sends billed requests:

```bash
(cd Backend/ml && AWS_PROFILE=voicecrm-haiku uv run python ../scripts/eval_feedback.py --backend bedrock --confirm-billing)
```

**To use Haiku inside the Compose stack:** containers do not read `~/.aws` or `AWS_PROFILE`. Export
`AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY` and, for temporary credentials, `AWS_SESSION_TOKEN` (or
`AWS_BEARER_TOKEN_BEDROCK`) in your shell, set `FEEDBACK_BACKEND=bedrock` in `.env`, then run `make up`. Prefer
temporary credentials. Never commit keys. In the cloud, use an IAM role.

---

## Web interfaces and ports

| Web page | Address | What you see |
|---|---|---|
| **Public website** | <http://localhost:3000> | Redirects to your language: `/en`, `/hi`, `/ta`, `/ml` |
| Sample shop | <http://localhost:3000/en/s/sample-appliance-care-kochi> | A fictional shop with sample ratings |
| How ratings work | <http://localhost:3000/en/how-ratings-work> | Public explanation |
| QR scan link | <http://localhost:3000/q/demo2kc> | Redirects to the call page, with a call button and a button for the app on your phone (both apps on a computer) |
| App link files | `/.well-known/…` | **404 until the app settings are filled in** |
| Manual test page | <http://localhost:3000/test> | **404 unless enabled** |
| AI and search files | `/llms.txt`, `/robots.txt`, `/sitemap.xml` | Crawling is blocked by default |
| **Shop-owner app** | <http://localhost:3001> | Dashboard preview with made-up sample data; not connected |
| Design system | <http://localhost:3001/design> | Colours, gradients, type, components and all icons |
| Jaeger | <http://localhost:16686> | Tracing UI; services send no traces yet |

| Service | HTTP health | gRPC | `.env` port variables |
|---|---|---|---|
| gateway | 8081 | — | `GATEWAY_PORT` |
| orchestrator | 8082 | — | `ORCHESTRATOR_PORT` |
| crm | 8083 | 9083 | `CRM_PORT`, `CRM_GRPC_PORT` |
| reviews | 8084 | 9084 | `REVIEWS_PORT`, `REVIEWS_GRPC_PORT` |
| catalog-api | 8085 | — | `CATALOG_API_PORT` |
| notifier | 8086 | — | `NOTIFIER_PORT` |
| catalog web | 3000 | — | `CATALOG_WEB_PORT` (also update `SITE_URL`) |
| vendor web | 3001 | — | `VENDOR_WEB_PORT` |
| Jaeger | 16686 | — | `JAEGER_UI_PORT` |

Go services answer `/healthz` and `/readyz`; web apps answer `/api/healthz`. A healthy status on the placeholder
services only means the process is up. Postgres and the ML pods are not published to your computer.

---

## Test it

### 1. Automated checks
If you use nvm, select Node first (`nvm use 24`). Docker must be running.

```bash
make lint test build-web
```

| Target | Covers |
|---|---|
| `make test-go` | Go tests with a throwaway Postgres: scoring properties, fraud rules, tenant isolation, CRM, storage |
| `make test-ml` | Pod health, fake extractor, Haiku client against a stand-in (nothing sent to AWS), model registry |
| `make test-web` | SEO output, language selection, QR flow, app links, test-page gate, type check |
| `cd Backend/ml && uv run python ../scripts/eval_feedback.py --backend fake` | 32 samples on the keyword fake (expect misses) |

Plain `go test` skips database tests; use `make test-go`. There are no browser (Playwright) or load tests yet. `make test` does not cover the phone apps. Android has its own
command under [Phone apps](#phone-apps); for Apple, see [Apple/README.md](Apple/README.md).

### 2. Manual QR test with a phone
This checks **scan → call page → phone dialer**. The platform does not answer the call, and the number pool is not
used. The app buttons on the page need the matching app already installed.

1. In `.env`, set:

| Setting | Value |
|---|---|
| `TEST_PAGE_ENABLED` | `true` |
| `TEST_CALL_NUMBER` | a number you own, such as `+91XXXXXXXXXX` |
| `SITE_URL` | `http://<this computer's LAN IP>:3000` |
| `CATALOG_WEB_BIND` | `0.0.0.0` |

2. Run `make up`.
3. Open `<SITE_URL>/test`, then scan a QR code with a phone on the same Wi-Fi. Your firewall must allow port 3000.

Anyone who can reach the page sees your test number. Set the values back afterwards and run `make up` again.
Testing from outside your network needs your own HTTPS tunnel or staging server.

### 3. API walkthrough: words → rating → shop score
With the stack running on default ports and `FEEDBACK_BACKEND=fake`, run these blocks **in order in one Bash
terminal** from the project folder. Needs Go and Python 3; uses GNU `date`. Each run creates new demo records in
your local database.

**Define helpers:**

```bash
grpc() { go run github.com/fullstorydev/grpcurl/cmd/grpcurl@v1.9.3 -plaintext -import-path Backend/proto -proto "voicecrm/v1/$1.proto" -d "$4" "127.0.0.1:$2" "voicecrm.v1.$3"; }
field() { python3 -c "import sys,json; print(json.load(sys.stdin)['$1'])"; }
```

**Create a shop, an FAQ and a complaint ticket:**

```bash
VENDOR=$(grpc crm 9083 CrmAdminService/CreateVendor '{"name":"Demo Stores","default_lang":"en"}' | field vendorId)
BRANCH=$(grpc crm 9083 CrmAdminService/CreateBranch "{\"vendor_id\":\"$VENDOR\",\"name\":\"Main\"}" | field branchId)
grpc crm 9083 CrmAdminService/CreateFaq "{\"vendor_id\":\"$VENDOR\",\"lang\":\"en\",\"questions\":[\"What is the price of a mixer?\"],\"answer\":\"The mixer is 2500 rupees.\"}"
grpc crm 9083 CrmService/CreateTicket "{\"vendor_id\":\"$VENDOR\",\"branch_id\":\"$BRANCH\",\"call_id\":\"demo-$VENDOR\",\"kind\":\"complaint\",\"product\":\"mixer\",\"issue\":\"not working\"}"
```

**Ask about a saved product, then an unsaved one.** The second returns `{}`, meaning "I'll check with the owner":

```bash
grpc crm 9083 CrmService/AnswerFromKnowledgeBase "{\"vendor_id\":\"$VENDOR\",\"lang\":\"en\",\"question\":\"what is the price of the mixer\"}"
grpc crm 9083 CrmService/AnswerFromKnowledgeBase "{\"vendor_id\":\"$VENDOR\",\"lang\":\"en\",\"question\":\"what is the price of the grinder\"}"
```

**Send five callers' words through the extractor into reviews:**

```bash
i=0
for TEXT in "The staff were very helpful." "आपकी सेवा बहुत अच्छी है।" "உங்கள் சேவை ரொம்ப நல்ல." "നിങ്ങളുടെ സേവനം വളരെ നല്ലതാണ്." "The price is too expensive."; do
  i=$((i+1))
  FEEDBACK=$(docker compose exec -T -w /app ml-nlu python -c '
import json, sys, grpc, common
from google.protobuf.json_format import MessageToDict
from voicecrm.v1 import nlu_pb2, nlu_pb2_grpc
stub = nlu_pb2_grpc.NluServiceStub(grpc.insecure_channel("127.0.0.1:50051"))
reply = stub.ExtractFeedback(nlu_pb2.ExtractFeedbackRequest(transcript=sys.argv[1]), timeout=20)
print(json.dumps(MessageToDict(reply, preserving_proto_field_name=True)))' "$TEXT")
  REQUEST=$(python3 -c '
import json, sys, time
f = json.loads(sys.argv[1])
keep = ("opinions", "rating", "rating_confidence", "rated_by")
print(json.dumps({**{k: f[k] for k in keep if k in f}, "call_id": f"{sys.argv[2]}-{sys.argv[3]}",
  "branch_id": sys.argv[2], "caller_hash": "demo-caller-" + sys.argv[3], "call_seconds": 60,
  "had_speech": True, "at_ms": int(time.time() * 1000) - 60000}))' "$FEEDBACK" "$BRANCH" "$i")
  grpc reviews 9084 ReviewsService/SubmitSignal "$REQUEST"
done
```

Each reply shows whether the call counted and what the owner would hear.

**See the public rating and today's owner summary:**

```bash
grpc reviews 9084 ReviewsService/GetBranchRating "{\"branch_id\":\"$BRANCH\"}"
grpc reviews 9084 ReviewsService/GetDailyDigest "{\"branch_id\":\"$BRANCH\",\"date\":\"$(TZ=Asia/Kolkata date +%F)\"}"
```

With the keyword fake, expect 5 votes and a rating of about 3.7. These ratings do not appear on the website yet.

---

## Troubleshooting

| Problem | Fix |
|---|---|
| `Node 22+ is required` | `nvm use 24` |
| Port already in use | Set the matching `*_PORT` in `.env`, then `make up` |
| `/test` shows 404 | Set `TEST_PAGE_ENABLED=true` in `.env`, then `make up` |
| Phone cannot open the QR link | Set `SITE_URL` to the LAN IP and `CATALOG_WEB_BIND=0.0.0.0`; check the firewall |
| No map | The browser needs WebGL2; the shop list still works |
| A service is unhealthy | `docker compose logs <service>` |
| Changed a database password, now login fails | Passwords are set at first creation. Change it in Postgres, or restore the old value. |
| Bedrock `ProfileNotFound` / `NoCredentials` | Create the profile on this machine and user; check `aws configure list-profiles` |
| Bedrock `UnrecognizedClientException` | AWS does not recognise the credentials |
| Bedrock `ExpiredTokenException` | Refresh temporary credentials |
| Bedrock `AccessDeniedException` | Check the IAM policy and Bedrock model access |
| Bedrock `ThrottlingException` | Wait and retry |

## Security and privacy

> [!WARNING]
> **Do not expose this stack to the internet.** The CRM and reviews gRPC ports have no login: anyone who reaches
> them can choose any shop, submit ratings, list caller hashes, or add and reserve pool numbers. Compose uses development passwords and keys.

- Postgres row-level security separates shops' CRM data. It does not protect against a client of the open gRPC port.
- Stored caller numbers are encrypted, and vendor ticket lists contain no caller name or number.
- With Bedrock, phone-like digit runs are hidden before sending. **Names and spoken-out numbers are not.** The
  model is told not to repeat them in summaries, which is untested.
- Before real calls: legal review (DPDP Act, call-recording notice, AWS processing), native-speaker review of
  Hindi, Tamil and Malayalam text, and accuracy testing on consented calls.
- Data erasure, consent records and retention jobs are not built.
- `Backend/models/registry.yaml` lists planned models; no licence there is verified.

## Documentation

| Document | Contents |
|---|---|
| [PROMPT.md](PROMPT.md) | Original product brief. Later decision records override parts of it. |
| [docs/PLAN.md](docs/PLAN.md) | Design, tests and milestones, including parts not yet built |
| [docs/STUB_STATUS.md](docs/STUB_STATUS.md) | What is built and how it was checked |
| [docs/DEVELOPMENT.md](docs/DEVELOPMENT.md) | Developer notes |
| [docs/adr/](docs/adr/) | Decision records. 0011 replaces 0002 and 0010; 0012 changes how 0011 computes the score. 0014 covers the number pool, 0015 the folders and apps. |
| [Backend/proto/voicecrm/v1/](Backend/proto/voicecrm/v1/) | API contracts |
| [Android/](Android/README.md), [Apple/](Apple/README.md) | Phone apps |

## Licence

**Copyright © 2026 binrebin. All rights reserved.** This is proprietary software, not open source. The code is
public to read, but using, changing, sharing or hosting it needs written permission. Third-party libraries, models
and map data keep their own licences. See [LICENSE](LICENSE).

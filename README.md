# GloveBox

**A voice-first customer platform for Indian small businesses, with shop ratings that come from real phone calls.**

GloveBox was first called VoiceCRM. Code, package, container and Helm chart names still use `voicecrm`.

![Go](https://img.shields.io/badge/Go-1.27.4-00ADD8) ![Python](https://img.shields.io/badge/Python-3.11%2B-3776AB) ![Next.js](https://img.shields.io/badge/Next.js-16-000000) ![Postgres](https://img.shields.io/badge/Postgres-16%20%2B%20PostGIS-4169E1)

> [!IMPORTANT]
> **Early stage: the platform cannot answer a phone call yet.** You can run the shop records, ratings, public
> website, owner website, delivery rules and call logic. The call logic works on **typed text**. No phone gateway,
> speech models, real message sender or soundbox is built, and it is **not safe to put on the internet**.

**Run:** [Quick start](#quick-start) · [Try it end to end](#try-it-end-to-end) · [Web pages and ports](#web-pages-and-ports) ·
[Settings](#settings) · [Develop](#develop) · [Test](#test) · [Deploy](#deploy) · [Troubleshooting](#troubleshooting)

**Understand:** [What it is](#what-it-is) · [How ratings work](#how-ratings-work) · [Architecture](#architecture) ·
[Project status](#project-status) · [Security](#security-and-privacy) · [Docs](#documentation) · [Licence](#licence)

---

## Quick start

### What you need

| To… | You need |
|---|---|
| Run the stack | Linux (tested), Docker with Compose, GNU Make |
| Follow [Try it end to end](#try-it-end-to-end) | Also Go 1.27.4 or later (an older Go downloads it automatically), Python 3, `curl` |
| Develop and test | Also [uv](https://docs.astral.sh/uv/) and Node.js 22 or later (24 recommended) |
| Build the phone apps | Android: JDK 21 and an Android SDK with platform 37. Apple: a Mac with Xcode and XcodeGen |

**No API keys or accounts are needed.** Run every command from the project folder.

### Start

```bash
make up
```

The first run downloads and builds many images. The command returns when the services with health checks are
healthy. Then open:

| Page | Address |
|---|---|
| Public website, with two **sample** shops | <http://localhost:3000> |
| QR scan of a sample shop | <http://localhost:3000/q/demo2kc> |
| Shop-owner sign-in | <http://localhost:3001> |

The sample shops have no phone number, so they cannot be called. To see your own shop, sign in as its owner and make
a call, follow [Try it end to end](#try-it-end-to-end).

### Everyday commands

| Command | Does |
|---|---|
| `make help` | List every command |
| `make up` | Build, start and wait until healthy. `make up S="crm reviews"` limits it to some services |
| `make ps` | Show container status |
| `make logs S="crm reviews notifier"` | Follow logs; leave out `S` for all |
| `make restart S=crm` | Restart without rebuilding. After changing code or `.env`, use `make up` |
| `make down` | Stop. The database is kept |
| `make clean-data CONFIRM=yes` | **Delete** the local database and other volumes |

Services restart on their own after a crash or reboot until you run `make down`.

---

## Try it end to end

This takes you from an empty database to a listed shop, an owner, a call and a rating. It uses **test mode**, which
turns on live website data, number reservation, the typed-call simulator and fast delivery. It writes demo records.
No real call is made and no message leaves your computer.

Run the blocks **in order, in one Bash terminal**.

### 1. Start in test mode

```bash
make smoke-up
```

To run all of this automatically, with security checks too, use `make smoke`.

### 2. Define helpers

```bash
# Every server call needs a token. These read the running stack's.
config() { docker compose config --format json | python3 -c "import sys,json; print(json.load(sys.stdin)['services']['$1']['environment']['$2'])"; }
ADMIN=$(config crm TOKEN_ADMIN); CALLS=$(config orchestrator SERVICE_TOKEN)
# grpc FILE PORT SERVICE/METHOD JSON [calls]   - "calls" uses the call flow's token instead of the operator's.
grpc() { local t=$ADMIN; [ "$5" = calls ] && t=$CALLS; go run github.com/fullstorydev/grpcurl/cmd/grpcurl@v1.9.3 -plaintext -H "authorization: Bearer $t" -import-path Backend/proto -proto "voicecrm/v1/$1.proto" -d "$4" "127.0.0.1:$2" "voicecrm.v1.$3"; }
field() { python3 -c "import sys,json; print(json.load(sys.stdin)['$1'])"; }
```

### 3. Create a shop and list it

```bash
VENDOR=$(grpc crm 9083 CrmAdminService/CreateVendor '{"name":"Demo Stores","default_lang":"en"}' | field vendorId)
BRANCH=$(grpc crm 9083 CrmAdminService/CreateBranch "{\"vendor_id\":\"$VENDOR\",\"name\":\"Demo Stores\",\"category\":\"Appliance repair\"}" | field branchId)
grpc crm 9083 CrmAdminService/CreateFaq "{\"vendor_id\":\"$VENDOR\",\"lang\":\"en\",\"questions\":[\"What is the price of a mixer?\"],\"answer\":\"The mixer is 2500 rupees.\"}"
SLUG=$(grpc crm 9083 CrmAdminService/SetBranchListing "{\"vendor_id\":\"$VENDOR\",\"branch_id\":\"$BRANCH\",\"listed\":true,\"locality\":\"Kochi\",\"region\":\"Kerala\",\"lat\":9.93,\"lng\":76.26,\"languages\":[\"en\",\"ml\"]}" | field slug)
# The public catalog is cached for 15 seconds, so wait until the shop appears.
for _ in $(seq 20); do curl -sf "http://localhost:8085/v1/shops/$SLUG" >/dev/null && break; sleep 2; done
echo "Shop page: http://localhost:3000/en/s/$SLUG"
```

Open the address it prints.

### 4. Create the shop owner

```bash
OWNER="demo-owner-$(date +%s)"
PASSWORD=$(grpc crm 9083 CrmAdminService/SetOwnerAccess "{\"vendor_id\":\"$VENDOR\",\"username\":\"$OWNER\"}" | field password)
echo "Sign in at http://localhost:3001 as $OWNER with password $PASSWORD"
```

The password is shown only here. Running `SetOwnerAccess` again resets it and signs the owner out; adding
`"revoke":true` removes the account.

### 5. Make a call (typed)

A call needs a number from the shared pool, linked to the shop for 35 seconds. **Run this whole block at once.** It
adds a test number, reserves one as the web page's **Call** button does, then "calls" it.

```bash
grpc routing 9083 CallRoutingService/AddPoolNumbers "{\"numbers\":[\"+9199$(date +%s | tail -c 9)\"]}"
NUMBER=$(curl -sS -X POST -H 'Content-Type: application/json' -d '{}' "http://localhost:3000/api/reserve/$SLUG" | field number)
curl -sS -X POST -H 'Content-Type: application/json' http://localhost:8082/v1/sim/call -d "{\"poolNumber\":\"$NUMBER\",\"callerNumber\":\"+919800000001\",\"seconds\":60,\"turns\":[\"What is the price of a mixer?\",\"My mixer is broken, this is urgent\",\"The staff were very helpful.\"]}" | python3 -m json.tool
```

The reply shows what the platform said: the recording notice, the FAQ answer word for word, and a ticket number.
Within a few seconds the owner's page (reload it) shows an **urgent** alert. It does not repeat what the caller said.

If you see `KeyError: 'number'`, the reservation was refused; `curl` it again without `| field number` to see why. A
browser or address may reserve 5 times in 10 minutes.

### 6. Add five callers, for a rating and a daily summary

A rating is public after 5 callers, and a day's summary needs at least 3. These five are dated two days ago, because
a summary is only sent for a complete day.

```bash
PAST_MS=$(( ($(date +%s) - 2*24*60*60) * 1000 )); PAST_DAY=$(TZ=Asia/Kolkata date -d '2 days ago' +%F)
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
import json, sys
f = json.loads(sys.argv[1])
keep = ("opinions", "rating", "rating_confidence", "rated_by")
print(json.dumps({**{k: f[k] for k in keep if k in f}, "call_id": f"{sys.argv[2]}-{sys.argv[3]}",
  "branch_id": sys.argv[2], "caller_hash": "demo-caller-" + sys.argv[3], "call_seconds": 60,
  "had_speech": True, "at_ms": int(sys.argv[4])}))' "$FEEDBACK" "$BRANCH" "$i" "$PAST_MS")
  grpc reviews 9084 ReviewsService/SubmitSignal "$REQUEST" calls
done
```

```bash
grpc reviews 9084 ReviewsService/GetBranchRating "{\"branch_id\":\"$BRANCH\"}"
grpc reviews 9084 ReviewsService/GetDailyDigest "{\"branch_id\":\"$BRANCH\",\"date\":\"$PAST_DAY\"}"
```

Expect 6 votes (these five and your call). After a few seconds the **shop page shows the rating**, and the owner's
inbox shows the **daily summary**. The ratings come from keyword rules, not a model.

### 7. Go back to normal mode

```bash
make up
```

This restores the sample website, unless your `.env` turns test settings on. Your demo records stay in the database.

---

## Web pages and ports

| Web page | Address | What you see |
|---|---|---|
| **Public website** | <http://localhost:3000> | Redirects to your language: `/en`, `/hi`, `/ta`, `/ml` |
| How ratings work | <http://localhost:3000/en/how-ratings-work> | Public explanation |
| QR scan link | `http://localhost:3000/q/<code>` | The shop's call page. It offers a call button only for a shop with a number, with the pool on, or in manual test mode |
| **Shop-owner app** | <http://localhost:3001> | Sign-in, then your shop's inbox and tickets |
| Design system | <http://localhost:3001/design> | Colours, type, components and icons |
| Manual test page | <http://localhost:3000/test> | **404 unless enabled** |
| AI and search files | `/llms.txt`, `/robots.txt`, `/sitemap.xml` | Crawling is blocked by default |
| App link files | `/.well-known/…` | **404 until the app settings are filled in** |
| Jaeger | <http://localhost:16686> | Tracing UI; services send no traces yet |

| Service | HTTP | gRPC | Port settings |
|---|---|---|---|
| gateway | 8081 | — | `GATEWAY_PORT` |
| orchestrator | 8082 (typed-call simulator in test mode) | — | `ORCHESTRATOR_PORT` |
| crm | 8083 (owner API) | 9083 | `CRM_PORT`, `CRM_GRPC_PORT` |
| reviews | 8084 | 9084 | `REVIEWS_PORT`, `REVIEWS_GRPC_PORT` |
| catalog-api | 8085 (public catalog) | — | `CATALOG_API_PORT` |
| notifier | 8086 (owner inbox) | — | `NOTIFIER_PORT` |
| catalog web | 3000 | — | `CATALOG_WEB_PORT` (also update `SITE_URL`) |
| vendor web | 3001 | — | `VENDOR_WEB_PORT` |
| Jaeger | 16686 | — | `JAEGER_UI_PORT` |

Ports are published on this computer only. Postgres and the ML pods are not published. Go services answer
`/healthz` (process alive) and `/readyz` (ready; for CRM, reviews and notifier the database must answer, and for
catalog-api the CRM and reviews must answer). Web apps answer `/api/healthz`. A healthy placeholder service only means the
process is up.

---

## Settings

Defaults work for local use. To change something, copy the example file. Compose reads `.env`, which Git ignores.
Then run `make up`.

```bash
cp .env.example .env
```

> [!NOTE]
> The default tokens, passwords and keys are **public, for local use only**.

**Modes**

| Variable | Default | Purpose |
|---|---|---|
| `CATALOG_API_URL` | empty | Empty shows sample shops. `http://catalog-api:8085` shows the CRM's listed shops |
| `CALL_POOL_ENABLED` | `false` | Number reservation on the call page. No phone gateway answers these numbers |
| `CALL_SIM_ENABLED` | `false` | Typed-call simulator. **It has no login. Local testing only** |
| `NOTIFY_POLL_SECONDS`, `NOTIFY_SUMMARY_SECONDS` | `10`, `3600` | How often the notifier looks for tickets and due summaries |
| `FEEDBACK_BACKEND` | `fake` | `fake` (keyword rules) or `bedrock` (billed) |
| `TEST_PAGE_ENABLED`, `TEST_CALL_NUMBER` | `false`, empty | [Manual phone test](#manual-qr-test-with-a-phone). Never in production |

**Secrets**

| Variable | Purpose |
|---|---|
| `TOKEN_ADMIN`, `TOKEN_ORCHESTRATOR`, `TOKEN_CATALOG_API`, `TOKEN_REVIEWS`, `TOKEN_NOTIFIER` | Server tokens, one per caller, 32+ characters, all different |
| `CATALOG_PROXY_TOKEN` | Lets the website pass a visitor's address for rate limits. Needs a proxy that sets `X-Forwarded-For` |
| `POSTGRES_PASSWORD` | Database owner. Takes effect when the database is first created |
| `CRM_DB_PASSWORD`, `REVIEWS_DB_PASSWORD`, `NOTIFIER_DB_PASSWORD` | Restricted service logins. Set when each login is first created |
| `CALLER_HASH_KEY` | Hashes phone numbers. Changing it breaks matching of returning callers and staff |
| `PHONE_ENC_KEY` | Encrypts stored numbers. Changing it makes them unreadable |

Generate an encryption or hash key (a different one for each) with:

```bash
openssl rand -base64 32
```

**Web and apps**

| Variable | Default | Purpose |
|---|---|---|
| `SITE_URL` | `http://localhost:3000` | Public address, used in links and QR codes |
| `SITE_INDEXABLE` | `false` | Search indexing. Always blocked while showing sample data |
| `MAP_TILE_URL` | OpenStreetMap | Use your own provider in production. Must be `https` |
| `OWNER_COOKIE_SECURE` | `true` | `false` only to test the owner site over plain http from another device |
| `CATALOG_WEB_BIND` | `127.0.0.1` | `0.0.0.0` lets other devices reach the public website |
| `ANDROID_CERT_SHA256`, `APPLE_TEAM_ID` | empty | Serve the app link files |
| `ANDROID_STORE_URL`, `APPLE_STORE_URL` | empty | `https` store pages for "Get the app" |
| `*_PORT` | [see above](#web-pages-and-ports) | Change a host port if it is taken |

### Rating with Claude Haiku (optional, billed)

**It has never run successfully against AWS.** Region and model default to `BEDROCK_REGION=ap-south-1` and the
India-only profile `in.anthropic.claude-haiku-4-5-20251001-v1:0` (`BEDROCK_MODEL_ID`).

1. In the Bedrock console, enable access to Claude Haiku 4.5.
2. Create an identity with [deploy/aws/bedrock-haiku-policy.json](deploy/aws/bedrock-haiku-policy.json), replacing
   `ACCOUNT_ID`. The policy is untested.
3. Create a local profile in `ap-south-1`:

```bash
aws configure --profile voicecrm-haiku
```

4. Run the 32 made-up samples. **This sends billed requests:**

```bash
(cd Backend/ml && AWS_PROFILE=voicecrm-haiku uv run python ../scripts/eval_feedback.py --backend bedrock --confirm-billing)
```

Containers do not read `~/.aws` or `AWS_PROFILE`. To use Haiku in the stack, export `AWS_ACCESS_KEY_ID`,
`AWS_SECRET_ACCESS_KEY` and, for temporary credentials, `AWS_SESSION_TOKEN` (or `AWS_BEARER_TOKEN_BEDROCK`), set
`FEEDBACK_BACKEND=bedrock` in `.env`, then run `make up`. Prefer temporary credentials and never commit keys.

---

## Develop

### Websites with live reload

The websites can run outside Docker and use the services in the running stack. First free their ports:

```bash
docker compose stop web-catalog web-vendor
```

Public website, with sample shops (<http://localhost:3000>). Put `CATALOG_API_URL=http://localhost:8085` before
`npm run dev` for live data:

```bash
cd WebFrontend && nvm use && npm ci && npm run dev -w catalog
```

Owner website (<http://localhost:3001>), in a second terminal:

```bash
cd WebFrontend && nvm use && OWNER_CRM_URL=http://localhost:8083 OWNER_NOTIFIER_URL=http://localhost:8086 npm run dev -w vendor
```

### Phone apps

Android, with the built-in sample shops:

```bash
cd Android && ANDROID_HOME=$HOME/Android/Sdk ./gradlew :app:testDebugUnitTest :app:assembleDebug
```

To read shops from your server in an emulator, add `-PgloveboxApi=http://10.0.2.2:8085`. That path builds and has
unit tests, but has not been run on a device. The Apple app **has never been built**. Voice messages are not sent by
either app. See [Android/README.md](Android/README.md) and [Apple/README.md](Apple/README.md).

### Changing code

Edit `Backend/proto/` first if an interface changes, then run `make proto` and commit the generated code. A new
server method must also be added to that service's `grpcapi/policy.go`, or a test fails. Then write the code and
tests, run `make lint test`, and update the docs or add a decision record.

### Libraries and cleaning

| Command | Does |
|---|---|
| `make outdated` | Show Go, Python and web updates; changes nothing |
| `make vuln` | Check Go and web libraries for known vulnerabilities |
| `make update` (or `update-go`, `update-py`, `update-web`) | Update libraries and lock files. Review the diff, then run `make lint test build-web` |
| `make clean` | Remove build output and caches |
| `make clean-deps` | Remove installed dependencies and downloaded tools |
| `make clean-docker` | Stop the stack and remove its images |
| `make distclean` | All three above. Keeps the database |

None of the clean commands touches `.env` files, `pitch/` or `video/`.

---

## Test

If you use nvm, select Node first (`nvm use 24`). Docker must be running.

```bash
make lint test build-web
```

| Command | Covers |
|---|---|
| `make test-go` | Go tests with a throwaway Postgres: ratings, fraud rules, tenant isolation, tokens, owner sign-in, delivery, call flow |
| `make test-ml` | Fake rater, Haiku client against a stand-in (nothing sent to AWS), model registry |
| `make test-web` | Both websites: languages, SEO, QR flow, live data, sign-in protection, type check |
| `make smoke-up smoke` | The whole running stack, including refused tokens and one owner not seeing another. Writes demo records |
| `make vuln` | Known vulnerabilities |
| `cd Backend/ml && uv run python ../scripts/eval_feedback.py --backend fake` | 32 samples on the keyword fake (expect misses) |

Plain `go test` skips database tests. There are no load tests or automated browser tests. `make test` does not cover
the phone apps. CI is defined in [.github/workflows/ci.yml](.github/workflows/ci.yml), including Android and the
smoke test; **its results on GitHub have not been checked**, and it does not build the Apple app.

### Manual QR test with a phone

This checks **scan → call page → phone dialer**. Nothing answers the call.

1. In `.env`, set `TEST_PAGE_ENABLED=true`, `TEST_CALL_NUMBER` to a number **you own** (`+91…`),
   `SITE_URL=http://<this computer's LAN IP>:3000` and `CATALOG_WEB_BIND=0.0.0.0`.
2. Run `make up`.
3. Open `<SITE_URL>/test` and scan a QR code with a phone on the same Wi-Fi. Your firewall must allow port 3000.

Anyone who can reach the page sees your test number. Set the values back afterwards and run `make up` again.

---

## Deploy

> [!WARNING]
> **Private hosts only.** There is no TLS between services, and no security review has been done. These steps have
> **not been run against real AWS or a real server**: images were built, and the Compose setup was started from
> locally built images, with a made-up registry name.

### Push images to Amazon ECR

Needs the AWS CLI with credentials. The tag is the current commit, so uncommitted changes in `Backend/` or
`WebFrontend/` are refused. `ecr-create` changes your AWS account and makes tags immutable.

```bash
make ecr-create
```

```bash
make ecr-push
```

Add `S="crm reviews"` for some images. Override `AWS_REGION` (default `ap-south-1`), `AWS_ACCOUNT_ID`,
`ECR_PREFIX` or `TAG` if needed.

### Run with Docker Compose

On the target host, check out the same commit (Compose mounts config files from it), copy
`deploy/env.deploy.example` to `.env.deploy`, fill in every secret, then run:

```bash
make deploy TAG=<pushed tag>
```

It refuses development secrets, the test page and the call simulator. Ports stay bound to localhost, so the owner
and public websites need an HTTPS proxy in front. `make deploy-ps`, `deploy-logs` and `deploy-down` manage it.

### Helm

The chart in `deploy/helm/voicecrm` passes lint and schema checks but **has never been installed**. It needs your own
Postgres, ingress and the Secrets named in `values.yaml`. Its NetworkPolicies only work if your cluster enforces
them.

---

## Troubleshooting

| Problem | Fix |
|---|---|
| `Node 22+ is required` | `nvm use 24` |
| Port already in use | Set the matching `*_PORT` in `.env`, then `make up` |
| A service is unhealthy or keeps restarting | `make logs S=<service>` |
| `refusing to start: auth: …` | A server token is missing, shorter than 32 characters or shared. Check `.env` |
| gRPC `Unauthenticated` | Send a token (see [helpers](#2-define-helpers)). The running stack may use other values than your shell |
| gRPC `PermissionDenied` | That token may not call that method. See the service's `grpcapi/policy.go` |
| Website still shows sample shops | Set `CATALOG_API_URL=http://catalog-api:8085` and run `make up`, or use `make smoke-up` |
| A new shop is not on the website | It must be listed with `SetBranchListing`; wait 15 seconds |
| `make smoke` says a setting is missing | Run `make smoke-up` first |
| Owner sign-in refused | Passwords are generated; reset with `SetOwnerAccess` |
| Owner sign-in does nothing over a LAN address | Use HTTPS, or for a local test set `OWNER_COOKIE_SECURE=false` |
| `/test` shows 404 | Set `TEST_PAGE_ENABLED=true`, then `make up` |
| Phone cannot open the QR link | Set `SITE_URL` to the LAN IP and `CATALOG_WEB_BIND=0.0.0.0`; check the firewall |
| No map | The browser needs WebGL2; the shop list still works |
| Changed a database password, now login fails | Passwords are set at first creation. Change it in Postgres, or restore the old value |
| Bedrock `ProfileNotFound` / `NoCredentials` | Check `aws configure list-profiles` |
| Bedrock `UnrecognizedClientException` / `ExpiredTokenException` | AWS does not accept the credentials; refresh them |
| Bedrock `AccessDeniedException` / `ThrottlingException` | Check IAM policy and model access / wait and retry |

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

### Why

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
telecom rules generally restrict without a licence. Get telecom legal advice before buying numbers or gateways.
Speech recognition may fail on noisy phone audio, strong accents and mixed-language speech, and the rating model may
misread what callers meant. If callers feel misunderstood, trust falls faster than with no system. The plan: read
back every number and name, offer the keypad, save the raw message after two failed attempts, and test on real,
consented shop calls in each dialect before launch. The second risk is cost: running models on every call must stay
near the price of a soundbox rental.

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
| Owner delivery | Urgent tickets at once; other tickets and one summary per day at 08:00 India time. The summary needs 3 callers. Never a name or number, and alerts never repeat the caller's words ([ADR 0016](docs/adr/0016-owner-delivery.md)). A small shop may still recognise someone. |
| Public view | Aggregates only. Transcripts and recordings are never public. |

**Two extractors** sit behind the same interface: `fake`, keyword rules for short sentences in English, Hindi, Tamil
and Malayalam, which meets 20 of 32 smoke-test samples and is **not fit for real ratings**; and `bedrock`, Claude
Haiku 4.5 on Amazon Bedrock with an India-only profile, **never run successfully against AWS**.

### Shared number pool

Shops get no number of their own. The platform plans to hold about 1,000 numbers and lend one for each call
([ADR 0014](docs/adr/0014-number-pool.md)).

| Step | Rule |
|---|---|
| Customer taps **Call** | The free number used least recently is linked to that shop |
| Waiting | The customer is asked to start the call within 30 seconds. The link is withdrawn at 35 |
| Call in progress | The first call holds the line. It ends the link when it ends |
| Any other call | Calls to an unlinked or busy number are told to scan the shop's QR code and call again |
| Limits | 5 taps per browser or address in 10 minutes, 30 per shop per minute. A lost end signal frees the line after 30 minutes |

The phone apps do not reserve numbers, and the spoken prompt is written in English only.

## Architecture

Solid lines work today (calls as typed text, delivery to a fake sender). Dotted lines are not built.

```mermaid
flowchart TB
  CU["Customer's browser"] --> WP["Public website"] --> CAT[catalog-api]
  APP["Android app"] --> CAT
  CALL["Phone call"] -.-> GW[gateway] -.-> OR[orchestrator]
  SIM["Typed-call simulator"] --> OR
  ML["Speech pods: denoise, VAD, LID, ASR, LLM, TTS"] -.-> OR
  OR --> NLU["nlu: rate the words"]
  OR --> CRM["crm: shops, tickets, FAQ, number pool, owners"]
  OR --> RV["reviews: scoring, fraud checks, summaries"]
  CAT --> CRM
  CAT --> RV
  RV --> CRM
  NT[notifier] --> CRM
  NT --> RV
  NT -.-> OUT["Soundbox, SMS, WhatsApp"]
  OW["Owner website"] --> CRM
  OW --> NT
  CRM --> PG[("Postgres + PostGIS")]
  RV --> PG
  NT --> PG
```

| Layer | Technology |
|---|---|
| Services | Go, gRPC with per-service tokens, Protocol Buffers (`buf`) |
| Language processing | Python gRPC servers. ONNX Runtime is planned; the Haiku rater is a hosted exception |
| Data | Postgres 16 with row-level security. Redis, NATS and S3-style storage run locally but **no service uses them yet** |
| Web | React 19, Next.js 16, Tailwind CSS 4, MapLibre with OpenStreetMap tiles |
| Phone apps | Kotlin with Jetpack Compose (Android), SwiftUI (Apple). App ID `com.bytetale.glovebox` |
| Deploy | Docker Compose; Helm (never installed on a cluster) |

```text
Backend/        proto/ (gRPC contracts), gen/ (generated Go), libs/go/, services/, ml/ (Python pods),
                models/, scripts/, eval/
WebFrontend/    catalog (public site), vendor (shop owner), ui (shared theme and icons)
Android/        Kotlin + Jetpack Compose app
Apple/          SwiftUI app (never built)
deploy/         Helm, AWS policy, configs      docs/        plan, status, decision records
device/         soundbox (placeholder)         tests/e2e/   spoken calls (placeholder)
```

## Project status

| Part | State |
|---|---|
| CRM: shops, listings, tickets, FAQ answers, staff numbers, owner sign-in | ✅ Works |
| Review scoring, fraud checks, owner summaries | ✅ Works. Summaries are English template text; nothing speaks them |
| `catalog-api` and public website | ✅ Works with your listed shops, or two labelled sample shops |
| Shop-owner website | ✅ Sign-in, inbox and tickets |
| Number pool | 🟡 Works from the web page. No phone network answers the numbers |
| Call logic (orchestrator) | 🟡 **Typed text only.** Keyword intent fake, English replies |
| Owner delivery (notifier) | 🟡 Rules, queue and retries work. **The only sender is fake**; items show in the owner inbox |
| Feedback extractor | 🟡 Keyword fake works. Haiku rater untested on AWS |
| Android app | 🟡 Scan, call, record, nearby. Live shops not yet run on a device. **Voice messages are not sent** |
| Apple app | ⚪ Written, **never built or run** |
| gateway; speech models | ⚪ Health checks only |
| Soundbox, SMS, WhatsApp, spoken calls | ⚪ Not started |

Details: [docs/STUB_STATUS.md](docs/STUB_STATUS.md), a running log where later sections update earlier ones.

### What comes next

| Still to build | Needs |
|---|---|
| Phone media gateway | A telephony provider account, and telecom legal advice |
| Speech models, accuracy reports | A GPU; access to gated Hugging Face models |
| Real rating quality | A successful Bedrock run, then labelled, consented calls |
| WhatsApp or SMS, then speech and the soundbox | Provider accounts and registration; ESP32 hardware |
| Voice messages from the apps | Consent and retention rules, and a way to verify the sender's number ([ADR 0015](docs/adr/0015-layout-and-phone-apps.md)) |
| TLS between services, sign-in limits, a second factor, audit trail | An independent security review |
| Data erasure and consent records (DPDP), cloud rollout | Legal review; a cloud account |
| First Apple build; both apps on real phones; store release | A Mac, phones, a web domain and signing keys |

### How we build it

1. **Plan first.** [docs/PLAN.md](docs/PLAN.md) turns the brief ([PROMPT.md](PROMPT.md)) into components, data model,
   tests and milestones.
2. **Record decisions** in [docs/adr/](docs/adr/). A changed decision gets a new record.
3. **Contracts before code.** Services agree on `Backend/proto/` first.
4. **Stub, then replace.** A stub has the real interface, a predictable fake and passing tests.
5. **Fail closed.** If the shop directory is down, no rating is produced. If the model fails, no rating is guessed. A
   service refuses to start without its tokens, or with a database login that could bypass tenant isolation.
6. **Test the tests.** For critical rules we broke the code or schema on purpose and checked that tests failed.
7. **Say what is unproven.**

| Key decision | Reason |
|---|---|
| One vote per number per shop | Repeat calls cannot flood a rating |
| Ratings from the caller's words | Product choice; the extractor's accuracy therefore needs proof before launch |
| Summaries never name the caller, and are not sent per call | Lets callers speak honestly |
| QR leads to a normal phone call | A browser call has no caller ID, so one-number-one-vote would fail |
| Shops share a pool of numbers | No number per shop; the QR tap says which shop a call is for |
| FAQ answers need an exact match of key words | A near match could give one product's price for another |
| Haiku 4.5, not 5.5 | When checked on 2026-11-29, AWS listed 5.5 as global routing only from Mumbai ([ADR 0012](docs/adr/0012-bedrock-haiku-rating.md)) |
| Search rating markup is off | Scores are AI-inferred; search engines' review rules need checking first |

## Security and privacy

> [!WARNING]
> **Do not expose this stack to the internet.** Server calls need tokens, but **there is no TLS**, the default tokens,
> passwords and keys are public in this repository, and no independent security review has been done.

- Each gRPC caller has its own token and only the methods it needs; only the call flow's token can add a vote
  ([ADR 0017](docs/adr/0017-service-and-owner-auth.md)). Tokens travel in clear text, so keep gRPC private.
- Shop owners sign in with a server-generated password and see only their own shop. There is no second factor and no
  sign-in rate limit. The owner site needs HTTPS anywhere but `localhost`.
- The call simulator has no login and can create tickets and votes for any number. Local use only.
- `catalog-api` is read-only apart from number reservation, and returns no caller, vote or ticket data.
- Both websites send security headers, including a Content-Security-Policy. It still allows inline scripts.
- Postgres row-level security separates shops' data. A service allowed to name a shop is trusted to name the right
  one.
- Stored caller numbers are encrypted. Owners see no caller name or number, and not a ticket's description, which is
  the caller's own words. The operator's ticket list does include it.
- With Bedrock, phone-like digit runs are hidden before sending. **Names and spoken-out numbers are not.** The model
  is told not to repeat them in summaries, which is untested.
- Before real calls: legal review (DPDP Act, call-recording notice, AWS processing), native-speaker review of Hindi,
  Tamil and Malayalam text, and accuracy testing on consented calls.
- Data erasure, consent records and retention jobs are not built.
- `Backend/models/registry.yaml` lists planned models; no licence there is verified.

## Documentation

| Document | Contents |
|---|---|
| [docs/DEVELOPMENT.md](docs/DEVELOPMENT.md) | Developer notes: APIs, tokens, delivery, database |
| [docs/PLAN.md](docs/PLAN.md) | Design, tests and milestones, including parts not yet built |
| [docs/STUB_STATUS.md](docs/STUB_STATUS.md) | What is built and how it was checked |
| [docs/adr/](docs/adr/) | Decision records. 0011 replaces 0002 and 0010; 0012 changes how 0011 computes the score; 0016 changes delivery timing; 0017 covers sign-in |
| [PROMPT.md](PROMPT.md) | Original product brief. Later decision records override parts of it |
| [Backend/proto/voicecrm/v1/](Backend/proto/voicecrm/v1/) | API contracts |
| [Android/](Android/README.md), [Apple/](Apple/README.md) | Phone apps |

## Licence

**Copyright © 2026 binrebin. All rights reserved.** This is proprietary software, not open source. The code is
public to read, but using, changing, sharing or hosting it needs written permission. Third-party libraries, models
and map data keep their own licences. See [LICENSE](LICENSE).

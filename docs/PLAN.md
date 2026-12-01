# VoiceCRM + Verified Voice Reviews: Stub and Test Plan

Status: draft v1 · 2026-11-29 · Sources: `PROMPT.md`, `README.md`, plus the review-platform idea.

> **Folder layout changed** ([ADR 0015](adr/0015-layout-and-phone-apps.md)). Where this plan says `proto/`, `gen/`, `libs/`,
> `services/`, `ml/`, `models/`, `scripts/` or `eval/`, look inside `Backend/`. `web/` is now `WebFrontend/`.

## 0. Decisions recorded

| # | Question | Decision |
|---|----------|----------|
| D1 | CRM vs. review platform | **One platform.** The full VoiceCRM call flow stays. Every call also emits a review signal that feeds a public catalog. |
| D2 | How a call becomes a score | ~~Spoken/DTMF rating blended with AI sentiment.~~ Replaced by D8. |
| D3 | Repeat callers (same number → same shop) | **One vote per (shop, caller), time-decayed average** of that caller's call scores. |
| D4 | Map | **OpenStreetMap tiles + MapLibre GL**, PostGIS for geo queries. |
| D6 | Web stack | **React + Next.js (App Router, server-rendered)** for both web apps, with SEO built for classic search **and AI answer engines** (§7.8). |
| D7 | In-shop QR | Each branch has a printed QR code that opens a link with a **call button**. The call is a normal phone call to the platform number. |
| D8 | Rating source (replaces D2) | **Only the caller's words.** No rating question. The score is computed from the likes and dislikes found in the transcript (§6.1). |
| D9 | Publishing | After **5 distinct callers have expressed an opinion** (replaces the five-spoken-ratings rule). |
| D10 | Owner conclusion | After each call with feedback, plus a daily one: what callers **disliked, suggested and liked**. **Timing replaced by [ADR 0016](adr/0016-owner-delivery.md).** |
| D11 | Anonymity | Summaries **never name the caller**. Follow-up is only through the ticket number. |
| D12 | Rating model | **Claude Haiku 4.5 on Amazon Bedrock, India-only profile**, rates each call 1-5 from the caller's words (ADR 0012). |
| D5 | Transcripts | **Internal only.** Used for platform review, quality and retraining (with consent). The public sees aggregates and anonymised themes only. |

"Stub" in this plan means each component **compiles, exposes its real interface (proto/REST), has a fake backend that returns deterministic outputs, and has green tests**. Real ONNX backends then replace the fakes one at a time behind the same interface.

---

## 1. Product, restated

```
Caller dials the shop's number
   │  (number is forwarded to, or is, a platform DID: Exotel/Plivo)
   ▼
gateway ─► orchestrator ─► ML pods (denoise→VAD→LID→ASR→NLU→LLM→TTS)
   │            │
   │            ├─► crm: ticket / enquiry answer / feedback
   │            ├─► reviews: per-call ReviewSignal (likes, dislikes, suggestions)
   │            └─► notifier: soundbox summary, SMS ticket no., WhatsApp voice note
   ▼
reviews service: dedupe by caller hash → time-decayed vote → Bayesian shop rating
   ▼
catalog-api + web/catalog: public map + list of shops, "Verified by real calls" ratings
```

**Selling point:** a review can only exist because a real phone call reached that shop's line. One number gets one vote per shop, there are no anonymous text reviews, and the vendor cannot delete a rating. The catalog also shows the *outcome* metrics that no Google-style listing has: complaint resolution rate and median time to close.

---

## 2. Gaps in the brief, and what this plan adds

| Gap | Addition |
|-----|----------|
| Nothing turns a call into a public review | `services/reviews` (Go): scoring, dedupe, decay, anti-fraud, aggregation |
| No public surface | `services/catalog-api` (Go, read-only) + `web/catalog` (Next.js SSR + MapLibre) |
| "Simple web list" for vendors isn't specified | `web/vendor`: PWA with an inbox, tickets, a ratings view and a public reply to a review theme |
| Tenant → phone number mapping | `phone_numbers` table: DID → vendor/branch; inbound calls are routed by the dialled number |
| Nothing captures what the customer thought | No rating question. In the `Feedback` state, or after any request, ask once: "Anything you liked, or that we could do better?" The answer is optional (D8) |
| Shared Go plumbing | `libs/go`: config, tenancy ctx, OTel, NATS, Postgres RLS helpers, cost ledger |
| No proto list | §5 |
| No cost model | `cost_ledger` per call, written by every service (§9) |
| No legal review of the review feature | §10 (DPDP, BIS IS 19000:2022 on online consumer reviews, consent wording) |

---

## 3. Repository layout (target after stubbing)

```
voicecrm/
  go.work                         # one Go workspace, a module per service
  Makefile                        # make proto | test | lint | up | demo | eval
  docker-compose.yml              # local: pg+postgis, redis, nats, seaweedfs, otel-collector, jaeger, all services w/ fake ML
  docker-compose.gpu.yml          # override: real ONNX backends on a local GPU
  libs/go/
    config/  tenancy/  otelx/  natsx/  pgx/  costledger/  phone/   # phone = E.164 normalise + HMAC hash
  services/
    gateway/        # SIP/WebSocket media (Exotel/Plivo), μ-law 8k → PCM16 16k, DTMF events
    orchestrator/   # per-call FSM, turn-taking, barge-in, retries, confidence policy
    crm/            # vendors, branches, customers, tickets, FAQ/catalogue; REST + gRPC
    reviews/        # NEW: review signals, votes, ratings, fraud scoring
    catalog-api/    # NEW: public read API (search, geo, shop page), cache-heavy
    notifier/       # MQTT soundbox, WhatsApp voice note, SMS, callback queue, quiet hours
  ml/
    common/         # audio io, resample, mu-law, framing, metrics, BaseServicer, FakeBackend
    vad/ denoise/ lid/ asr/ nlu/ llm/ tts/
  web/
    catalog/        # NEW: public site (Next.js, MapLibre, OSM tiles)
    vendor/         # NEW: vendor PWA (inbox, tickets, ratings)
  proto/voicecrm/v1/*.proto
  models/registry.yaml
  scripts/          # download_models.sh, export_*.py, quantize.py, parity_test.py, prerender_prompts.py
  deploy/helm/      # umbrella chart + subcharts; GPU pool (asr/tts/llm), CPU pool (vad/lid/nlu/denoise)
  device/soundbox/  # ESP32 (ESP-IDF): MQTT, playback, button
  eval/             # datasets manifests, wer.py, latency bench, reports/
  docs/flows/       # call scripts + prompts per language (hi, ta, ml, en first)
  docs/adr/         # architecture decision records (start with D1–D5)
  tests/e2e/        # demo calls in Hindi, Tamil, Malayalam against compose stack
```

---

## 4. Data model (Postgres 16 + PostGIS)

Every tenant table has a `vendor_id` and **row-level security** (`SET app.vendor_id` per request through `libs/go/tenancy`). The public catalog reads only from `public_*` views using a separate DB role with no access to tenant tables.

| Table | Key columns | Notes |
|-------|-------------|-------|
| `vendors` | id, name, default_lang, plan, status | |
| `branches` | id, vendor_id, name, geo `geography(Point)`, address, category, hours, langs[] | One vendor has many branches; the catalog lists branches |
| `phone_numbers` | e164_did, vendor_id, branch_id, provider, forwarding_mode | Routes inbound calls |
| `staff_numbers` | vendor_id, caller_hash | Excluded from reviews (owner/staff calling their own shop) |
| `customers` | id, vendor_id, caller_hash, display_name, phone_enc | `phone_enc` is envelope-encrypted; `caller_hash` = HMAC-SHA256(global_key, E.164) |
| `calls` | id, vendor_id, branch_id, caller_hash, started_at, duration_s, lang_seq[], outcome, cost_paise, consent_flags | |
| `call_segments` | call_id, idx, speaker, lang, t0, t1, asr_text, asr_conf, audio_uri | Audio in S3/GCS (Mumbai region), SSE-KMS |
| `tickets` | id, vendor_id, call_id, kind, product, purchase_date, issue, priority, status, number (human digits) | |
| `faqs`, `catalogue_items` | vendor_id, lang, q/a or sku/price/stock | The enquiry agent answers only from these |
| `review_signals` | call_id (PK), branch_id, caller_hash, opinions jsonb, score, weight, fraud_score, excluded_reason? | One row per call |
| `review_votes` | (branch_id, caller_hash) PK, value, n_calls, last_call_at, trust | Time-decayed vote (§6) |
| `branch_ratings` | branch_id PK, bayes_rating, n_votes, dist[5], resolution_rate, median_close_h, themes jsonb, updated_at | Materialised by `reviews` |
| `consents` | caller_hash, vendor_id, kind (record, review_public_theme, retrain), granted_at, withdrawn_at | DPDP |
| `cost_ledger` | call_id, component, unit, qty, paise | |
| `fraud_flags` | subject (caller/branch), rule, score, evidence jsonb | |

Migrations: `services/crm/migrations` (tenant core) and `services/reviews/migrations`, using a small embedded migration runner (ADR 0013). **Test:** an RLS test runs a query as vendor A and asserts that zero rows of vendor B come back, for every tenant table (a generated table-driven test, so a new table without RLS fails CI).

---

## 5. Proto contracts (`proto/voicecrm/v1`)

| File | Services / messages |
|------|---------------------|
| `audio.proto` | `AudioChunk{call_id, seq, pcm16, sample_rate, t_ms}`, `DtmfEvent` |
| `vad.proto` | `Vad.Stream(stream AudioChunk) → stream VadEvent{speech_start/end, prob}` |
| `denoise.proto` | `Denoise.Stream(stream AudioChunk) → stream AudioChunk` |
| `lid.proto` | `Lid.Detect(AudioClip) → LangScores{top_k}` |
| `asr.proto` | `Asr.Stream(stream AsrRequest{config\|chunk}) → stream AsrResult{partial\|final, text, conf, lang, words[]}` |
| `nlu.proto` | `Nlu.Analyze(Text{text, lang}) → {intent, intent_conf, sentiment, entities[], normalized_text}`, `Translit` |
| `llm.proto` | `Llm.Generate(Prompt) → stream Token`, `Llm.Summarize(CallTranscript) → Summary{text≤15s, lang}` |
| `tts.proto` | `Tts.Synthesize(TtsRequest{text, lang, voice, cache_key?}) → stream AudioChunk` |
| `orchestrator.proto` | `CallControl.Open(stream MediaEvent) → stream MediaCommand{play, stop, hangup, collect_dtmf}` |
| `crm.proto` | Vendors, Branches, Tickets, FAQ lookup (`AnswerFromKB` returns `found=false` rather than a guess) |
| `reviews.proto` | `SubmitSignal`, `GetBranchRating`, `ListVotes(internal)`, `Recompute(branch_id)` |
| `events.proto` | NATS payloads: `CallStarted`, `TurnCompleted`, `CallEnded`, `TicketCreated`, `ReviewSignalRecorded`, `RatingUpdated`, `VendorNotify` |

Tooling: `buf` (lint + breaking-change check in CI); generated Go code under `gen/go`, Python under `ml/common/gen`.

NATS JetStream streams: `CALLS` (call.*), `CRM` (ticket.*), `REVIEWS` (review.*), `NOTIFY` (notify.*). Each consumer is durable and idempotent on `call_id`.

---

## 6. Review scoring and aggregation (core of the selling point)

### 6.1 Per-call score, from the caller's words (ADR 0011)
Callers are never asked for a number. The NLU service turns the **caller's own words** (never the agent's prompts) into opinions:
`{kind: liked | disliked | suggestion, aspect, intensity 0..1, confidence 0..1, detail}`.
Aspects: service, staff, price, quality, timeliness, delivery, stock, hours, cleanliness, other.

**The score is the rating the model gives** (D12): 1-5, or 0 when the caller liked and disliked nothing.
- `reviews` uses it only if its confidence ≥ 0.6 **and** a like or dislike with confidence ≥ 0.6 supports it. Otherwise the call does not vote (`no_opinion`).
- Signal **weight** = the rating's confidence (model certainty high 0.9, medium 0.7, low 0.4).
- Each signal keeps `rated_by` (model and prompt version) and its opinions, for audit.
- Suggestions alone never produce a rating. They always reach the owner.

Known limits: the model can misread sarcasm, mixed language or poor transcripts; its certainty is not calibrated; a caller can talk the score up with scripted praise. Run `scripts/eval_feedback.py` on every model or prompt change, and evaluate on labelled real calls in each language **before any score goes public**.

### 6.2 Per (branch, caller) vote, time-decayed
```
w_i  = signal_weight_i · 2^(-(now - t_i)/H)        H = 90 days (config)
vote = Σ w_i·s_i / Σ w_i
```
This gives one vote per caller per branch. A repeat call after a fixed complaint pulls the vote up, which rewards resolution.

`now` cancels out of this average, so decay only orders one caller's own calls: a vote changes when a call arrives, not as time passes. The signal weight also cancels for a caller with one call, so each vote keeps a **strength** = that caller's largest undecayed signal weight (ADR 0009).

### 6.3 Branch rating, Bayesian
```
k_j    = trust_j · strength_j
rating = (C·m + Σ k_j·vote_j) / (C + Σ k_j)
```
`m` is the category-wide mean and `C` = 10 (config). A shop is **not publicly rated until ≥ 5 distinct callers have each expressed a like or dislike** ("New on the platform"; ADR 0011).

### 6.4 Anti-fraud (genuineness): rules engine in `reviews/fraud`
| Rule | Effect |
|------|--------|
| Caller is in `staff_numbers`, or is the vendor's registered number | excluded |
| Call < 20 s, or no speech detected | excluded |
| Burst: > N new votes for one branch in 1 h from fresh numbers | trust ↓, review queue |
| Caller gives top praise (score ≥ 4.5) to many branches of the same owner | trust ↓ |
| Number-series patterns (sequential SIMs), known VoIP ranges (detected at ingestion, which sees the raw number; passed on as `suspect_number`) | trust ↓ |
| Same or near-identical wording from different callers (scripted praise) — **not built** | trust ↓, review queue |
| Optional (with consent only): voice-embedding near-duplicates across "different" callers | review queue |

`trust` ∈ [0,1] multiplies the vote. Every exclusion has an `excluded_reason`, so moderation is auditable.

### 6.5 What the public sees
Rating, vote count, a 5-bar distribution, a 6-month trend, **resolution rate**, **median time to close a complaint**, languages served, and top themes (LLM-extracted, k-anonymised: a theme appears only if ≥ 3 callers mention it, and no quotes). The vendor can post one public reply per theme. Transcripts and audio are never public.

### 6.5a What the owner hears (anonymous)
- **Per call:** at most about 15 s: "Customer feedback. Not liked: … Suggested: … Liked: …". Problems come first and each kind gets a place. Calls with only a suggestion are included.
- **Daily:** counts by kind and aspect, each caller counted once, no free text.
- **Never a name or number**, in any summary or soundbox message, including ticket alerts ("New complaint, ticket 4071. Mixer not working. Wants a replacement."). This replaces the named example in PROMPT.md.
- **Follow-up by ticket number only:** the owner says "call ticket 4071 tomorrow" and the platform places a number-masked call. The vendor app shows tickets without the caller's name or number.
- `detail` is owner-only free text. The service rejects anything that looks like a phone number but **cannot detect names**; the M1 extractor must be tested for this, or `detail` dropped.
- Anonymity has limits: in a small shop, the content or timing of feedback can still identify a customer.
- Urgent-now and quiet-hours delivery is the notifier's job (§7.7).

### 6.6 Tests (`services/reviews/...`)
- Table tests for call score, weight and decay (exact values at t = 0, H, 2H).
- Property tests (`testing/quick` or `rapid`): rating stays in [1,5]; one caller adding calls never moves the rating more than one vote's worth; excluded signals never change the rating; the result does not depend on the order in which signals arrive.
- Golden test: a fixture of 200 synthetic calls produces the expected `branch_ratings` JSON.
- Fraud rules: one positive and one negative fixture per rule.
- Idempotency: replaying the same `ReviewSignalRecorded` twice gives the same state.

---

## 7. Component stubs and tests

Each row lists what to stub now and the tests that must be green in CI.

### 7.1 `ml/` (Python 3.11, grpcio, onnxruntime / onnxruntime-gpu, numpy, uv for deps)
Common pattern: `server.py` (grpc aio), `backend.py` (`Protocol` + `FakeBackend` + `OnnxBackend`), `config.py`, `tests/`. The backend is chosen by `ML_BACKEND=fake|onnx`.

| Pod | Stub behaviour (fake) | Tests |
|-----|----------------------|-------|
| `common` | real code: μ-law decode, resample 8k→16k (soxr), 20 ms framing, RMS, metrics | golden μ-law table; resample SNR ≥ 40 dB on a sine; frame boundaries |
| `vad` | energy threshold | start/end events on a synthetic tone+silence clip; ONNX test (skipped if the model is absent) on 3 real clips |
| `denoise` | passthrough | latency per 20 ms frame < 5 ms (fake); shape/dtype preserved |
| `lid` | returns the configured language | top-k sorted, probabilities sum ≈ 1; 3 s window enforced |
| `asr` | returns the transcript from a sidecar `.txt` next to the test WAV | partials are prefixes of the final; conf ∈ [0,1]; language passthrough |
| `nlu` | keyword rules per language for intent; lexicon sentiment; regex entities (phone, date, product list) | intent fixtures in hi/ta/ml/en + code-mixed; spoken-number → int ("naalu", "चार", "four" → 4) for ratings |
| `llm` | templated summaries | summary ≤ 15 s at the TTS speech rate (~40 chars/s heuristic); **no number in the output that is absent from the input** (anti-hallucination test, also reused for the real model) |
| `tts` | sine beep sized to text length, or a cached WAV when `cache_key` hits | cache hit path; streaming first chunk < 50 ms (fake) |

`scripts/`:
- `download_models.sh`: reads `models/registry.yaml`, checks sha256, and supports HF auth for gated models (ASR).
- `export_deepfilternet.py`, `export_voxlingua_ecapa.py`, `export_indicxlit.py`, `export_muril.py` (optimum), `export_whisper.sh` (optimum-cli), `build_llm_int4.py` (onnxruntime-genai builder). Indic-conformer and Svara: **reuse the existing ONNX exports** referenced in PROMPT.md; the script only downloads and verifies them.
- `quantize.py`: dynamic int8 / fp16 conversion.
- `parity_test.py --model X --clips eval/parity/20/`: compares PyTorch with ONNX (cosine ≥ 0.99 on embeddings/logits; for ASR, CER delta ≤ 0.5 pt). Writes `eval/reports/parity_<model>.json`.
- `prerender_prompts.py`: renders every fixed prompt in `docs/flows/<lang>/prompts.yaml` × voice into the object store, keyed by `sha256(text|lang|voice|model_ver)`.

CI uses fake backends only. Parity and eval run in a manual or nightly GPU job.

### 7.2 `services/gateway` (Go)
- Stub: a WebSocket endpoint compatible with the Exotel/Plivo media-stream JSON (base64 μ-law 8 kHz); μ-law→PCM16; upsample to 16k; forward to orchestrator over gRPC bidi; downlink TTS PCM → μ-law; DTMF events; DID → vendor lookup through CRM.
- Tests: μ-law encode/decode round-trip golden; resampler; a WebSocket test with a recorded provider transcript (`testdata/exotel_session.jsonl`); backpressure (a slow orchestrator does not grow memory without bound); a call is rejected when the DID is unknown.

### 7.3 `services/orchestrator` (Go), the heart of the call
FSM states: `Connect → Greeting(cached) → RecordingNotice(cached) → Listen → Understand → {Enquiry | CollectDetails → ReadBack → Confirm | Feedback | Escalate} → AskOpinion(optional) → Close → End`, plus `Reprompt`, `ClosedChoice`, `SaveForOwner`, `SilenceReprompt`.

Policies, as pure functions so they can be tested in isolation:
- `confidence = f(asr_conf, nlu_conf)`. Low → rephrase once → `ClosedChoice` (DTMF 1/2) → `SaveForOwner` after two failed turns.
- Silence: 6 s → reprompt once → polite hang-up.
- Escalation: angry sentiment ≥ threshold, OR "wants a person" said twice → priority ticket + `notify.urgent`.
- Reply language = last segment's LID language.
- Barge-in: VAD `speech_start` during playback → stop TTS within 150 ms, flush the queue.
- Enquiry: `crm.AnswerFromKB`; `found=false` → the "I'll check with the owner and call you back" path. No LLM-generated prices.

Tests:
- Table-driven FSM transitions, one row per scenario in PROMPT.md (≈ 30 rows).
- Policy unit tests (confidence, silence timer using a fake clock, escalation counter).
- Barge-in timing test with a fake clock.
- Script tests: `testdata/scripts/*.yaml` (a sequence of fake ASR results and DTMF) → expected prompts, ticket, extracted opinions and review signal. These same scripts drive the e2e demo.
- Number read-back: ticket "4071" → "four zero seven one" in each language (uses `docs/flows/<lang>/digits.yaml`).

### 7.4 `services/crm` (Go)
- Stub: REST (chi + OpenAPI 3 spec in `api/openapi.yaml`) + gRPC; CRUD for vendors/branches/customers/tickets/FAQ/catalogue; `AnswerFromKB` matching a stored FAQ phrasing exactly in meaningful words, per language (ADR 0013; no fuzzy match); ticket-number generator (short, digit-only, unique per vendor, no ambiguous runs).
- Tests: RLS isolation (§4); `AnswerFromKB` never returns an answer below the match threshold; ticket-number uniqueness under concurrency; OpenAPI conformance (kin-openapi validator in handler tests); integration with testcontainers-go Postgres.

### 7.5 `services/reviews` (Go). §6 covers the logic. Consumes `call.ended` and writes signals, votes and ratings; publishes `rating.updated`. No time-based recompute is needed (ADR 0009); recompute when calls, staff numbers or rules change.

### 7.6 `services/catalog-api` (Go)
- Read-only endpoints: `GET /v1/branches?bbox=&q=&category=&lang=&min_rating=`, `GET /v1/branches/{slug}`, `GET /v1/categories`. Redis cache (60 s), ETag.
- Tests: bbox/radius queries against PostGIS fixtures; a shop with < 5 votes returns `rating=null`; the response never contains any field from tenant tables (a schema-allowlist test).

### 7.7 `services/notifier` (Go)
- Stub: MQTT publish (`vendors/{id}/soundbox/{device}`), with a payload of chime + audio URL + item id; quiet-hours batching scheduler; WhatsApp and SMS behind a `Sender` interface with a fake; voice-reply → task (audio → ASR → NLU → `crm.CreateTask`).
- Tests: urgent items bypass quiet hours; batched items are ordered by priority then time; button events (`short` → repeat, `long` → mark heard) are idempotent; MQTT with an embedded broker (mochi-mqtt) in tests.

### 7.8 `web/catalog` (React 19 + Next.js 16 App Router, TypeScript, MapLibre GL, OSM tiles via a tile provider or self-hosted `openmaptiles`)
- Pages: `/{lang}` (search + map + list), `/{lang}/s/[slug]` (shop page), `/{lang}/how-ratings-work`, later `/{lang}/c/[category]/[city]` landing pages. Languages: en, hi, ta, ml, each with its own URL.
- Shop page: "Verified by N real calls" badge, distribution, trend, resolution rate, themes, vendor replies, a call button (the platform DID).

**SEO and AI-answer-engine rules:**
- All facts are in server-rendered HTML. The map is a client-side extra on top of a real list, because many AI crawlers do not run JavaScript.
- Per page: unique title and description, canonical URL, `hreflang` alternates (+ `x-default`), Open Graph tags.
- JSON-LD: `WebSite`, `Organization`, `LocalBusiness` (`AggregateRating` stays **off** because scores are AI-inferred, until review-markup policy is confirmed, ADR 0011), `BreadcrumbList`, `FAQPage`. Markup never states more than the visible page does.
- `sitemap.xml` with language alternates; `robots.txt` that names the AI crawlers explicitly.
- `/llms.txt` index and a Markdown twin of each shop page. `llms.txt` is a proposed convention that engines are not obliged to read, so it is an extra and never the only path to a fact.
- Quotable content: each shop page opens with a one-sentence factual summary (rating, vote count, resolution rate, date updated).
- **Indexing is off by default** (`SITE_INDEXABLE=false`) so staging and sample data are never crawled.
- Do not promise rich results: search engines decide whether to show stars.

**Tests:** Vitest for the JSON-LD, robots, sitemap, llms.txt and metadata builders; later a Playwright smoke test (map renders, a pin opens the shop, an unrated shop shows "New") and a Lighthouse budget (mobile performance ≥ 85, SEO ≥ 95, since the market is low-end Android).

### 7.8a In-shop QR: scan to call and review
```
Sticker in the shop ─► QR: https://<site>/q/{code}
   ─► 307 to /{lang}/s/{slug}/call   (language from the phone's browser)
   ─► shop name + recording/rating notice + one large "Call this shop" button (tel:+91…)
   ─► the phone's dialer opens; the customer taps call ─► normal call flow (§1)
```
- **The QR holds only `/q/{code}`.** The code is random, permanent and mapped to a branch on the server, so a shop can change its name or platform number without reprinting. A revoked or lost sticker's code can be disabled and replaced.
- **A web page cannot place a phone call by itself.** `tel:` opens the dialer and the customer confirms with one more tap.
- **A scan is never a review.** Only the call produces a review signal, under the same rules (§6). Scan counts may be logged in aggregate, without identifying the visitor.
- **Why not call inside the browser (WebRTC)?** There is no caller ID, so one-number-one-vote cannot work without phone OTP, and it needs mobile data and microphone permission. If it is added later, require OTP before the call's rating counts.
- **Gaming:** a vendor can ring from friends' phones as easily by QR as by dialling; the §6.4 rules (staff numbers, bursts) apply. Do not treat the QR as proof of a visit, since a photo of it works from anywhere.
- **Printing (M6, vendor app):** a downloadable A6 sticker (SVG/PDF) with the QR at error-correction level Q, the platform number printed in digits for callers who cannot scan, and a short "Scan to call and rate" line in the shop's languages.
- **Tests:** unknown or malformed code → 404; redirect keeps the language and is not cached; the call page is `noindex`; shops without a number show no call button; later a decode test on the generated sticker.

**Update (ADR 0014):** shops share a pool of about 1,000 numbers. A QR tap links the least recently used free number to that shop; the customer must start the call within 30 seconds (withdrawn at 35). The linked call holds the line; other calls hear "scan the GloveBox QR code and call". The link ends with the call. Built in `services/crm/internal/numberpool`; not yet connected to the call page or a telephony gateway.

### 7.8b Manual test page `/test`
Off unless `TEST_PAGE_ENABLED=true` (otherwise 404), `noindex`, and disallowed in robots. It shows each shop's scan QR code, call-page links per language, service readiness and a manual checklist. With `TEST_CALL_NUMBER` set, call pages dial that number and say they are in test mode. The number comes only from server settings. Helm never sets these variables, so cloud deployments keep it off. As each milestone lands, extend the checklist; from M6 it covers the full call.

### 7.9 `web/vendor` (PWA): inbox, ticket status, play summaries, ratings dashboard, cost per call, public theme replies. Phone-OTP login (via provider). Playwright smoke test.

### 7.10 `device/soundbox` (ESP-IDF, C)
- Stub: Wi-Fi provisioning, MQTT TLS client, an HTTP audio fetch + I2S playback task, debounced button with short/long press, OTA hook.
- Tests: Unity host tests for the button state machine and the playback queue; an MQTT contract test that shares JSON schemas with notifier (`proto/schemas/soundbox_*.json`).

### 7.11 `eval/`
- `manifests/<lang>/<set>.jsonl` (clean, noisy, 8 kHz, per-state dialect sets).
- `wer.py` (jiwer; CER for ta/ml, which are agglutinative and make WER misleading); `latency_bench.py` (gRPC load with ghz-style percentiles for each pod and for the whole turn).
- `reports/<date>/<lang>.md`, generated: WER/CER by set, a confusion table for intents, p50/p95 latency.
- Tests: the metric functions on toy pairs; report-generation snapshot.

### 7.12 `tests/e2e`
`make demo LANG=hi|ta|ml` boots compose with fake ML (or `--gpu` for real), replays `tests/e2e/calls/<lang>_complaint.wav` through a fake Exotel client, and asserts: a greeting was played, a ticket was created with the right fields, the ticket number was spoken and an SMS was "sent", the soundbox MQTT message arrived, a review signal was recorded, and the branch rating was updated.

---

## 8. Latency budget (first response ≤ 1.2 s p95)

| Stage | Budget |
|-------|--------|
| Carrier + gateway in/out | 150 ms |
| Endpointing (VAD end-of-speech hang time) | 400 ms (the largest item; tune per language) |
| ASR final after endpoint | 120 ms |
| NLU | 30 ms |
| LLM first token (only when needed; fixed prompts skip it) | 250 ms |
| TTS first audio chunk (or a cache hit at ~10 ms) | 200 ms |
| Slack | 50 ms |

Tactics: start NLU on stable partials; speculative "thinking" filler from the cache ("ok, one moment"); keep GPU pods warm (KEDA `minReplicaCount ≥ 1` during shop hours); co-locate pods in one zone. The orchestrator emits an OTel span per stage, and the eval bench fails if p95 > 1.2 s.

---

## 9. Cost tracking

Every service writes `cost_ledger` rows (component, qty, unit, paise) from a rate card in config: telephony minutes, GPU-ms per model (from spans), CPU-ms, SMS, WhatsApp, storage GB-month. `calls.cost_paise` is the sum. The vendor PWA shows cost per call and per month. **Test:** a synthetic call produces ledger rows whose sum equals `calls.cost_paise`.

---

## 10. Compliance and trust

- **Call opening (cached in every language):** "This call is recorded to help the shop serve you. What you like or dislike may count toward the shop's public score, and the owner hears your feedback without your name. No recording is ever shown publicly."
- **DPDP Act 2023 and the DPDP Rules 2025:** purpose-bound consent records (`consents`); a notice by SMS link after the call; erasure on request (by voice: "delete my data", or a web form); retention defaults: audio 90 days, transcripts 1 year, aggregates kept; data stays in the Mumbai region; breach runbook; a grievance officer contact on the catalog site. Check the phased compliance timelines in the Rules before launch.
- **Online consumer reviews:** align with **BIS IS 19000:2022** (integrity, no paid or suppressed reviews, disclosure of the moderation method). Publish a "How ratings work" page that explains §6 in plain language.
- **Vendor neutrality:** vendors cannot delete or edit ratings. Paid plans never change ranking, and this is stated publicly.
- **Retraining:** clips are logged only with `retrain` consent; low-confidence clips go to `s3://…/retrain/<lang>/` with PII scrubbed from transcripts.
- **Licences:** `models/registry.yaml` stores a licence per model, and a CI check fails when a model has `licence: unknown`. Items to verify: Gemma Terms of Use vs. Sarvam-1's licence; Svara is derived from Llama 3.2 (Llama Community License, attribution); the terms of the AI4Bharat models and of IndicF5.

---

**Rating model (ADR 0012):** transcripts go to Claude Haiku 4.5 on Amazon Bedrock, India profile. Before real calls: legal review of the notice and AWS terms, the processor record under DPDP, and whether Bedrock invocation logging stays off (if on, its logs hold transcripts and need the same retention and access rules).

## 11. Deployment

- **docker-compose:** postgres+postgis, redis, nats (JetStream), SeaweedFS (S3 API; the MinIO image is no longer on Docker Hub), otel-collector + jaeger + prometheus + grafana, mochi-mqtt, every Go service, and the ML pods with `ML_BACKEND=fake`. `docker-compose.gpu.yml` switches selected pods to ONNX with the NVIDIA runtime.
- **Helm umbrella** `deploy/helm/voicecrm` with subcharts. Node pools: `gpu` (asr, tts, llm; L4 class) and `cpu` (vad, lid, nlu, denoise, Go services). KEDA scalers: NATS consumer lag (reviews, notifier), gRPC in-flight requests via Prometheus (ML pods), and a cron scaler for shop hours. NetworkPolicies; External Secrets; PodDisruptionBudgets.
- **Region:** GKE `asia-south1` or EKS `ap-south-1` only; bucket location is pinned.
- **Tests:** `helm lint`, `helm template | kubeconform`, `ct install` on a kind cluster (CPU-only, fake ML).

---

## 12. Further improvements to the platform

Ordered roughly by impact on the selling point:

1. **Platform-issued number as the public contact.** The catalog's call button and printed stickers use the platform DID. If a vendor only forwards *some* calls (for example, owners skipping forwarding during busy hours), happy and unhappy callers are sampled unevenly. Showing "calls answered by platform: 92%" keeps vendors honest.
2. **Resolution-driven ratings.** After a ticket closes, the platform makes an automatic follow-up call: "Was your mixer fixed? 1 to 5." That call feeds the decayed vote, so shops that fix problems climb, which is something star-only review sites cannot show.
3. **QR/sticker "Call to rate"** next to the UPI QR, plus a **missed-call-to-review** mode (the caller gives a missed call and the platform calls back for free). This lowers cost to the caller, a real barrier in this market.
4. **Soundbox partnership:** ship the summary feature as firmware on existing UPI soundboxes instead of new hardware, which brings the device cost close to zero.
5. **Voice-first catalog search:** "Find a mixer repair shop near me" by phone or WhatsApp voice for users who won't use a website. It reuses the whole ML stack.
6. **Category attributes:** repair shops get "turnaround days" and pharmacies get "medicine available"; the attributes are extracted from calls and shown as facts, not opinions.
7. **Multi-branch rollups:** owner dashboard comparing branches (the README's "branch in the next town").
8. **Caller trust graph:** cross-shop signal quality (callers whose ratings correlate with outcomes get more weight), computed privately on hashes only.
9. **Embeddable rating widget** for the vendor's WhatsApp catalogue or Google Business profile link, which drives distribution.
10. **Offline-tolerant vendor app:** low-bandwidth PWA, audio summaries pre-fetched on Wi-Fi.
11. **Peak readiness:** festival-season load tests, plus a degraded mode (the queue takes a message and the platform calls back) when GPU capacity is short. This avoids failing calls.
12. **Revenue beyond rent:** verified-badge tiers, lead-gen for brands (warranty complaint volume by product model, aggregated and opt-in), and insurance or warranty partners. Keep these strictly away from ranking.

---

## 13. Milestones (build order from PROMPT.md, with the review platform inserted)

| M | Scope | Exit criteria |
|---|-------|---------------|
| **M0** Scaffolding (1 wk) | repo tree, go.work, uv workspace, buf, Makefile, compose skeleton, CI (lint, unit, buf breaking, helm lint), ADRs D1–D5 | `make up && make test` green with every service answering health checks |
| **M1** Models + eval (3 wk) | registry, download/export/quantise scripts, parity tests, fake + ONNX backends for all pods, eval harness, first reports at 8 kHz for hi/ta/ml/en | parity reports pass; a WER/CER baseline is published; per-pod p95 is known |
| **M2** Orchestrator (2 wk) | FSM + policies + scripts incl. the `AskOpinion` state, cached prompts | ≈ 30 FSM scenarios green; barge-in < 150 ms (fake clock) |
| **M3** Gateway (1 wk) | Exotel WebSocket, μ-law, DTMF, DID routing | a recorded provider session replays end to end |
| **M4** CRM + Reviews (2 wk) | schema + RLS, tickets, KB answers, review signals/votes/ratings, fraud rules v1 | RLS suite + review property tests green |
| **M5** Catalog (2 wk) | catalog-api, web/catalog with map, "How ratings work" page | Playwright smoke + Lighthouse budget pass |
| **M6** Notifier + vendor PWA (2 wk) | MQTT, quiet hours, WhatsApp/SMS fakes→real, voice-reply tasks | e2e demo hi/ta/ml green on compose |
| **M7** Device (2 wk) | ESP32 firmware stub → real playback/button | the device plays a summary from the staging notifier |
| **M8** Pilot hardening | Helm on GKE/EKS Mumbai, load test, DPDP runbooks, dialect eval sets | latency SLO met at pilot load; legal sign-off |

The first PR should be **M0 only**, so the layout and CI can be reviewed before code piles up.

---

## 14. Open questions (do not block stubbing)

1. **Caller ID through GSM call forwarding:** when a shop's own mobile number forwards to the platform DID, Indian carriers usually pass the original caller's number, but this is not guaranteed on every operator or plan. Test this on Jio, Airtel, Vi and BSNL early. If the caller ID is lost, dedupe breaks and the call becomes AI-only and unrated.
2. Who pays for the call: does the caller pay normal charges to the shop number, or should a toll-free or missed-call option exist?
3. Should ratings appear for vendors on the free plan, or only for vendors with a verified business (GST or Udyam number)?
4. Telephony provider for the pilot: Exotel or Plivo (affects the gateway adapter written first).
5. Branding: does the public catalog keep the VoiceCRM name or get a consumer brand of its own?

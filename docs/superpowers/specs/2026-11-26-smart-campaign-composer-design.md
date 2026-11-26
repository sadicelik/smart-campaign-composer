# Smart Campaign Composer — Design

Date: 2026-11-26 · Deadline: 2026-12-02 · Brief: `docs/Smart Campaign Composer Case.md` (Turkish)

## 1. Intent

A hiring case for Insider One ("AI Native Software Engineer"). A marketer writes a campaign request in natural language (usually Turkish). Claude turns it into a target-audience rule and SMS + email copy. A human reviews, edits and approves. Messages go through an async, rate-limited queue to a mock provider, and a dashboard shows delivery live.

The reviewers grade: LLM integration 25%, architecture/decisions 20%, backend reliability 20%, frontend 20%, tests/code quality 15%. They also read the Claude session exports in `ai-sessions/` to see how the author steered and verified AI output. So the build must be **trustworthy over feature-rich**: every LLM output is untrusted input, every send path survives failures, and every claim is backed by a test.

## 2. Goals, non-goals, anti-goals

**Goals**
- End-to-end core flow works from `docker compose up` with no API key (fake LLM) and with a real key.
- Claude output is structured JSON, validated in the backend, never executed as SQL.
- No message to a user without consent for that channel. No duplicate message within a campaign.
- ≤100 msgs/sec per channel, retries with backoff, survives provider errors, 429s, timeouts and worker crashes.
- `make test` passes without an API key.
- Bonuses in scope: CI (GitHub Actions running `make test`) and per-language content (TR/EN).

**Non-goals (backlog, only if time remains):** A/B variants, scheduled sending.
Also out: auth/multi-tenant, real SMS/email providers, horizontal scaling of workers, i18n of the UI itself.

**Anti-goals (failure even if it "works")**
- LLM output reaching SQL, HTML rendering or the provider without validation.
- A happy-path demo whose retry/dedup logic is never exercised by tests.
- Extra infrastructure (Redis, brokers) the requirements don't need.
- Docs that list commands that don't work.

## 3. Constraints

- Frontend Vue.js (Vue 3 + Vite). Backend Go. LLM Claude API via the official Go SDK (`github.com/anthropics/anthropic-sdk-go`).
- `ANTHROPIC_API_KEY` read from `.env`; ship `.env.example`. If the key is empty, the app uses the fake LLM and the UI shows a "mock LLM" badge.
- Deliverables: `docker compose up` (seed + mock provider included), `make test`, `README.md`, `DECISIONS.md`, `ai-sessions/`, `CLAUDE.md`.
- Conversation in English; code, comments, docs in English. Turkish handling (İ/ı casing, Turkish characters, Turkish copy) lives in code and data.
- Author has 6 days; local machine has Docker and Node, Go to be installed.

## 4. Approaches considered

| # | Approach | Trade-off | Verdict |
|---|---|---|---|
| 1 | One Go backend (HTTP + SSE + worker goroutines), Postgres as DB **and** queue (`FOR UPDATE SKIP LOCKED`), mock provider as separate Go service, Vue behind nginx | Fewest moving parts, one language; dedup and crash recovery via DB constraints and leases. Cannot scale workers independently: the 100/s limiter is in-process. | **Picked** |
| 2 | Separate api + worker services, Redis Streams queue + shared Redis rate limiter | Production-shaped horizontal scale; two more systems, dedup still needs Postgres | Rejected: more surface, same requirements |
| 3 | api + worker with RabbitMQ/NATS (DLQ, built-in retry) | Most infra; hides the retry design the case wants to see | Rejected |

Kafka and serverless rejected as overkill. The known limit of #1 (one rate limiter per process) is documented in DECISIONS.md with the upgrade path (DB- or Redis-backed token bucket).

## 5. Decided design

### 5.1 Components (docker compose)

- `postgres` — data + queue.
- `api` — Go binary. On start: run migrations, seed if empty, start HTTP server and per-channel send workers.
- `mock-provider` — Go service imitating an SMS/email API; configurable failure injection.
- `web` — Vue build served by nginx; proxies `/api` to `api`.

### 5.2 Data model (essentials)

- `users`: id, first_name, last_name, email, phone, city, age, language (`tr`|`en`), sms_opt_in, email_opt_in, created_at.
- `events`: id, user_id, type (`cart_add`|`purchase`|`product_view`), created_at. Indexed (type, user_id, created_at).
- `campaigns`: id, brief, rule (jsonb), content (jsonb, per language and channel), status (`draft`→`approved`→`sending`→`done`), approved_at, version.
- `messages`: id, campaign_id, user_id, channel, language, rendered body/subject, status (`queued`|`sending`|`sent`|`retrying`|`failed`), attempts, next_attempt_at, lease_until, last_error, provider_message_id. **`UNIQUE (campaign_id, user_id, channel)`**.

Seed: ~5,000 users, mostly Turkish cities and names (with Turkish characters), ~85% `tr`, rest `en`. Consent mixes so some users lack one or both channels. Events spread over the last 90 days so the sample brief returns a realistic audience.

### 5.3 Audience: segment rule

Claude returns JSON only; the backend validates it and builds parameterized SQL from a whitelist. Shape:

```json
{
  "conditions": [
    {"field": "city", "op": "eq", "value": "İstanbul"},
    {"event": "cart_add", "op": "did", "within_days": 30},
    {"event": "purchase", "op": "did_not", "within_days": 30}
  ],
  "channels": ["sms", "email"],
  "unsupported": []
}
```

- Fields: `city` (`eq`, `in`), `age` (`gte`, `lte`, `between`), `language` (`eq`). Events: `cart_add`, `purchase`, `product_view` with `did` / `did_not` and `within_days` 1–365. Conditions are AND-ed.
- Validation: unknown field/op/event, wrong type, out-of-range values → error. City names normalized with Turkish-aware casing.
- **Unsupported intent is refused, not approximated** (decided): Claude lists those parts in `unsupported`; if non-empty, the UI shows "Bu kısmı anlayamadım: …" and blocks generation until the brief is rewritten. (Fuzzy mapping is a possible later improvement.)
- Consent filter (`sms_opt_in`/`email_opt_in`) is always added by code, never by the LLM.
- UI shows the rule in plain words and counts: total, SMS-eligible, email-eligible.
- **Marketer can edit the rule** (decided): the rule is shown as editable chips (change city/age/language/days, remove a condition). `PUT /api/campaigns/{id}/rule` runs the same validator and returns new counts. Drafts already generated are kept and re-validated against the new audience (longest placeholder values may change); if the set of languages in the audience changes, the UI offers to regenerate content. A rule edit after approval is not allowed.

### 5.4 Content generation

- One Claude call returns `{ "tr": {sms:{body}, email:{subject, body}}, "en": {...} }`, with only the languages present in the audience. (Per-language bonus: each user gets their language's variant.)
- Streamed to the browser over SSE as Claude writes, using structured outputs (`output_config.format` with a JSON schema) on a streaming request; the backend forwards text deltas and does the authoritative parse + validation once the stream ends.
- Validation, all hard errors:
  - SMS body ≤160 characters, email subject ≤80, measured **after** substituting the longest real value of each placeholder in the audience.
  - Placeholders limited to `{{first_name}}` and `{{city}}`; anything else fails.
  - Email body: plain text / minimal Markdown; rendered HTML is escaped; no links unless the brief contains them.
- **SMS 160 rule** (decided): literal 160 characters. The UI also shows encoding (GSM-7 vs UCS-2) and segment count as info. DECISIONS.md explains the real UCS-2 70-char segment limit for Turkish text.
- On validation failure: send Claude the exact errors and ask for a corrected object, max 2 repair rounds, then surface errors to the user.
- Marketer edits in the UI; the same validator runs on edits (live in UI for feedback, authoritative in the backend on approve). Invalid content cannot be approved, whoever wrote it.
- Brief text is treated as untrusted (prompt injection): validators, not the prompt, are the safety net.

### 5.5 LLM integration

- Go interface `LLM` with two implementations: Claude (official Go SDK) and Fake (scripted responses, including malformed JSON, over-length SMS, unknown field, unknown placeholder, refusal).
- **No-key runtime behavior** (decided): the Fake returns the canned sample campaign (İstanbul cart-abandon rule + TR/EN content, streamed with small delays) for any brief. The UI shows a persistent "Mock LLM — set `ANTHROPIC_API_KEY` for real output" banner, and the README says so. The Fake does not try to parse the brief.
- Model `claude-opus-5-5` by default (override with `ANTHROPIC_MODEL`), streaming, adaptive thinking with low effort for these short outputs. Handle `stop_reason: "refusal"` and `max_tokens` explicitly; enable server-side refusal fallbacks.
- Prompts versioned in the repo (Go `embed`), with the field whitelist injected from the same Go constants the validator uses, so prompt and validator cannot drift.
- Timeouts and SDK retries for 429/5xx from the Claude API; errors mapped to user-friendly messages.
- API features (checked against the current Claude API reference): forced `tool_choice` returns 400 on `claude-opus-5-5`, so JSON comes from **structured outputs** (`output_config.format`, JSON schema) on a streaming request, not from a forced tool call. "Refusal fallbacks" = the server-side `fallbacks: "default"` parameter (beta `server-side-fallback-2026-07-01`), which reroutes a safety-classifier refusal to another model. If a feature turns out unsupported in the Go SDK version used, priority order is: validated JSON > streaming to the UI > fallbacks; drop from the right. *(builder's call)*
- The audience rule uses the same validate-and-repair loop as content (max 2 repair rounds). *(builder's call)*

### 5.6 Sending

- Approve (`POST /api/campaigns/{id}/approve`) is idempotent: a state transition guarded by `version`. It freezes the content and inserts one `messages` row per (user, channel) for consenting users in a single transaction; `ON CONFLICT DO NOTHING` makes double-approve harmless. **Dedup is per campaign only** (decided): another campaign may message the same user again.
- Workers: per channel, N goroutines claim batches with `FOR UPDATE SKIP LOCKED` where `status in (queued, retrying) and next_attempt_at <= now()`, setting `lease_until`. Expired leases are reclaimed (crash recovery).
- Rate limit: one token bucket per channel at 100/s shared by that channel's goroutines (`golang.org/x/time/rate`).
- Provider call carries `Idempotency-Key: <message id>`; the mock provider returns the original result for a repeated key, so a retry after a lost response never sends twice.
- Retry policy: 429 → honor `Retry-After`, counted separately with a cap of 20 so throttling alone doesn't burn the error budget; 5xx/timeout/connection error → exponential backoff with full jitter (base 500 ms, cap 30 s), max 5 attempts, then `failed`; other 4xx → `failed` immediately. *(429 counting: builder's call)*
- Several campaigns may send at the same time. Workers claim in FIFO order of `next_attempt_at` across campaigns; the per-channel 100/s cap is global. `shortcut: no per-campaign fairness, a big campaign can delay a small one; upgrade to round-robin claiming if that matters`. *(builder's call)*
- Empty audience (or zero consenting users on every channel): approve is blocked with a clear message. *(builder's call)* Status changes are single UPDATEs conditional on the current lease.
- Graceful shutdown: stop claiming, finish in-flight, release leases.

### 5.7 Mock provider

- `POST /sms`, `POST /email`. Env-tunable failure injection: error rate (5xx), 429 rate (with `Retry-After`), latency distribution, timeout rate; also its own 100/s limit returning 429.
- Idempotency-key store (in memory) so duplicate sends are detectable; `GET /stats` exposes per-key delivery counts so tests can assert "no user received a message twice".

### 5.8 API and live tracking

- `POST /api/campaigns` (brief) → rule + counts; `GET /api/campaigns/{id}/generate` (SSE stream of content); `PUT /api/campaigns/{id}/content` (edit, validated); `POST /api/campaigns/{id}/approve`; `GET /api/campaigns/{id}/events` (SSE live status).
- `GET /api/campaigns` (list with status and counts, for a simple campaigns list that links to each dashboard); `GET /api/stats/stream` (SSE, global per-channel msgs/sec used by the throughput chart). *(builder's call)*
- `GET /healthz` (DB reachable, workers alive), `GET /metrics` (Prometheus text format: sent/failed/retry counters per channel, queue depth, send latency, LLM call counts/latency/validation failures).

### 5.9 Frontend (Vue 3)

- **Composer: one workspace** (decided). Left: brief input, Generate, audience rule in plain words + counts (and the refusal message when `unsupported` is non-empty). Right: drafts streaming in, per-language tabs, editable SMS / subject / body with live counters (`142/160 · UCS-2 · 3 segments`), "preview as <user>" rendering placeholders. Bottom: approve bar showing validation status and total message count.
- **Dashboard (option B, decided):** per-channel progress and counts (queued/sending/sent/retrying/failed), msgs/sec chart against the 100/s cap, list of recent failures with reason and attempt. Live via SSE.
- Mockups: `.superpowers/brainstorm/` (composer-layout.html, dashboard.html).

### 5.10 Testing (`make test`, no API key)

- Unit: rule validator + SQL builder (including injection attempts), content validator (lengths with placeholder expansion, encoding/segments, placeholder whitelist), Turkish casing, retry/backoff policy.
- LLM: repair loop and refusal handling against the Fake LLM.
- Integration tests start Postgres and the mock provider through a compose test profile driven by `make test`. *(builder's call)*
- Integration (real Postgres in Docker, mock provider with high failure rates): full approve → send; double-approve; concurrent workers create no duplicates; 429/5xx path ends sent or failed correctly; killed worker's leases are reclaimed; rate never exceeds 100/s per channel over a window; non-consenting users get nothing.
- Frontend: a few Vitest component tests (counters, validation display).
- CI: GitHub Actions runs `make test`.

### 5.11 Repo and AI tooling

```
cmd/api, cmd/mockprovider
internal/{audience,content,llm,send,store,httpapi}
web/  migrations/  seed/
docker-compose.yml  Makefile  .env.example
README.md  DECISIONS.md  CLAUDE.md  ai-sessions/
```

- `CLAUDE.md`: real commands, layout, invariants ("LLM output never becomes SQL", "consent filter is code-only", "every send-path change needs an integration test").
- Claude Code hook: run `gofmt`/`go vet` on Go file edits.
- `DECISIONS.md` filled from §4–5 decisions with alternatives and reasons.
- `.superpowers/` git-ignored. `ai-sessions/` exported with `/export`, scrubbed of keys and personal info.

## 6. Left to the builder

Exact package and file layout inside `internal/`, router and DB library choices (stdlib `net/http` + `pgx` suggested), migration tool, chart library, prompt wording, seed distributions, worker count per channel, backoff constants, UI styling. Each choice that matters goes into DECISIONS.md.

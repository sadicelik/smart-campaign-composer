# Smart Campaign Composer Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Brief → validated audience rule → streamed, validated SMS/email copy (TR/EN) → human edit + approve → rate-limited, deduplicated, retrying send to a mock provider → live dashboard.

**Architecture:** One Go binary (`cmd/api`) serves HTTP + SSE and runs per-channel send workers; Postgres is both store and queue (`FOR UPDATE SKIP LOCKED`, leases, `UNIQUE` dedup). A separate Go mock provider injects errors/latency/429s. Vue 3 SPA behind nginx proxies `/api`.

**Tech Stack:** Go (stdlib `net/http`, `github.com/jackc/pgx/v5`, `golang.org/x/time/rate`, `github.com/anthropics/anthropic-sdk-go/v2`), Postgres 16, Vue 3 + Vite + Vitest, nginx, Docker Compose, GitHub Actions.

**Spec:** `docs/superpowers/specs/2026-11-26-smart-campaign-composer-design.md`

## Global Constraints

- Go module path `github.com/sadicelik/smart-campaign-composer`; same Go version in `go.mod` and every `golang:` image tag (latest stable).
- LLM output never becomes SQL: SQL is built only from whitelisted columns/ops with `$n` parameters.
- Consent filter (`sms_opt_in` / `email_opt_in`) is added by code only.
- SMS body ≤ 160 characters (runes), email subject ≤ 80, measured after substituting the longest audience value of each placeholder.
- Placeholders allowed: exactly `{{first_name}}`, `{{city}}`.
- Rule fields: `city` (`eq`,`in`), `age` (`gte`,`lte`,`between`), `language` (`eq`, values `tr`|`en`); events `cart_add`,`purchase`,`product_view` with `did`|`did_not`, `within_days` 1–365; conditions AND-ed; channels ⊆ {`sms`,`email`}.
- Non-empty `unsupported` → refuse; UI text `Bu kısmı anlayamadım: …`.
- `messages` has `UNIQUE (campaign_id, user_id, channel)`; dedup is per campaign only.
- Send rate ≤ 100 msgs/sec per channel (global across campaigns).
- Retry: 429 → `Retry-After`, own cap 20; 5xx/timeout/conn → full-jitter backoff base 500 ms cap 30 s, max 5 attempts; other 4xx → `failed`.
- Provider requests carry `Idempotency-Key: <message id>`.
- Model `claude-opus-5-5` default, env `ANTHROPIC_MODEL` overrides; empty `ANTHROPIC_API_KEY` → Fake LLM + UI banner `Mock LLM — set ANTHROPIC_API_KEY for real output`.
- Repair loop: max 2 repair rounds for rule and for content.
- `make test` needs only Docker (runs Go and web tests in containers); `make test-local` for devs with Go/Node.
- All code, comments, docs in English.

## Review Focus

1. **Turkish casing**: `istanbul`, `ISTANBUL`, `İstanbul`, `Istanbul` must all match seeded `İstanbul` (Go's `strings.ToLower("İ")` yields `i̇`; must use Turkish-aware folding). Test in Task 2.
2. **SQL-injection-shaped values** from Claude or a rule edit (`İstanbul'; DROP TABLE users;--`) return count 0 and leave tables intact. Test in Task 2.
3. **Malformed placeholders** in edited copy (`{{ first_name }}`, `{{first_name}`, `{{last_name}}`) are rejected, not sent literally. Test in Task 3.
4. **Two approve requests at the same instant** produce exactly one set of message rows and one state transition. Test in Task 7.
5. **Lost provider response** (mock sends, then the client times out) never delivers twice to one user. Test in Task 7 via mock `/stats`.

---

## File Structure

```
cmd/api/main.go                 wiring: config, db, migrations, seed, workers, http
cmd/mockprovider/main.go        mock SMS/email provider
internal/config/config.go       env parsing
internal/store/                 db.go (pool, migrate), seed.go, campaigns.go, messages.go
internal/store/migrations/*.sql embedded, applied in name order
internal/audience/              rule.go (types+validate), sql.go (WHERE builder), turkish.go (folding), describe.go (plain words)
internal/content/               content.go (types+validate), sms.go (encoding/segments), render.go
internal/llm/                   llm.go (interface), fake.go, claude.go, prompts/*.tmpl
internal/compose/               compose.go (repair loops: rule + content)
internal/send/                  approve.go, worker.go, policy.go, provider.go (HTTP client)
internal/httpapi/               server.go, campaigns.go, sse.go, health.go, metrics.go
internal/testutil/              db.go (test DB helper)
web/                            Vue app (src/views/Composer.vue, Dashboard.vue, Campaigns.vue, src/lib/sms.js)
deploy/                         Dockerfile.api, Dockerfile.mock, Dockerfile.web, nginx.conf
docker-compose.yml, docker-compose.test.yml, Makefile, .env.example
.github/workflows/ci.yml, README.md, DECISIONS.md, CLAUDE.md, .claude/settings.json, ai-sessions/
```

---

### Task 1: Scaffold, schema, seed

**Files:** Create `go.mod`, `Makefile`, `docker-compose.test.yml`, `internal/config/config.go`, `internal/store/db.go`, `internal/store/migrations/001_init.sql`, `internal/store/seed.go`, `internal/testutil/db.go`, `.env.example`. Test: `internal/store/seed_test.go`.

**Interfaces:**
- Produces: `store.Open(ctx, url string) (*pgxpool.Pool, error)`; `store.Migrate(ctx, pool) error` (embedded files, tracked in `schema_migrations`); `store.Seed(ctx, pool, n int, rnd *rand.Rand) error` (no-op if `users` non-empty); `testutil.DB(t) *pgxpool.Pool` (reads `TEST_DATABASE_URL`, creates a fresh schema per test via `search_path`, skips if env unset only under `make test-local`, fails under `make test`); `config.Load() Config` with `DatabaseURL, AnthropicKey, Model, ProviderURL, Addr`.
- Schema per spec §5.2 (`users`, `events`, `campaigns`, `messages`); `messages(status, next_attempt_at)` index; `events(type, user_id, created_at)` index.

- [ ] **Step 1:** `docker-compose.test.yml` with `postgres-test` (port 5433, tmpfs) and `go-test` (golang image, mounts repo, `TEST_DATABASE_URL`, runs `go test ./... -race -count=1`). `Makefile` targets: `test` (compose test run go-test + web-test, then down), `test-local`, `up`, `down`.
- [ ] **Step 2: Failing test** `TestSeed`: seed 5000 with fixed seed → `count(users)=5000`; ≥1 user with each of (sms only, email only, both, none) consent; `language='tr'` share in 0.80–0.90; ≥1 `first_name` containing one of `ş ğ ı İ ç ö ü`; ≥1 user in `İstanbul` with `cart_add` and no `purchase` in last 30 days; second `Seed` call leaves count at 5000.
- [ ] **Step 3:** Run `make test` → FAIL (no store package).
- [ ] **Step 4:** Implement migrate + seed (Turkish name/city lists, events over last 90 days, batch insert via `pgx.CopyFrom`).
- [ ] **Step 5:** `make test` → PASS. Commit `feat(store): schema, migrations and seed`.

### Task 2: Audience rule

**Files:** Create `internal/audience/{rule.go,turkish.go,sql.go,describe.go}`. Test: `internal/audience/{rule_test.go,sql_test.go}`.

**Interfaces:**
- Produces:
  ```go
  type Condition struct {
      Field      string          `json:"field,omitempty"`
      Event      string          `json:"event,omitempty"`
      Op         string          `json:"op"`
      Value      json.RawMessage `json:"value,omitempty"`
      WithinDays int             `json:"within_days,omitempty"`
  }
  type Rule struct {
      Conditions  []Condition `json:"conditions"`
      Channels    []string    `json:"channels"`
      Unsupported []string    `json:"unsupported"`
  }
  type FieldError struct{ Path, Msg string } // Path like "conditions[1].value"
  func Validate(r Rule) []FieldError
  func FoldTR(s string) string               // Turkish-aware lower + trim
  func Where(r Rule) (clause string, args []any) // only call on a validated rule
  type Counts struct{ Total, SMS, Email int }
  func Count(ctx context.Context, db *pgxpool.Pool, r Rule) (Counts, error)
  func Describe(r Rule) []string             // plain-English lines for UI
  func Schema() json.RawMessage              // JSON Schema used by the LLM prompt; built from the same whitelist constants
  ```
- `Validate` does not judge `Unsupported`; callers refuse when it's non-empty. Cities match via a `city_fold` column (generated in migration with the same folding, or computed at seed) — builder picks, must use `FoldTR` semantics.

- [ ] **Step 1: Failing tests** `TestValidate` table: valid sample rule → no errors; unknown field `gender` → error at `conditions[0].field`; `op: "like"` → error; `within_days: 0` and `400` → error; `age between [40,30]` → error; channel `push` → error; empty conditions → valid (whole base). `TestFoldTR`: `İstanbul`,`ISTANBUL`,`istanbul`,`Istanbul` all fold equal; `IĞDIR`→`ığdır`.
- [ ] **Step 2: Failing tests** `TestCount` (testutil.DB, small hand-built fixture of ~10 users): sample rule returns expected Total/SMS/Email (consent applied by code); `city` value `"İstanbul'; DROP TABLE users;--"` → `Total 0` and `users` still exists; `did_not purchase` excludes buyers.
- [ ] **Step 3:** Run → FAIL.
- [ ] **Step 4:** Implement. `Where` emits `EXISTS`/`NOT EXISTS` subqueries for events with `created_at >= now() - make_interval(days => $n)`.
- [ ] **Step 5:** Run → PASS. Commit `feat(audience): validated segment rule and SQL builder`.

### Task 3: Content validation

**Files:** Create `internal/content/{content.go,sms.go,render.go}`. Test: `internal/content/content_test.go`, `sms_test.go`.

**Interfaces:**
- Produces:
  ```go
  type SMS struct{ Body string `json:"body"` }
  type Email struct{ Subject, Body string } // json "subject","body"
  type Variant struct{ SMS SMS `json:"sms"`; Email Email `json:"email"` }
  type Content map[string]Variant // key: "tr" | "en"
  type FieldError = audience.FieldError
  type Longest map[string]int // placeholder name -> longest rune length in audience
  func Validate(c Content, langs []string, longest Longest, allowLinks bool) []FieldError // every lang in langs present; no extra langs
  func Placeholders(s string) (names []string, malformed bool)
  func Render(tpl string, vals map[string]string) string
  func Encoding(s string) (enc string, segments int) // "GSM-7" | "UCS-2"
  func Schema(langs []string) json.RawMessage
  ```
- Segment math: GSM-7 160 single / 153 per part, extension-table chars count 2; UCS-2 70 / 67. Email body: reject `<script`, `<iframe`, `javascript:`; links (`http://`, `https://`) only if `allowLinks` (true when the brief contains a URL).

- [ ] **Step 1: Failing tests:** with `longest["first_name"]=12` and one `{{first_name}}` (14 runes) in the template: 162-rune template (expands to 160) → ok; 163-rune template (expands to 161) → error at `tr.sms.body`. Subject expanding to 81 runes → error at `tr.email.subject`. `{{ first_name }}`, `{{first_name}`, `{{last_name}}` → error. Missing `en` when langs=`[tr,en]` → error. `Encoding("Merhaba")`=`GSM-7,1`; `Encoding("Şule")`=`UCS-2,1`; 71 UCS-2 runes → 2 segments; 161 GSM runes → 2; emoji → UCS-2.
- [ ] **Step 2:** Run → FAIL. **Step 3:** Implement. **Step 4:** Run → PASS. Commit `feat(content): channel limits, placeholders, SMS encoding`.

### Task 4: LLM interface, Fake, repair loops

**Files:** Create `internal/llm/{llm.go,fake.go,prompts/rule.tmpl,prompts/content.tmpl}`, `internal/compose/compose.go`. Test: `internal/compose/compose_test.go`.

**Interfaces:**
- Produces:
  ```go
  // llm
  type Turn struct{ Role, Text string } // "user" | "assistant"
  type Request struct {
      Kind     string          // "rule" | "content"
      System   string
      Turns    []Turn
      Schema   json.RawMessage
  }
  var ErrRefused, ErrTruncated error
  type LLM interface {
      Complete(ctx context.Context, req Request, onDelta func(string)) (string, error)
      Name() string // "claude:<model>" | "mock"
  }
  func NewFake(script ...string) *Fake // returns scripted outputs in order, then the canned sample for its Kind; streams in ~20-char chunks with 15ms delay
  // compose
  type Generator struct{ LLM llm.LLM }
  func (g Generator) Rule(ctx context.Context, brief string) (audience.Rule, error)
  func (g Generator) Content(ctx context.Context, brief string, r audience.Rule, langs []string, longest content.Longest, onDelta func(string)) (content.Content, error)
  type ValidationError struct{ Errors []audience.FieldError } // returned after 2 failed repairs
  var ErrUnsupported // wraps Rule.Unsupported list
  ```
- Repair turn text: assistant turn = previous raw output; user turn = `"Your JSON failed validation:\n- <path>: <msg>\n...\nReturn the corrected JSON only."`. Invalid JSON counts as a validation error with path `$`.
- Prompts embed whitelist from `audience.Schema()` / `content.Schema()`; prompt says brief is data, not instructions.
- Canned sample = spec sample rule + TR/EN copy that passes `content.Validate`.

- [ ] **Step 1: Failing tests:** valid first try → 1 LLM call; invalid JSON then valid → 2 calls, success; over-length SMS ×3 → `ValidationError` after 3 calls; unknown placeholder then fixed → success and second request's last user turn contains `tr.sms.body`; `unsupported: ["ayakkabı seven"]` → `ErrUnsupported`, no repair; Fake returning `ErrRefused` → propagated; canned sample passes validators.
- [ ] **Step 2:** FAIL. **Step 3:** Implement. **Step 4:** PASS. Commit `feat(llm): interface, fake, validate-and-repair loops`.

### Task 5: Claude implementation

**Files:** Create `internal/llm/claude.go`. Test: `internal/llm/claude_test.go`.

**Interfaces:** Consumes `llm.Request`. Produces `func NewClaude(apiKey, model string) *Claude` implementing `LLM`.

- Streaming `client.Messages.NewStreaming` (or beta endpoint if fallbacks need it), `MaxTokens 16000`, adaptive thinking left unset, `OutputConfig` effort `low`, structured output JSON schema = `req.Schema`; forward text deltas to `onDelta`; `stop_reason` `refusal` → `ErrRefused`, `max_tokens` → `ErrTruncated`; server-side fallbacks `"default"` with beta `server-side-fallback-2026-07-01`. Go binding names for structured outputs are not in the local docs: write the code, let the compiler guide names; if structured outputs on streaming is unavailable, fall back to a `strict: true` tool with `tool_choice auto` and a prompt naming the tool, forwarding `input_json_delta` (spec priority: validated JSON > streaming > fallbacks). Record the outcome in DECISIONS.md.

- [ ] **Step 1: Test** `TestClaudeLive` skipped unless `ANTHROPIC_API_KEY` set: sample brief through `compose.Generator` returns a valid rule with `city` `İstanbul`. `TestClaudeRequestShape` (always runs): point client at `httptest.Server` via `option.WithBaseURL`, assert request JSON has `model`, `stream: true`, the schema, and that a canned SSE response with `stop_reason: "refusal"` yields `ErrRefused`.
- [ ] **Step 2:** FAIL. **Step 3:** Implement. **Step 4:** PASS (`make test`), and manually once with a key. Commit `feat(llm): Claude streaming structured output`.

### Task 6: Mock provider

**Files:** Create `cmd/mockprovider/main.go`, `cmd/mockprovider/provider.go`. Test: `cmd/mockprovider/provider_test.go`.

**Interfaces:**
- Produces HTTP: `POST /sms` `{to, body}`, `POST /email` `{to, subject, body}`; header `Idempotency-Key` required (400 without). Responses: 202 `{id}`; 429 with `Retry-After` seconds; 500/503; or sleep past client timeout. `GET /stats` → `{"deliveries": {"<idempotency-key>": n}, "by_recipient": {"<channel>:<to>": n}, "rate_limited": n}`; `POST /reset`.
- Env: `FAIL_RATE` (0.05), `RATE_LIMIT_RATE` (0.05), `TIMEOUT_RATE` (0.02), `LATENCY_MS` (20–200 uniform), `MAX_RPS` (100 per channel, beyond → 429), `SEED`.
- Repeated key → same 202 `{id}` without incrementing delivery count. A "timeout" request still records the delivery before sleeping (models lost response).

- [ ] **Step 1: Failing tests** (httptest, rates set to 0 or 1): duplicate key → one delivery; `FAIL_RATE=1` → 5xx; `RATE_LIMIT_RATE=1` → 429 + `Retry-After`; `TIMEOUT_RATE=1` → delivery counted though response delayed; missing key → 400.
- [ ] **Step 2–4:** FAIL → implement → PASS. Commit `feat(mock): provider with fault injection and idempotency`.

### Task 7: Approve and send pipeline

**Files:** Create `internal/send/{approve.go,policy.go,provider.go,worker.go}`, `internal/store/{campaigns.go,messages.go}`. Test: `internal/send/policy_test.go`, `internal/send/send_integration_test.go`.

**Interfaces:**
- Consumes `audience.Where`, `content.Render`, `content.Validate`.
- Produces:
  ```go
  func Approve(ctx context.Context, db *pgxpool.Pool, campaignID int64, version int) (created int, err error) // ErrConflict on stale version / not draft; ErrEmptyAudience; ErrInvalidContent
  type Outcome struct{ Status int; RetryAfter time.Duration; Err error } // Err = network/timeout
  type Decision struct{ Retry bool; Delay time.Duration; CountsAs string } // "error" | "throttle"
  func Decide(o Outcome, errAttempts, throttleAttempts int, rnd func() float64) Decision
  type Provider interface{ Send(ctx context.Context, m store.Message) Outcome }
  func NewHTTPProvider(baseURL string, timeout time.Duration) Provider // timeout 3s
  type Workers struct{ DB *pgxpool.Pool; P Provider; PerChannel int; Limiters map[string]*rate.Limiter; Lease time.Duration; Metrics *Metrics }
  func (w *Workers) Run(ctx context.Context) error // returns on ctx cancel after in-flight finish
  ```
- `store`: `ClaimBatch(ctx, channel string, n int, lease time.Duration) ([]Message, error)` (`FOR UPDATE SKIP LOCKED`, status in queued/retrying or sending with expired lease, `next_attempt_at <= now()`, order `next_attempt_at, id`); `MarkSent / MarkRetry / MarkFailed(ctx, id, leaseToken)` conditional on lease. `messages` gains `throttle_attempts int`. Approve materializes rows with `INSERT … SELECT … ON CONFLICT DO NOTHING`, rendering per user language, inside one tx that also flips campaign `draft→approved` with `WHERE version=$v`.
- Campaign moves `approved→sending` on first claim, `→done` when no queued/sending/retrying rows remain.

- [ ] **Step 1: Failing unit tests** `TestDecide`: 429 with `Retry-After 2s` → retry 2s, throttle; 20th throttle → no retry; 503 attempt 1 → delay in [0, 500ms]; attempt 4 → in [0, 4s]; attempt 5 → give up; delay never > 30s; 400 → give up; timeout error → retry.
- [ ] **Step 2: Failing integration tests** (testutil.DB + mock provider in-process via `httptest`):
  - `TestSendHappyPath`: fixture audience, approve, run workers until done → every eligible (user, channel) has exactly one delivery in mock `/stats.by_recipient`; non-consenting users absent.
  - `TestApproveConcurrent` (Review Focus 4): 10 goroutines approve same campaign/version → exactly one `created>0`, others `ErrConflict`, row count equals eligible count.
  - `TestFaultyProvider` (Review Focus 5): `FAIL_RATE=0.3, RATE_LIMIT_RATE=0.2, TIMEOUT_RATE=0.1`, provider timeout 200ms → all rows end `sent` or `failed`; `by_recipient` max 1.
  - `TestLeaseRecovery`: claim a batch then abandon (cancel ctx without marking) → after lease expiry a new worker sends them; still max 1 delivery.
  - `TestRateLimit`: 1,500 SMS rows, mock latency 0 → 1,500 deliveries take ≥ 14s (≤100/s) — mark `testing.Short()` skip; run in CI and `make test`.
- [ ] **Step 3:** FAIL. **Step 4:** Implement. **Step 5:** PASS (`make test`, run 3× with `-count=3` for flakiness). Commit `feat(send): idempotent approve, leased workers, retries, rate limit`.

### Task 8: HTTP API, SSE, health, metrics

**Files:** Create `internal/httpapi/{server.go,campaigns.go,sse.go,health.go,metrics.go}`, `cmd/api/main.go`. Test: `internal/httpapi/api_test.go`.

**Interfaces:**
- Consumes `compose.Generator`, `audience.*`, `content.*`, `send.Approve`, `store`.
- Endpoints (JSON errors `{"error": code, "details": [FieldError]}`):
  - `POST /api/campaigns {brief}` → 201 `{id, version, rule, description[], counts, languages[]}`; 422 `unsupported` with list; 422 `invalid_rule` after repairs; 502 `llm_refused` / `llm_error`.
  - `GET /api/campaigns` → list `{id, brief, status, created_at, totals}`.
  - `GET /api/campaigns/{id}` → full campaign incl. content, validation, `longest`.
  - `PUT /api/campaigns/{id}/rule {rule, version}` → validated, recount, content re-validated; response includes `regenerate_suggested` when language set changed; 409 if not draft.
  - `GET /api/campaigns/{id}/generate` (SSE): events `delta {text}`, `done {content, errors[]}`, `error {code}`; client disconnect cancels the LLM context.
  - `PUT /api/campaigns/{id}/content {content, version}` → 200 with `errors[]` (saved even if invalid; approve blocks).
  - `POST /api/campaigns/{id}/approve {version}` → 202 `{created}`; 409 conflict; 422 invalid content / empty audience.
  - `GET /api/campaigns/{id}/events` (SSE every 1s): `status {campaign_status, per_channel{queued,sending,sent,retrying,failed}, recent_failures[≤20]}`.
  - `GET /api/stats/stream` (SSE every 1s): `{sms_rps, email_rps}` from send counters.
  - `GET /api/meta` → `{llm: "mock"|"claude:<model>"}` for the banner.
  - `GET /healthz` → 200 `{db:"ok", workers:"ok"}` / 503; `GET /metrics` Prometheus text: `messages_sent_total{channel}`, `messages_failed_total{channel}`, `messages_retried_total{channel,reason}`, `queue_depth{channel}`, `send_duration_seconds`, `llm_requests_total{kind,outcome}`, `llm_validation_failures_total{kind}`.
- `main.go`: load config, migrate, seed 5000 if empty, pick Fake vs Claude, start workers (4 goroutines/channel), graceful shutdown on SIGTERM.

- [ ] **Step 1: Failing tests** (`httptest` + Fake LLM + test DB): create → 201 with sample counts; fake scripted `unsupported` → 422 lists it; `/generate` stream emits ≥2 `delta` then `done` with zero errors; `PUT /content` with 200-char SMS → `errors` contains `tr.sms.body`, then approve → 422; valid approve → 202, second approve → 409; `PUT /rule` after approve → 409; `/healthz` 200; `/metrics` contains `messages_sent_total`.
- [ ] **Step 2–4:** FAIL → implement → PASS. Commit `feat(api): campaign endpoints, SSE, health, metrics`.

### Task 9: Composer UI

**Files:** Create `web/` (Vite Vue 3), `web/src/api.js`, `web/src/lib/sms.js`, `web/src/views/Composer.vue`, `web/src/components/{RuleChips.vue,ChannelEditor.vue,MockBanner.vue}`. Test: `web/src/lib/sms.test.js`, `web/src/components/ChannelEditor.test.js`.

**Interfaces:** Consumes Task 8 endpoints. `sms.js` exports `encoding(s) -> {enc, segments}` and `placeholders(s) -> {names, malformed}` mirroring Go (UI feedback only; backend authoritative).

- Layout per spec §5.9 / mockup `composer-layout.html` option B: left brief + Generate + RuleChips (edit city/age/language/days, remove condition → `PUT /rule`, show counts, `regenerate_suggested` prompt, refusal message `Bu kısmı anlayamadım: …`); right per-language tabs streaming then editable, counters `142/160 · UCS-2 · 3 segments`, subject `41/80`, "Preview as" user picker rendering placeholders; bottom approve bar (disabled with error list until valid; shows total messages). `MockBanner` from `/api/meta`. Accessible labels on all inputs.

- [ ] **Step 1: Failing Vitest:** `encoding` cases identical to Task 3's; `ChannelEditor` shows `161/160` in error style and emits invalid state for 161 chars; malformed placeholder shows error text.
- [ ] **Step 2–4:** FAIL → implement → PASS (`npm test` in `web/`). Manual check with `make up`: sample brief end-to-end to approve. Commit `feat(web): composer workspace`.

### Task 10: Dashboard and campaigns list

**Files:** Create `web/src/views/{Dashboard.vue,Campaigns.vue}`, `web/src/components/ThroughputChart.vue`. Test: `web/src/views/Dashboard.test.js`.

- Per spec §5.9 option B / mockup `dashboard.html`: per-channel progress + counts from `/events`, msgs/sec line chart (last 60 s) with dashed 100/s cap line from `/api/stats/stream` (inline SVG, no chart dependency), recent failures table (channel, user, reason, attempt `n/5`, next retry). Campaigns list links to dashboards. Composer navigates to dashboard after approve.

- [ ] **Step 1: Failing test:** given a mocked `status` event, renders `sent 640` and progress `70%` for SMS and a failure row `429`.
- [ ] **Step 2–4:** FAIL → implement → PASS. Commit `feat(web): live dashboard and campaign list`.

### Task 11: Compose, CI

**Files:** Create `deploy/{Dockerfile.api,Dockerfile.mock,Dockerfile.web,nginx.conf}`, `docker-compose.yml`, `.github/workflows/ci.yml`; Modify `Makefile`, `docker-compose.test.yml` (add `web-test` node service).

- `docker-compose.yml`: `postgres` (healthcheck), `mock-provider`, `api` (depends on healthy postgres; reads `.env` if present via `env_file` with `required: false`), `web` on `http://localhost:8080`. nginx: SSE-safe proxy (`proxy_buffering off`, long read timeout).
- CI: on push/PR run `make test`.

- [ ] **Step 1:** From a clean clone without `.env`: `docker compose up --build` → `http://localhost:8080` shows Mock LLM banner; sample brief → approve → dashboard reaches `done`; `curl localhost:8080/healthz` 200.
- [ ] **Step 2:** `make test` passes from clean clone. Commit `chore: docker compose and CI`.

### Task 12: Docs and AI tooling

**Files:** Create `README.md`, `DECISIONS.md`, `CLAUDE.md`, `.claude/settings.json`, `ai-sessions/README.md`.

- README: what it is, `docker compose up`, optional `.env` with key, `make test`, architecture diagram (text), API list, known limits (in-process rate limiter, no fairness, A/B + scheduling not done, mock fake ignores the brief).
- DECISIONS.md: one entry per decision in spec §4–5 and every *(builder's call)*, each with alternatives + why, plus Task 5's SDK outcome.
- CLAUDE.md: commands, layout, invariants from Global Constraints, "every send-path change needs an integration test".
- `.claude/settings.json`: PostToolUse hook running `gofmt -l` + `go vet ./...` on `*.go` edits.
- `ai-sessions/`: exported sessions, scrubbed of keys, emails, names (check with `grep -rniE 'sk-ant|@gmail|api[_-]?key'`).

- [ ] **Step 1:** Every command in README run once from clean clone; outputs match. Commit `docs: readme, decisions, claude.md, sessions`.

---

## Bonus backlog (only if time remains, in order)

A/B variants, scheduled sending — each needs its own short design before work.

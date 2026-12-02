# Smart Campaign Composer

A marketer writes what they want in plain language (Turkish or English). Claude turns it into an audience rule and SMS + email copy. The backend validates both. The marketer edits and approves. Messages go through a rate-limited, retrying queue to a mock provider, and a dashboard shows delivery live.

Built for the Insider One "AI Native Software Engineer" case. The brief is in [`docs/Smart Campaign Composer Case.md`](docs/Smart%20Campaign%20Composer%20Case.md). Design decisions and their trade-offs are in [`DECISIONS.md`](DECISIONS.md).

## Run it

Requirements: Docker with Compose v2.

```sh
docker compose up --build
```

Open http://localhost:8080. Click **Use the sample brief**, then **Create campaign**.

The app is a small console with a sidebar:
- **Campaigns:** every campaign with status, channels and progress, plus edit, duplicate and delete with undo.
- **Composer:** Brief → Audience → Draft → Approve, with SMS and email previews and an Approve summary.
- **Live send:** per-channel progress against the 100/s cap, retries, failures and the A/B result.
- **Audiences:** saved segments, each with a live count.
- **Templates:** saved briefs.
- **Settings:** the workspace name, and the sender every message carries.

There is a light and a dark theme.

Postgres, the seed data (5,000 fake users with event history), the mock SMS/email provider, the API and the web app all start with that one command.

### With a real Claude model

Without a key the app runs on a **mock LLM**: every brief gets the same sample campaign, and the UI shows a banner saying so. To use Claude:

```sh
cp .env.example .env   # then set ANTHROPIC_API_KEY=...
docker compose up --build
```

The default model is `claude-opus-5-5`. Set `ANTHROPIC_MODEL` to override it.

## Test it

```sh
make test         # everything, inside Docker: Go (with -race) + web tests. No API key needed.
make test-local   # same, on the host (needs Go 1.27 and Node 22; runs npm ci); Postgres still runs in Docker
```

The Go integration tests use a real Postgres and the mock provider with high fault rates. They cover:
- concurrent double-approve
- the 429, 5xx and timeout retry paths
- a lost provider response, so no double send
- a crashed worker's lease being reclaimed
- the 100/s cap
- consent filtering

`TestClaudeLive` runs only when `ANTHROPIC_API_KEY` is set.

## Architecture

```
 browser ──► web (nginx + Vue 3) ──/api──► api (Go) ──► Postgres  (data + queue)
                                             │  ▲
                                             │  └── Claude API (or mock LLM)
                                             └────► mock-provider (Go)  POST /sms, /email
```

- **`api`** is one Go binary. It serves JSON and SSE and runs the send workers as goroutines.
- **Audience.** Claude returns a JSON rule over a whitelist of fields: city, age, language, and cart/purchase/view events in the last N days. `internal/audience` validates it and builds parameterized SQL itself. The LLM never writes SQL. Consent filters are added by code. If part of a brief can't be expressed, it is refused (`Bu kısmı anlayamadım: …`), not approximated.
- **Content.** Claude streams one JSON object with SMS and email copy per audience language (Turkish, English and German). An A/B test is off by default. Turning it on in Drafts asks Claude for a variant B written from the saved copy, changing one element per channel the campaign sends on: the SMS text, and the email subject or body. Code checks that B differs from A in those elements only. `internal/content` checks the limits after filling placeholders with the longest real values, the placeholder whitelist (`{{first_name}}`, `{{city}}`), and unsafe HTML or links. Invalid output goes back to Claude with the exact errors, at most 2 times. The marketer's edits go through the same validator, and approve re-checks everything.
- **Sending.** Approve is a single transaction with a row lock and version check. It inserts one row per consenting (user, channel), protected by `UNIQUE(campaign_id, user_id, channel)`. Workers claim batches with `FOR UPDATE SKIP LOCKED` and a lease. One token bucket per channel enforces 100 msgs/s. Each provider call carries `Idempotency-Key: msg-<id>`.
- **Retries:**
  - `429`: wait for `Retry-After`; counted separately, at most 20.
  - `5xx`, timeout or network error: exponential backoff with full jitter (500 ms base, 30 s cap), at most 5 attempts.
  - other `4xx`: fail at once.
- **A/B test.** Approve splits the audience 50/50 with a stable hash of (campaign, user), so one user gets the same variant on both channels. The mock provider simulates clicks with a fixed rate per variant (2–12%). The API polls them from the mock's `GET /events` into `messages.clicked_at`. The dashboard compares click-through rates on each channel B changed, with a two-proportion z-test per channel. It names a winner only at p < 0.05 with at least 100 sent per side. Changing the channels turns the test off, since B tested the old set.
- **Tracking.** `GET /api/campaigns/{id}/events` (SSE) feeds the dashboard. `/healthz` checks the DB and that the workers are alive. `/metrics` serves Prometheus text.

```
cmd/api            wiring: config, migrations, seed, workers, HTTP
cmd/mockprovider   fake provider (env: FAIL_RATE, RATE_LIMIT_RATE, TIMEOUT_RATE, TIMEOUT_SLEEP_MS, LATENCY_MIN_MS, LATENCY_MAX_MS, MAX_RPS, SEED, PORT)
internal/audience  rule types, validation, Turkish-aware city folding, SQL builder
internal/content   copy validation, SMS encoding/segments, rendering
internal/llm       LLM interface, Claude client, scripted Fake
internal/compose   prompts + validate-and-repair loops
internal/send      approve, workers, retry policy, provider client, metrics
internal/store     schema, migrations, seed, queries
internal/httpapi   endpoints and SSE
web/               Vue 3 app (composer, dashboard, campaigns list)
```

## API

| Method | Path | What it does |
|---|---|---|
| POST | `/api/campaigns` `{brief}` | Claude builds the rule; returns rule, plain-English description, counts, languages |
| GET | `/api/campaigns` | list with per-status message totals |
| GET | `/api/campaigns/{id}` | campaign with validation errors |
| PUT | `/api/campaigns/{id}/rule` `{rule, version}` | marketer edits the rule; re-validated and recounted |
| PUT | `/api/campaigns/{id}/brief` `{brief, version}` | re-reads an edited brief into the same draft: new rule, old copy cleared; 409 if stale or not a draft, 422 if unsupported |
| GET | `/api/campaigns/{id}/generate` | SSE: `delta {attempt, text}`, then `done {content, content_b: null, version, errors}` or `error`; new drafts have no A/B test |
| GET | `/api/campaigns/{id}/variant` | SSE: Claude writes B from the saved copy (one element per channel); `delta`, then `done {content_b, version, errors}` or `error` |
| PUT | `/api/campaigns/{id}/name` `{name, version}` | rename a draft (1-60 characters); Claude proposes the first name with the rule |
| PUT | `/api/campaigns/{id}/content` `{content, content_b?, version}` | save edits (invalid edits are saved but block approval); omit `content_b` to send A only |
| POST | `/api/campaigns/{id}/approve` `{version, send_at?}` | 202 `{created, status}`, with status `approved` or `scheduled`. Or 409 (stale or already approved), or 422 (invalid, empty audience, or `bad_send_at`: `send_at` must be 1 minute to 30 days ahead, RFC 3339) |
| POST | `/api/campaigns/{id}/cancel` `{version}` | cancels a schedule and returns the campaign to draft; 409 `already_sending` once a message was picked up, or 409 `conflict` if it isn't scheduled or the version is stale |
| POST | `/api/campaigns/delete` `{ids}` | deletes the listed drafts and finished campaigns (1 to 100 ids) with their messages; 200 `{deleted, kept}`, where `kept` lists the ids that are live or already gone |
| GET | `/api/campaigns/{id}/events` | SSE: per-channel status counts, recent failures and the A/B result (`ab`: one comparison per channel B changed, null without B), every second |
| GET | `/api/stats/stream` | SSE: messages per second per channel |
| POST | `/api/campaigns/{id}/duplicate` | copies brief, rule, copy and A/B into a new draft (no LLM call); 201 campaign |
| GET, POST | `/api/segments` `{name, rule}` | saved audience rules with live `count {total, sms, email}`; the rule must pass the whitelist (422 `invalid_rule`), names are unique ignoring case (409 `name_taken`) |
| PUT, DELETE | `/api/segments/{id}` | rename or replace the rule; delete (204) |
| POST | `/api/audience/count` `{rule}` | counts a rule under consent, without a campaign, with the first six matching people |
| GET, POST, PUT, DELETE | `/api/templates[/{id}]` `{name, brief}` | saved briefs |
| GET, PUT | `/api/settings` | workspace name, SMS sender, email from name and address (an `example.com` address); GET also returns the read-only sending `rules` |
| GET | `/api/meta` | `{"llm": "mock"}` or `{"llm": "claude:<model>"}`; drives the mock banner |
| GET | `/healthz`, `/metrics` | health and Prometheus metrics |

## Known limits and what I left out

- **All bonus items done:** scheduled sending, A/B variants, per-language content (TR/EN/DE) and CI.
- **A/B clicks are simulated,** and the test is demo-sized: 100 sent per variant, with no fixed test window. Real SMS tests want thousands per variant, and often send the winner to the rest of the list afterwards. That is not built.
- **One API process.** The rate limiter lives in memory, so two `api` replicas would send 200/s per channel. Next step: a Postgres- or Redis-backed token bucket.
- **No fairness between campaigns.** Workers claim in `next_attempt_at` order, so a large campaign can delay a small one that starts later.
- **SMS limit is a literal 160 characters,** as the brief says. The UI shows the number of SMS parts as information, with the encoding in a tooltip. Turkish letters such as `ş ğ ı İ` force UCS-2, where one segment holds 70 characters. See DECISIONS.md.
- **The mock LLM ignores the brief.** It always returns the sample campaign, which keeps `docker compose up` usable without a key.
- **The rule editor** adds, changes and removes conditions (city, age, language, events) and channels, and "Reset changes" undoes edits. It only edits the AND list the model returned: every condition must hold, with no OR groups.
- **No authentication.** It's a single-tenant demo. The web port binds to `127.0.0.1` only. The API refuses cross-site requests: POST/PUT need `application/json`, and a foreign `Origin` gets `403`. It answers only to `localhost`; set `ALLOWED_HOSTS` in `.env` to serve another host name.
- **Measured throughput is 70–85 msgs/s per channel against the mock** (16 workers per channel). The injected 429s and their backoff keep it under the 100/s cap.

## Working with AI on this repo

`CLAUDE.md` holds the commands, layout and invariants. `.claude/settings.json` runs `gofmt` and `go vet` after every Go edit Claude makes (the hook needs `python3`). The Claude Code sessions used to build this are exported in [`ai-sessions/`](ai-sessions/).

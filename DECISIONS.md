# Decisions

Each entry gives what was decided, the alternatives, and why. "Builder's call" marks decisions made during implementation rather than in the design discussion.

## Architecture

### One Go service, with Postgres as both database and queue
- **Chosen:** a single `api` binary that serves HTTP and SSE and runs the send workers as goroutines. Postgres stores the data and is the queue (`FOR UPDATE SKIP LOCKED` plus leases). The mock provider and the web app are separate containers.
- **Rejected:**
  - *Separate api and worker services with Redis Streams* and a shared Redis rate limiter: they scale horizontally, but add two systems to run and test, and dedup still needs Postgres.
  - *RabbitMQ or NATS* with built-in retry and dead-letter queues: the most infrastructure, and it would hide the retry design the case asks for.
- **Why:** it meets every requirement with the fewest moving parts. The `UNIQUE` constraint gives dedup, leases give crash recovery, and both are in one transaction with the campaign state.
- **Cost:** the rate limiter is in-process, so two `api` replicas would double the rate. The upgrade path is a token bucket in Postgres (a row per channel, updated atomically) or in Redis.

### Go for the backend (over PHP)
- **Why:** goroutines, per-channel `rate.Limiter`, SSE with `http.Flusher` and context cancellation are all in the standard library or close to it. It builds to one static binary.
- **Cost:** more boilerplate than Laravel for HTTP and the DB layer. I kept it small with stdlib `net/http` routing (Go 1.22+ patterns) and `pgx`, with no ORM.

## LLM integration

### Claude returns a constrained JSON rule; the backend builds the SQL
- **Rejected:** letting Claude write SQL, even a "safe" `WHERE` fragment. The brief forbids it, and no prompt makes it safe.
- **How:**
  - Fields, operators and events are whitelists in `internal/audience/rule.go`.
  - The JSON Schema sent to Claude is generated from the same constants, so prompt and validator can't drift.
  - Values are always `$n` parameters. A test sends `İstanbul'; DROP TABLE users;--` as a city and checks that the count is 0 and the table is intact.

### Unsupported intent is refused, not approximated
- **Chosen:** when a brief asks for something the rule can't express ("ayakkabı seven kullanıcılar": users who love shoes), Claude must list it in `unsupported`, and the UI shows `Bu kısmı anlayamadım: …`.
- **Rejected:** best-effort mapping to the nearest field. Fewer dead ends, but the audience can be silently wrong, which is worse than a clear refusal for a tool that sends messages.
- **Later:** fuzzy suggestions the marketer confirms.

### Validate, then repair, at most 2 times
- Every answer is decoded with `DisallowUnknownFields` and then validated.
- On failure, the exact errors (`tr.sms.body: 163 characters after filling placeholders…`) go back to Claude as the next turn. After 2 repairs the user sees the errors.
- **Why 2:** the first repair fixes almost every length or placeholder slip, and more rounds add latency and cost for the rare stubborn case.
- **Rejected:** silently truncating long SMS text. That changes the copy without consent.

### Structured outputs on a streaming request
- **Chosen:** `output_config.format` with a JSON Schema on `client.Beta.Messages.NewStreaming`. Text deltas are forwarded to the browser over SSE, and the backend parses the full text when the stream ends.
- **Rejected:** a forced tool call to get JSON. `claude-opus-5-5` rejects forced `tool_choice`. Structured outputs do the same job.
- **Priority if a feature were missing:** validated JSON, then streaming, then refusal fallback. All three exist in Go SDK v2, so nothing was dropped.

### Model and settings (builder's call)
- **Model:** `claude-opus-5-5` (override with `ANTHROPIC_MODEL`).
- **Effort:** `low`, because the outputs are short and tightly specified. Thinking is left at the model's adaptive default.
- **Refusals:** server-side `fallbacks: "default"` re-serves a safety-classifier refusal on another model. A remaining `stop_reason: refusal` returns `502 llm_refused`, and `max_tokens` returns its own `502 llm_truncated` ("shorten the brief"), not the generic "could not be reached".
- **Schema subset (found by the first live run, 2026-12-02):** structured outputs reject `maxItems`, `uniqueItems` and a `minItems` other than 0 or 1 on arrays (400 `invalid_request_error`), so every two-channel A/B variant failed on real Claude while the mock passed. The B schema now says only `minItems: 1` with the element enum; "exactly one element per channel" is enforced by `content.ValidateB`, and a failure goes back to the model as a repair. Rejected: one schema property per channel (a different B shape for the UI and the database). Generic LLM errors are now logged with their cause, which is how this one was found.

### Refuse cross-site requests *(found in pre-PR review)*
- With no auth, any page the marketer visits could POST `text/plain` (no CORS preflight) and create, generate and approve a real send.
- **Fix:**
  - Bodies must be `application/json`, which forces a preflight the API never grants.
  - POST, PUT, `/generate` and `/variant` get `403` when they carry a foreign `Origin`, or a `Sec-Fetch-Site` other than `same-origin` or `none`. The second rule covers an `<img>` pointing at `/generate` or `/variant` from another site or another localhost port, which sends no `Origin`.
  - The API answers only to `localhost`, `127.0.0.1`, `::1` and the names in `ALLOWED_HOSTS`. That stops DNS rebinding, where an attacker's domain re-resolves to 127.0.0.1 and its `Host` and `Origin` agree.
  - nginx forwards the browser's `Host`, and the web port binds to `127.0.0.1`.
- **Rejected:** CSRF tokens. They need sessions the demo doesn't have, and the origin check plus the JSON-only rule cover the browser attack.

### Treat the brief as untrusted input
The prompt says the brief is data, not instructions. The real protection is the validators: whatever the model is talked into, only whitelisted rule shapes and limit-checked, placeholder-checked copy get through.

### A mock LLM at runtime when there is no key
- **Chosen:** with an empty `ANTHROPIC_API_KEY`, the same `LLM` interface is served by a scripted Fake that streams the canned sample campaign for any brief. A banner says so.
- **Rejected:**
  - *A keyword parser that guesses city and days.* It looks smarter, but it's real work and it would blur which part is the LLM.
  - *Refusing every brief except the sample.* That feels broken to a reviewer.
- **Tests** script the same Fake with bad answers: invalid JSON, a 200-character SMS, an unknown field, an unknown placeholder, a refusal.

## Content rules

### The SMS limit is a literal 160 characters
- **Chosen:** the brief says "SMS en fazla 160 karakter" (SMS at most 160 characters), so 160 characters is the hard limit. The UI also shows the number of SMS parts, for example `142/160 · 3 SMS parts`, with the encoding in a tooltip and a short note when Turkish letters split the message.
- **The real limit:** any of `ş ğ ı İ ç` (or an emoji) forces UCS-2 encoding. A single UCS-2 segment holds 70 characters, or 67 per part when the message is split. Most Turkish copy therefore costs 2–3 segments.
- **Rejected:**
  - *A one-segment limit:* 160 characters for GSM-7 text, 70 for UCS-2. Cheapest to send, but Turkish copy gets cramped.
  - *Stripping Turkish characters* (ş→s). It looks unprofessional.
- **Next step:** if cost matters, the one-segment limit is a one-line change in `content.Validate`, since `Encoding()` already exists.

### Limits are measured after filling placeholders with the longest real value
`{{first_name}}` is 14 characters as a template, but the audience's longest first name may be 16 (the seed includes one on purpose). Checking the template alone would let real messages go over 160. `audience.Stats` returns the longest `first_name` and `city` in the audience, and both the validator and the UI counter use it.

### Copy is plain text, and only the channels being sent are checked
- Any tag-like `<x`, `</` or `<!`, and any `javascript:`, is rejected in every field. A plain `3 < 4` is fine.
- **What counts as a link** (`content.findLinks`):
  - anything after a scheme or `//`, IP hosts included;
  - anything starting with `www.`;
  - a dotted host followed by a port, path, query or fragment whose last label is letters (`is.gd/x`, `evil.top:8080/login`, `evil.top?ref=1`);
  - a bare IPv4 host with a port or path (`192.168.0.1/x`);
  - a bare host ending in a listed suffix (`trendyol.com`).
- Copy may contain only links that appear in the brief, compared case-insensitively and without the scheme. Any other link is rejected in every field. The whole dotted host is compared, so `shop.com.evil.top/login` doesn't match a brief's `shop.com`. *(found in pre-PR review)*
- **Why not one regex:** a generic `word.word` pattern rejected ordinary copy (`bitti.Hemen`, `Dr.Smith`, `2.el`), and a suffix-only pattern missed `is.gd/x`. Go's regex has no lookahead, so candidates are matched greedily and judged in code. English-word suffixes (`shop`, `online`, `click`) are left out of the list so `out.Shop now` stays plain copy.
- **Cost:**
  - These still pass: a bare domain with an unlisted suffix and nothing after it, and obfuscated links (`bit[.]ly`, full-width dots, IDN hosts).
  - These are rejected although they're plain copy: dotted words with a slash (`S.M.L.XL/XXL`), and a listed suffix right after a period with no space (`up.Me`).
  - A real deployment would use a URL-extraction library.
- The email subject must be one line, so no header injection.
- An SMS-only campaign ignores the email fields, and the reverse. Before this fix, a hidden, invalid field could block approval with nothing on screen to fix. *(found in final review)*

### Placeholders
- Exactly `{{first_name}}` and `{{city}}`.
- Anything else in braces is rejected (`{{ first_name }}`, `{{first_name}`, `{{last_name}}`), so a literal `{{...}}` never reaches a phone.
- **Cost:** copy can't contain literal braces.

### Content per user language (bonus)
- The audience's languages (`tr`, `en`, `de`) decide which variants Claude must write. The schema requires exactly those.
- Each user gets their language's variant. Approve renders it in SQL (`CASE u.language …`), which is one `INSERT … SELECT` per channel.
- **Several languages in one rule.** The language condition takes `eq` with one language or `in` with a list, like city. The composer shows the three languages as toggles. Rejected: one condition per language, which AND would make impossible to match.
- **German customers by conversion.** `store.Seed` makes every tenth user German (German names, same id, consent and events) whenever no German user exists yet. A fresh database and one seeded before German end up with the same customers, with no reset. Migration 007 widens the `language` check. Rejected: generating German users in the seed loop, which leaves existing databases without them; and a reset, which deletes the marketer's campaigns.

## Sending and reliability

### Idempotent approve
- `Approve` locks the campaign row (`FOR UPDATE`), checks `status = draft` and the client's `version`, re-validates rule and content, and inserts the messages with `ON CONFLICT DO NOTHING`. All of it runs in one transaction.
- 10 concurrent approvals produce exactly one winner, one set of rows, and 9 × `409`.
- Rule and content edits use the same optimistic `version`.

### Dedup applies within a campaign only
- `UNIQUE (campaign_id, user_id, channel)`. A later campaign may message the same user again on purpose.
- **Rejected:** cross-campaign dedup by content hash. It catches human double-sends, but blocks intentional re-sends.

### Leases, idempotency keys, and the lost-response case
- Workers claim with a lease (30 s) and a random `lease_token`.
- Before each send, the worker renews the lease and skips the row if it was lost. A limiter wait or a hanging provider can outlast a lease, so the check happens per message, not per batch. Every status update requires the token and returns `ErrLeaseLost` when it no longer matches.
- `TestStaleLeaseCannotUpdate` proves a stale worker can't change a reclaimed row.
- Each provider call sends `Idempotency-Key: msg-<id>`. The id is stable across retries, and the mock provider returns the original `202` for a repeated key.
- That makes "the provider sent it but we timed out" safe. `TestFaultyProvider` runs with a 10% timeout rate. It asserts that replays really happened (the mock's `replayed` counter is above 0) and that no recipient got two messages.

### Retry policy
- **`429`:** wait `Retry-After` (default 1 s). Counted in `throttle_attempts`, capped at 20, so throttling alone doesn't use up the error budget. *(builder's call)*
- **`5xx`, timeout, connection error:** exponential backoff with full jitter, `rand × min(30 s, 500 ms × 2^(n-1))`, at most 5 attempts, then `failed`.
- **Other `4xx`:** `failed` at once. The request itself is wrong, so retrying won't help.

### Rate limit: one token bucket per channel, 100/s, burst 1
- Shared by all of that channel's goroutines (16 per channel).
- With 4 goroutines, throughput stayed around 50/s against the mock's 20–200 ms latency, so I raised it to 16. *(builder's call)*
- `TestRateLimit` checks that 1,500+ SMS take at least about 15 s.

### Several campaigns can send at once (builder's call)
- The 100/s cap is global per channel. Workers claim in `next_attempt_at, id` order.
- **Shortcut:** no fairness between campaigns. Round-robin claiming by campaign would fix it.

### Empty audience blocks approval (builder's call)
A campaign with zero consenting users on every selected channel returns `422 empty_audience`.

### Graceful shutdown (builder's call)
On SIGTERM the HTTP server stops accepting connections and workers stop claiming. The signal cancels every running request, and their transactions roll back, so open dashboard streams don't hold the exit. In-flight sends finish and are recorded. Leased but unsent rows are released back to the queue instead of waiting for the lease to expire.

### Deleting campaigns (builder's call)
The Campaigns page can select campaigns, or all of them at once, and delete them after a confirm. Only drafts and finished campaigns can be deleted. `POST /api/campaigns/delete {ids}` locks the rows, deletes the drafts and done campaigns with their messages in one transaction, and returns the rest as `kept`. Locking the campaign serializes the delete with Approve, so a draft approved meanwhile is kept, not deleted half-queued.
- **Rejected: deleting live campaigns.** Workers hold leases on approved, scheduled and sending messages. A scheduled campaign is cancelled first, which turns it back into a draft.
- **Rejected: a soft delete (an `archived` flag).** Nothing in the app reads old campaigns back. A hard delete keeps every query free of an extra filter.
- **Rejected: one `DELETE` per id.** "Delete all" would then be many requests that can half-succeed. One request answers for the whole selection.

## Scheduled sending (bonus)

Design: `docs/superpowers/specs/2026-11-27-scheduled-sending-design.md`.

- **Freeze at approval.** Approving with `send_at` creates the message rows right away, with `next_attempt_at = send_at`, and sets the campaign to `scheduled`. The existing workers already claim only due rows, so there is no new component. The count on the button is exact.
  - **Rejected:** building the audience at send time. It's always current, but needs a trigger to create rows later, and the approve screen could only show an estimate.
  - **Rejected:** `pg_cron` or a cron container. New infrastructure for what one column already does.
- **Consent is re-checked at send time.** `ClaimBatch` returns each user's current consent for the channel. A withdrawn consent makes the row `skipped` ("consent withdrawn") with no provider call, and `messages_skipped_total` counts it. Skipped rows count as finished, so the campaign still completes.
- **Cancel only, and all or nothing.** Cancel locks the campaign, requires `scheduled`, and deletes the rows only if every one is still `queued`. Otherwise it rolls back with `409 already_sending`, so a schedule is never half-cancelled. Cancel takes the message rows with `FOR UPDATE NOWAIT` after the campaign lock. A row it can't lock at once is being claimed, so the answer is `already_sending`. Waiting for that row instead would deadlock, because `ClaimBatch` takes the rows first and the campaign second; the final review caught this. The campaign returns to draft, and saved drafts reopen at `#/compose/{id}`.
  - **Rejected:** editing the time in place. More UI for little gain over cancel and re-schedule.
- **Window:** 1 minute to 30 days ahead, checked on the server (`send.ErrBadSendAt`) and explained in the UI. Times are picked and shown in Europe/Istanbul. `shortcut:` the UI converts with Turkey's fixed UTC+3, which has held since 2016.

## A/B variants (bonus)

Design: `docs/superpowers/specs/2026-11-27-ab-variants-design.md`.

- **A real split test, not "pick one of two drafts".** A first design showed the marketer two drafts to choose from. It was replaced because nobody would receive the other version, so nothing is tested. Now both versions go out, each to half of the audience.
- **Opt-in, written on demand.** A/B is a switch in Drafts that starts off; turning it on calls Claude (`GET /variant`) to write B from the copy as saved, so the marketer's edits to A carry into B. Drafts are A only. **Rejected:** writing B with every draft and hiding it until needed (most campaigns would pay for a B nobody sends), and having the marketer write B (the hypothesis is the part Claude helps with). The earlier always-on B also broke when the channels changed: an SMS-text B became invalid for an email-only campaign, which blocked approve and scheduling with no visible reason.
- **One element per channel, enforced in code.** B names one `varies` element for each channel of the rule (`sms_body`; `email_subject` or `email_body`), so both channels are tested. `content.ValidateB` requires every other field to be byte-equal to A in every language, and each named element to differ. The composer's B tab makes only those fields editable; edits to a shared field in A are copied into B. Changing the channels drops B on the server (`store.SetRule`), and the composer says so. Old campaigns stored `varies` as one string; `content.B` still reads them. **Cost:** the B group gets both changes, so a channel's result says B's SMS beat A's SMS, not which of the two changes moved a user who reads both.
- **B is written from A.** The model sees A while writing B, so it can make the change deliberate. **Rejected:** two parallel calls. They can't see each other, and they often return near-identical copy.
- **Split:** `hashtext(campaign_id || ':' || user_id) & 1`. It is stable, so a user gets the same variant on both channels and on every retry, and it differs between campaigns. `& 1` is used, not `abs(...) % 2`, because `abs()` overflows on the minimum int4.
- **Compared per channel.** The live view shows one A/B comparison for each channel B changed, against that channel's element. Pooling SMS and email clicks would mix two different tests.
- **Simulated clicks, collected by polling.** The provider call carries `tags {campaign, variant}`, like real provider metadata. The mock clicks at a fixed rate per (campaign, variant) and serves clicks on `GET /events?after=`. The API polls every 2 s and matches each click by our `Idempotency-Key`, not by the provider's id. A click can therefore be recorded even when the send response was lost and the retry is still pending. `MarkClicked` records each click once, so the cursor can live in memory.
  - `shortcut:` real providers push signed webhooks. Polling avoids opening an inbound endpoint for a demo.
  - **Rejected:** having the mock return "clicked" in the send response. Clicks happen after delivery.
- **Significance:** a pooled two-proportion z-test. The verdict needs p < 0.05 and at least 100 sent per variant. Until then it reads "not significant yet". **Rejected:** showing the higher CTR as the winner straight away. Early leads are mostly noise.

## Frontend

- **Edits are saved one at a time,** each with the version the previous save returned. Approve stays off while an edit is unsaved or a save failed, so what gets sent is what is on screen. *(found in final review)*
- **Errors from `/generate` arrive as SSE `error` events,** including ones raised before streaming starts, such as an empty audience. A campaign without drafts always shows a "Write drafts" button. *(found in final review)*

- **One workspace, not a wizard.** Brief and audience on the left, drafts on the right, approve bar at the bottom. The marketer sees the brief while editing copy, and changing the rule updates the counts in place.
- **Editable rule chips.** The marketer can change a city, an age, a language or a day count, or remove a condition. The server re-validates and recounts. Drafts are kept and re-checked. If the audience's languages change, the UI offers to write the drafts again. Rule edits are locked after approval.
- **Streaming into the fields.** `partialContent()` reads fields out of the half-received JSON, so copy appears in the right textarea as Claude writes it. The final content always comes from the validated `done` event.
- **Client checks mirror the server** (`web/src/lib/sms.js` and `internal/content` share test cases) for instant feedback. The server stays authoritative, and approve re-validates.
- **Dashboard (option B):** counts per channel, a messages-per-second chart against the 100/s line, and the recent failures with reason and attempt number. The point is to make retries and throttling visible.
- **No UI framework or chart library.** The chart is about 30 lines of inline SVG.
- **Enterprise console redesign (the user's call, 2026-12-01).** The app follows the enterprise-console direction picked from 20 design explorations (kept out of the repo): a sidebar shell (Campaigns, Audiences, Templates, Settings), a campaign table with a details drawer, the composer with a sticky Approve summary, and a live send page. It replaces the "Registered post" look below. Spec and plan: `docs/superpowers/specs/2026-12-01-enterprise-console-redesign-design.md`, `docs/superpowers/plans/2026-12-01-enterprise-console-redesign.md`.
  - **Segments are real and validated twice.** A saved segment is a full rule that passes `audience.Validate` on save; applying it in the composer goes through `PUT /rule`, which validates again. Applying replaces only the conditions and keeps the campaign's channels, so a segment can never silently add or drop SMS or email. Rejected: segments as conditions only (a second rule type and its own validation), and replacing channels with a warning.
  - **Templates are saved briefs.** "Use this template" fills the composer's brief; Claude writes the rest. Rejected: templates with stored copy, which would skip the per-audience validation.
  - **Settings own the sender; the sending rules are read-only and come from the code's constants** (`send.RatePerChannel`, `send.MaxAttempts`, the content limits), so the page cannot drift from what the system does.
  - **The sender is snapshotted at approve** into `campaigns.sender` and sent as `from` on every provider call; the mock rejects a message without one. Editing Settings never changes an approved or sending campaign. Rejected: reading Settings at send time (a mid-send edit would split a campaign across two senders).
  - **Duplicate copies on the server** (brief, rule, content, A/B) into a new draft with no LLM call. Rejected: re-posting the brief, which spends a model call and loses edited copy.
  - **Delete with undo.** Rows hide at once and `POST /campaigns/delete` runs after 6 s unless undone; the pending state lives in a module, so leaving the page neither cancels nor loses it. Finished campaigns still ask first. Rejected: a soft-delete column (more server state for the same outcome).
  - **English-only interface, light and dark themes.** The theme follows the system until the user picks one (saved in `localStorage`), and is set before first paint. Rejected: a TR/EN interface switch for now (message copy is already per-language).
  - **The composer shows one step at a time**, as the prototype does, with the summary card beside every step. A first build kept all four steps on one long page so every guardrail stayed visible together; it read as one undifferentiated form. The summary now carries the guardrails instead: it is there from the first screen and its status line always says why approval is blocked. The steps are hidden with `v-show`, not removed, so a half-edited draft or staged audience survives switching steps.
  - **Campaigns have a short name, proposed by Claude.** The rule answer carries a `name` (1-60 characters), validated and repaired like the rule. The marketer can rename a draft in the summary. A new brief fills an empty name but never overwrites one the marketer typed. Campaigns from before the column show the brief's first line. **Rejected:** keeping the brief as the title (two-line headings, a list of rows that read alike) and a name derived in code from the rule (it cannot say what the offer is).
  - **A step's tick means the marketer looked, not just that it validates.** The step bar ticks Audience and Drafts only after they were opened. Ticks for steps nobody had seen invited skipping the review the product exists for.
  - **Drafts has one live preview.** The editors sit on the left; on the right, a "Live preview" shows the SMS on a phone or the email in an inbox, switched by an SMS/Email control and by whichever field has focus. Rejected: a preview beside each editor, which doubled the device chrome and pushed the email editors down by the phone's height.
  - **Approve shows the words, not the counts.** The Approve step shows the SMS and email subject per language (A and B where B differs), filled in for the preview person, and the button explains its total ("11 messages: 5 SMS + 6 emails to 10 people"). The first click reads "Review and approve…"; only the second says "send". Counts stay in the summary beside it.
  - **The audience preview lists real matches.** `POST /api/audience/count` also returns the first six matching users (name, age, city, language, consent per channel) from `audience.Sample`, which reuses the whitelisted `Where`. A separate endpoint was rejected: the sample always goes with a count, and one request keeps them consistent.
- **Visual world: "Registered post" on the Insider-aligned theme (the user's call, 2026-11-30; replaced on 2026-12-01).**
  - The palette and fonts come from `docs/mockups/theme.css`: cream ground, ink, coral, aqua fills, Red Hat Display, Figtree and Red Hat Mono. The fonts are self-hosted in `web/public/fonts`, so the app makes no external requests.
  - The signature is the send slip, a perforated receipt whose stub holds Approve and which a dated postmark franks, plus a Dashboard "delivery register".
  - Coral marks only the one action that can run now. Aqua is only a fill under ink, and nothing has a drop shadow.
  - Rejected:
    - the earlier neutral IBM Plex / indigo world, because it read as a generic template;
    - three other directions from an Impeccable roll: a press proof, a gate board and the plain category standard.
  - DESIGN.md is generated from the built code.
- **A finished send shows a receipt, not a monitor.** The throughput chart reads the global stats stream, so it says nothing about a campaign that is done. It is shown only while a campaign is queued or sending. A finished one gets one line ("788 sent · 0 failed") and a "What was sent" section with the audience and the copy.
- **Rule conditions read as sentences and open in place.** Which conditions are being edited is kept in a `WeakSet` outside the condition objects, because the server parses the rule strictly and would reject an extra UI field.

## Testing

- `make test` runs everything in Docker: Go with `-race` against a real Postgres, and Vitest in Node. Reviewers need only Docker.
- **Integration over mocks for the send path.** The Postgres behaviour (`SKIP LOCKED`, unique constraints, leases) is the thing under test.
- `testutil.DB` gives each test a fresh schema, so tests can run in parallel without cleanup.

## Bugs found by tests

- **Deadlock on concurrent approve.** Ten approvals each held a pooled connection while waiting on `FOR UPDATE`. The winner then asked the pool for a second connection to count the audience, and none was free. Fix: `audience.Count` and `Stats` take a `Querier` (pool or tx), and Approve passes its tx. Caught by `TestApproveConcurrent`.
- **Untyped SQL parameter.** The email insert built an unused SMS render first, which left `$1` unreferenced (`SQLSTATE 42P18`). Fix: build renders per channel. Caught by `TestSendHappyPath`.
- **Cancel deadlocked with the first claim** (scheduled sending). Cancel and `ClaimBatch` took the same two locks in opposite order. Fix: `NOWAIT` on the rows. Caught by the final review and pinned by `TestCancelRacingClaimNeverErrors`.
- **`Dockerfile.go` broke `go test ./...`.** Go read it as a source file. Fix: renamed it to `go.Dockerfile`. Caught by running `make test` from a clean clone.

## Turkish handling

- City matching uses `FoldTR`, which lowercases and maps `İ I ı i` to `i`. Marketers type `Istanbul` and `ISTANBUL`, and Go's `strings.ToLower("İ")` gives `i̇` (two runes). Other letters stay distinct, so `Muğla ≠ Mugla`. The seed stores a folded `city_fold` column.
- **Cost:** two city names that differ only by `ı`/`i` would collide. There are none in Turkey's provinces.
- Seed names include `ş ğ ı İ ç ö ü`, plus one deliberately long name to exercise the longest-placeholder check.

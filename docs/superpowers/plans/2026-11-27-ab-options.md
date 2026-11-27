# A/B Variants Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Claude writes a control (A) and a one-element variant (B). Approval splits the audience 50/50. Simulated clicks come back from the mock provider, and the dashboard compares the CTR of each version with a significance verdict.

**Architecture:**
- `content` holds A. New columns hold `content_b` and `varies`.
- `send.Approve` assigns each row a variant with a stable hash.
- The provider payload carries the variant as a tag. The mock provider simulates clicks and serves them from `GET /events`.
- A poller goroutine copies the clicks into `messages.clicked_at`.
- `/events` (SSE) adds per-variant totals and a z-test.

**Tech Stack:** Go, pgx, Vue 3. No new dependencies.

**Spec:** `docs/superpowers/specs/2026-11-27-ab-variants-design.md`

## Global Constraints

- `varies` must be one of `sms_body`, `email_subject`, `email_body`, and must belong to a rule channel.
- Every other field must be byte-equal between A and B in every language. The `varies` field must differ in at least one language.
- Error paths are prefixed `a.` or `b.`.
- The variant is `abs(hashtext(campaign_id::text || ':' || user_id::text)) % 2`: 0 is `a`, 1 is `b`.
- Mock click rate per (campaign, variant): 2–12%, from a hash. Each delivery has at most one click, 1–20 s after delivery.
- Poll `/events` every 2 s. The update is `clicked_at IS NULL`-guarded.
- Verdict: `B wins` or `A wins` when p < 0.05 and each side has at least 100 sent. Otherwise `not significant yet`.
- The UI labels clicks as "simulated".
- A campaign with `content_b` NULL behaves exactly as today: all rows are `a`.

## Review Focus

1. **Variant mix-up:** a row's body must come from its own variant's copy in the user's language. Task 2 tests this.
2. **Clicks counted twice:** a replayed delivery, or seeing the same event twice, must not double-count. Tests are in Tasks 3 and 4.
3. **The one-variable check with an SMS-only rule:** `varies=email_subject` is rejected. Task 1 tests this.
4. **Edits in the composer that break the one-variable rule:** `PUT /content` returns the `b.` errors in the view. Task 5 tests this.
5. **Old A-only campaigns:** the dashboard hides the A/B panel and approve works. Tests are in Tasks 5 and 6.

---

### Task 1: Generate A and B

**Files:**
- `internal/content/content.go` (or a new `internal/content/ab.go`)
- `internal/compose/compose.go`
- `internal/compose/prompts/content.tmpl`
- `internal/llm/fake.go`
- Tests: `internal/content/*_test.go`, `internal/compose/compose_test.go`

**Interfaces (produces):**
- `type B struct { Varies string \`json:"varies"\`; Content Content \`json:"content"\` }`
- `type Pair struct { A Content \`json:"a"\`; B B \`json:"b"\` }`
- `var Elements = []string{"sms_body","email_subject","email_body"}`
- `func PairSchema(langs, channels []string) json.RawMessage`
- `func ValidateB(a Content, b B, langs, channels []string, longest Longest, brief string) []FieldError` checks only B: `varies`, the one-variable rule, and `ValidateChannels` with a `b.` prefix.
- `func ValidatePair(p Pair, ...) []FieldError` = `ValidateChannels(A)` with an `a.` prefix, plus `ValidateB`.
- `Generator.Content(...) (content.Pair, error)`.

- [ ] Tests (each fails first):
  - `TestContentReturnsPair`
  - `TestContentRepairsSecondVariedField`: the repair turn has `b.tr.sms.body` and no `a.` paths.
  - `TestContentIdenticalBRejected`
  - `TestVariesOutsideChannelsRejected`
  - Adapt the existing content tests.
  - `TestCannedSamplePassesValidators`: the canned pair is valid and varies `sms_body`, with a new CTA.
- [ ] Implement, `go test ./internal/... -race` passes, commit `feat(compose): generate a control and a one-element variant`.
  - `stream.go` stores `pair.A` until Task 5.

### Task 2: Split at approval

**Files:**
- `internal/store/migrations/004_ab.sql`: `content_b`, `varies`, `messages.variant`, `messages.clicked_at`.
- `internal/store/campaigns.go`: `Campaign.ContentB *content.B` (with `json:"content_b"`; it carries `varies`).
- `internal/send/approve.go`
- Test: `internal/send/send_integration_test.go`

**Interfaces:**
- `store.SetContent(ctx, db, id, version, a content.Content, b *content.B)`. A nil `b` clears it. Update the callers.
- `store.Message.Variant string`.
- `Approve` returns `(Created, error)`, where `type Created struct{ Total, A, B int }`. Update the callers. The JSON becomes `created`, plus `split: {a, b}`.
- `Approve` re-validates B with `ValidateB`; `ErrInvalidContent` otherwise.

- [ ] Tests:
  - `TestABSplit`: there are more than 200 eligible users, each side has 40–60%, and no user has two different variants across channels.
  - Every `b` row's body equals B's copy rendered for that user.
  - `TestAOnlyAllA`.
- [ ] Implement, pass, commit `feat(send): split the audience between A and B`.

### Task 3: Mock clicks

**Files:**
- `internal/mockprovider/provider.go`
- `internal/send/provider.go`: the payload `tags`.
- Test: `internal/mockprovider/provider_test.go`

**Interfaces:**
- The request body accepts `tags map[string]string`.
- `GET /events?after=<seq>` returns `{"events":[{"seq":n,"provider_message_id":"...","at":"RFC3339"}]}`. It lists only events that are already due, at most 1000, in `seq` order.
- `Config.ClickDelayMin/Max` default to 1 s and 20 s. Tests set them to 0.
- `Stats.Clicks int`.

- [ ] Tests:
  - The rate is stable for the same (campaign, variant) and differs across variants for some seed.
  - A replayed key never adds a second click.
  - `after` pages correctly.
- [ ] Implement, pass, commit `feat(mock): simulated clicks`.

### Task 4: Click poller

**Files:**
- Create `internal/send/clicks.go`.
- `cmd/api/main.go`: wiring.
- `internal/store/messages.go`: `MarkClicked`.
- Test: `internal/send/send_integration_test.go`

**Interfaces:**
- `func PollClicks(ctx, db, baseURL string, every time.Duration, m *Metrics)`.
- `store.MarkClicked(ctx, db, providerID string, at time.Time) (bool, error)`.
- Metric `messages_clicked_total{channel,variant}`, counted only when `MarkClicked` returns true.

- [ ] Tests:
  - `TestClicksRecordedOnce`: a full send against the mock with a 100% click rate (a test config field `ClickRate` overrides the hash). Every sent row has `clicked_at`. A second poll from cursor 0 changes nothing, and the metric equals the row count.
- [ ] Implement, pass, commit `feat(send): poll simulated clicks`.

### Task 5: API

**Files:**
- `internal/httpapi/stream.go`: generate stores the pair, and `/events` adds `variants` and `test`.
- `internal/httpapi/campaigns.go`: `putContent` and the view errors include `ValidateB`.
- Create `internal/send/abtest.go`.
- `internal/store/messages.go`: `VariantTotals`.
- Tests: `internal/httpapi/api_test.go`, `internal/send/abtest_test.go`.

**Interfaces:**
- `func ZTest(sentA, clickA, sentB, clickB int) (lift, p float64, verdict string)`.
- `store.VariantTotals(ctx, db, campaignID) (map[string]struct{Sent, Clicked int}, error)`. A row counts as sent when its status is `sent`.
- The `/events` status adds `variants` (null when A-only) and `test`.

- [ ] Tests:
  - `ZTest(1000,50,1000,80)`: p ≈ 0.0068 (±0.001), verdict `B wins`.
  - `ZTest(50,1,50,10)` gives `not significant yet`, because each side has fewer than 100 sent.
  - `TestGenerateStoresB`.
  - `TestPutContentWithoutBMakesAOnly`.
  - `TestPutContentBreakingOneVariableShowsErrors`.
  - `TestPutBriefClearsB`.
  - `TestEventsCarryVariants`.
- [ ] Implement, pass, commit `feat(api): A/B results`.

### Task 6: Web

**Files:**
- `web/src/views/Composer.vue`
- `web/src/views/Dashboard.vue`
- Create `web/src/components/ABPanel.vue`.
- `web/src/lib/sms.js`: `partialContent` handles `{a, b:{varies, content}}`.
- `web/src/api.js`: `putContent(id, content, contentB, version)`.
- Tests: `Composer.test.js`, `Dashboard.test.js`.

**Behavior:**
- Tabs "A · control" and "B · tests <element label>". In the B tab, only the `varies` field is editable. The other fields are read-only and mirror A (editing A updates B's copies).
- A "Send A only" button sends no `content_b`.
- The approve text reads "Send A/B test to N (≈a / b)".
- Dashboard: `ABPanel` shows sent, clicks and CTR per variant, the verdict, and a "Clicks are simulated by the mock provider" note. It is hidden when `variants` is null.

- [ ] Tests: the tabs render, the B tab makes only the `varies` field editable, "Send A only", and the panel verdict.
- [ ] Implement, `npx vitest run` passes, commit `feat(web): A/B editor and results panel`.

### Task 7: Docs, verify, PR

- [ ] README (features, API, Known limits) and DECISIONS.md (the A/B entry, with the rejected approaches and the polling shortcut).
- [ ] `make test` passes. Browser check: generate, see the tabs, approve, and watch the panel fill with simulated clicks.
- [ ] Push, open the PR with the template, and merge when CI passes.

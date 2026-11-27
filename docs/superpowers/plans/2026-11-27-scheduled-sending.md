# Scheduled Sending Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Approve a campaign for a later time, re-check consent at send time, and allow cancel until the first message is claimed.

**Architecture:** Approve creates the message rows with `next_attempt_at = send_at` and sets the campaign to `scheduled`. The existing workers pick the rows up when they come due. The claim moves the campaign to `sending`, and the worker marks rows whose consent was withdrawn as `skipped`. Cancel is one transaction that deletes the rows only if all are still `queued`.

**Tech Stack:** existing Go + pgx + Vue 3; no new dependencies.

**Spec:** `docs/superpowers/specs/2026-11-27-scheduled-sending-design.md`

## Global Constraints

- `send_at` window: at least now + 1 minute and at most now + 30 days (server clock); otherwise `422 bad_send_at`.
- API times are RFC 3339 (UTC or with offset). The UI picks and shows Europe/Istanbul time.
- New campaign status `scheduled`; new message status `skipped` (final), with reason `consent withdrawn`.
- Cancel works only while `status = 'scheduled'` and every row is still `queued`. Otherwise `409 already_sending`. It deletes the rows and sets `status = 'draft'`, `send_at = NULL`, `version + 1`.
- New metric `messages_skipped_total{channel}`.
- Send-path changes need integration tests in `internal/send/send_integration_test.go` (CLAUDE.md).

## Review Focus

1. **Cancel racing the first claim** leaves either all rows or none. Test in Task 2.
2. **`send_at` with an offset** (`2026-11-28T14:00:00+03:00`) is stored as the same instant (11:00 UTC). Test in Task 3.
3. **No early sends.** Workers running before `send_at` deliver nothing. Test in Task 1.
4. **Consent withdrawn:** the message ends `skipped`, and the campaign still reaches `done`. Test in Task 1.
5. **Cancel, then re-approve** with the returned version works, and still creates no duplicates. Test in Task 2.

---

### Task 1: Schedule at approval, skip on withdrawn consent

**Files:**
- Create: `internal/store/migrations/003_scheduled.sql`
- Modify: `internal/send/approve.go` (signature), `internal/store/messages.go` (`ClaimBatch`, `MarkSkipped`, `FinishCampaigns`, `statuses`, `Progress`), `internal/send/worker.go` (skip branch)
- Update callers: `internal/send/send_integration_test.go`, `internal/httpapi/campaigns.go` (pass `time.Time{}` for now; Task 3 wires the real value)
- Test: `internal/send/send_integration_test.go`

**Interfaces:**
- Produces:
  - `func Approve(ctx context.Context, db *pgxpool.Pool, campaignID int64, version int, sendAt time.Time) (int, error)`. A zero `sendAt` means send now, as today.
  - `var ErrBadSendAt` (`sendAt` outside the window).
  - `store.Message` gains a final field `Consent bool`, computed in `ClaimBatch`'s RETURNING from `users` for the message's channel.
  - `func MarkSkipped(ctx, db, m Message, reason string) error`, guarded by the lease like the other Mark* updates.
  - `store.Progress` gains `SendAt *time.Time \`json:"send_at"\``.
- Migration 003:
  - `campaigns.send_at TIMESTAMPTZ`
  - `campaigns_status_check` replaced to add `'scheduled'`
  - `messages_status_check` replaced to add `'skipped'`

- [ ] **Step 1: Failing tests**
  - `TestScheduledSendWaits`:
    1. Approve with `sendAt = now + 2s`.
    2. The campaign status is `scheduled`.
    3. Run the workers for 1s: mock `/stats` shows 0 deliveries and the status is still `scheduled`.
    4. Keep running until done (deadline 20s): every eligible recipient got exactly 1 message, and the status is `done`.
  - `TestWithdrawnConsentIsSkipped`:
    1. Approve an SMS-only campaign with `sendAt = now + 2s`.
    2. Set `sms_opt_in = false` for one recipient.
    3. Run until done: that user has no delivery, their row is `skipped` with `last_error = 'consent withdrawn'`, and the campaign is `done`.
  - `TestApproveRejectsBadSendAt`: `now - 1m`, `now + 30s` and `now + 31d` each return `ErrBadSendAt`, and no rows are created.
- [ ] **Step 2:** `make test-local` (or `go test ./internal/send/`) fails: compile error on the new signature, or assertion failures.
- [ ] **Step 3:** Implement. `ClaimBatch`'s `started` CTE moves campaigns from `status IN ('approved','scheduled')` to `sending`. `FinishCampaigns` treats `scheduled` like `approved`. The worker calls `MarkSkipped` without calling the provider when `!m.Consent`, and adds `messages_skipped_total{channel}`. `statuses` includes `skipped`.
- [ ] **Step 4:** `go test ./internal/... -race` passes. Commit `feat(send): schedule at approval, skip withdrawn consent`.

### Task 2: Cancel a schedule

**Files:** Create `internal/send/cancel.go`. Test: `internal/send/send_integration_test.go`.

**Interfaces:**
- Produces:
  - `func Cancel(ctx context.Context, db *pgxpool.Pool, campaignID int64, version int) (newVersion int, err error)`
  - `var ErrAlreadySending`
  - Returns `ErrConflict` if the campaign isn't scheduled or the version is stale.
- Algorithm (one transaction):
  1. `SELECT … FOR UPDATE` on the campaign.
  2. Check `status = 'scheduled'` and the version.
  3. `DELETE FROM messages WHERE campaign_id=$1 AND status='queued'`, and compare the deleted count with `count(*)` taken before the delete. If they differ, roll back and return `ErrAlreadySending`.
  4. `UPDATE campaigns SET status='draft', send_at=NULL, version=version+1, approved_at=NULL`.

- [ ] **Step 1: Failing tests**
  - `TestCancelBeforeSend`: schedule `now + 1h`, then Cancel. It leaves 0 rows, status `draft` and `version + 1`. Re-approving with that version (send now) delivers once per recipient (Review Focus 5).
  - `TestCancelAfterClaim`: schedule `now + 1s`, wait, then claim one batch with `store.ClaimBatch`. Cancel returns `ErrAlreadySending`, and the row count and status are unchanged (Review Focus 1).
  - `TestCancelNotScheduled`: Cancel on a draft or on a send-now campaign returns `ErrConflict`.
- [ ] **Step 2:** Run them and see them FAIL. **Step 3:** Implement. **Step 4:** PASS with `-race`. Commit `feat(send): cancel a scheduled campaign`.

### Task 3: API

**Files:** Modify `internal/httpapi/campaigns.go`, `internal/httpapi/server.go` (route). Test: `internal/httpapi/api_test.go`.

**Interfaces:**
- `POST /api/campaigns/{id}/approve` takes `{"version": n, "send_at": "<RFC 3339>"}`, with `send_at` optional.
  - Responses: `202 {"created": n, "status": "scheduled"|"approved"}`, or `422 bad_send_at`.
  - Decode `send_at` as `*time.Time`; an invalid string gives `400 bad_request` from `readJSON`.
- `POST /api/campaigns/{id}/cancel` takes `{"version": n}`.
  - Responses: `200` with the campaign view, `409 conflict`, or `409 already_sending`.
- `/events` status includes `send_at` (from `Progress`).

- [ ] **Step 1: Failing tests**
  - `TestScheduleViaAPI`: approve with `send_at` = now + 2h expressed as `+03:00`. The response is 202 with `status: "scheduled"`. `GET /api/campaigns/{id}` shows `status: "scheduled"`, and `send_at` equals the same instant in UTC (Review Focus 2). The `/events` first status has `campaign_status: "scheduled"` and `send_at`.
  - `TestScheduleRejectsBadTime`: `send_at` in the past returns 422 `bad_send_at`; `"tomorrow"` returns 400.
  - `TestCancelViaAPI`: cancel returns 200 with `status: "draft"`; a second cancel returns 409 `conflict`.
- [ ] **Steps 2–4:** FAIL, implement, PASS. Commit `feat(api): schedule and cancel endpoints`.

### Task 4: Web

**Files:**
- Create `web/src/lib/time.js` and `web/src/lib/time.test.js`.
- Modify `web/src/api.js`, `web/src/App.vue` (route `#/compose/:id`), `web/src/views/Composer.vue`, `web/src/views/Dashboard.vue`, `web/src/views/Campaigns.vue`.
- Tests: `web/src/views/Composer.test.js`, `web/src/views/Dashboard.test.js`.

**Interfaces:**
- `time.js`:
  - `istanbulToISO(local: string) -> string`: `"2026-11-28T14:00"` gives `"2026-11-28T11:00:00.000Z"`. `shortcut: Turkey has had a fixed UTC+3 offset since 2016; use a tz library if that changes.`
  - `formatIstanbul(iso: string) -> string`: `"28 Nov 14:00"`, using `Intl.DateTimeFormat('en-GB', {timeZone: 'Europe/Istanbul', day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit'})`.
- `api.approve(id, version, sendAt?)` and `api.cancel(id, version)`.
- `Composer` takes an optional `id` prop. When given, it loads the campaign with `api.get` and opens with stage `ready` and its content. Campaigns list rows in `draft` link to `#/compose/{id}`.
- **Approve bar:**
  - A radio choice: "Send now" or "Schedule".
  - Schedule shows `<input type="datetime-local">` labelled "Send at (Istanbul time)".
  - The button text is "Schedule N messages for <formatIstanbul>".
  - A time outside the window disables the button and shows "Pick a time between 1 minute and 30 days from now."
- **Dashboard:**
  - When `campaign_status === 'scheduled'`: "Scheduled for <formatIstanbul(send_at)> (Istanbul)" and a "Cancel schedule" button. Cancel calls `api.get` for the version, then `api.cancel`, then `location.hash = '#/compose/{id}'`.
  - `labels.skipped = 'skipped (no consent)'`, added to `order`.
- `stateText` in both views gains `scheduled: 'Scheduled'`.

- [ ] **Step 1: Failing tests**
  - `time.test.js`: `istanbulToISO('2026-11-28T14:00') === '2026-11-28T11:00:00.000Z'`; `formatIstanbul('2026-11-28T11:00:00Z') === '28 Nov 14:00'`.
  - Composer: choosing Schedule with a time 2h ahead makes the button read `Schedule 788 messages for …` and approve is called with an ISO string. A time 10s ahead disables the button.
  - Composer with an `id` prop renders the saved content and the Approve bar enabled.
  - Dashboard: a `scheduled` status renders "Scheduled for 28 Nov 14:00 (Istanbul)" and the Cancel button calls `api.cancel`.
- [ ] **Steps 2–4:** FAIL, implement, PASS (`cd web && npx vitest run`). Commit `feat(web): schedule, cancel and reopen drafts`.

### Task 5: Docs, verify, PR

- [ ] **Docs:**
  - README API table: approve `send_at`, cancel.
  - README "Known limits": remove "scheduled sending" from "not done".
  - DECISIONS.md: a "Scheduled sending" entry giving the spec's decisions and rejected alternatives.
- [ ] **Verify:**
  - `make test` passes.
  - Browser check in Chrome on the rebuilt stack: schedule 2 min ahead, see the scheduled dashboard, cancel, land in the composer with the copy, re-schedule 1 min ahead, and watch it send.
- [ ] **Ship:** commit, push, PR with the template, and merge when CI passes (the user asked for that).

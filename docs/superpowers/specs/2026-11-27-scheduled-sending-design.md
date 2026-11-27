# Scheduled sending — short design

Date: 2026-11-27 · Bonus item from the case brief ("Zamanlanmış gönderim")

## Intent

A marketer approves a campaign now and picks a later time; the messages go out at that time. It is a graded bonus. It must reuse the existing queue and keep every send-path guarantee: dedup, the rate limit, retries and leases.

## Decisions (made with the user)

- **Freeze at approval.** The audience and copy are fixed when the marketer clicks Approve, and the message rows are created then. The count on the approve button is exact.
- **Consent is re-checked at send time.** A user who withdrew consent for that channel in the meantime is not messaged. Their row ends in a new final status, `skipped`, with reason "consent withdrawn".
- **Cancel only.** Until the first message is claimed, "Cancel schedule" deletes the unsent rows and returns the campaign to `draft`, so it can be edited and scheduled again. There is no in-place time edit.

## Approach

Rows are created at approval with `next_attempt_at = send_at`. Workers already claim only rows with `next_attempt_at <= now()`, so they send at the right time with no new component.

**Rejected:**
- A scheduler that creates rows at send time: that is the "decide at send time" model the user turned down.
- `pg_cron` or a cron container: new infrastructure for what one column already does.

## Design

- **API:**
  - `POST /api/campaigns/{id}/approve` accepts an optional `send_at`, an RFC 3339 timestamp.
  - Absent means send now, today's behaviour. If present, it must be at least 1 minute ahead and at most 30 days out; otherwise `422 bad_send_at`.
  - New `POST /api/campaigns/{id}/cancel` with `{version}`. It returns `200` with the campaign back in `draft`, or `409` if the campaign is not scheduled or a message has already been claimed.
- **Data:**
  - `campaigns.send_at TIMESTAMPTZ NULL`.
  - Campaign status gains `scheduled`, the state between approval and the first claim.
  - Message status gains `skipped`.
  - This is one new migration that extends both CHECK constraints.
- **Approve:** inside the existing transaction, it sets `status = 'scheduled'` and `send_at` when `send_at` is given, and inserts the rows with `next_attempt_at = send_at`. Dedup and validation are unchanged.
- **Claim:**
  - `ClaimBatch` moves the campaign from `scheduled` (as well as from `approved`) to `sending`.
  - The worker re-checks the channel consent of each claimed message against `users`. If consent was withdrawn, it marks the row `skipped` under the lease, with no provider call.
  - `skipped` counts as final for `FinishCampaigns`, the dashboard and metrics (`messages_skipped_total{channel}`).
- **Cancel:**
  - One transaction locks the campaign row and requires `status = 'scheduled'`.
  - It deletes the campaign's messages only if every one is still `queued`. If any was claimed, it rolls back and returns `409 already_sending`.
  - It then sets `status = 'draft'`, `send_at = NULL` and `version + 1`.
  - A schedule can therefore never be half-cancelled.
- **UI:**
  - **Composer approve bar:** "Send now" or "Schedule", with a `datetime-local` picker in Europe/Istanbul time, converted to UTC for the API. The button reads "Schedule 788 messages for 28 Nov 14:00".
  - **Dashboard:** "Scheduled for 28 Nov 14:00 (Istanbul)", every message counted as waiting, and a "Cancel schedule" button that returns to the composer. It then switches to the live view.
  - **Campaigns list:** status "Scheduled".

## Tests (each fails first)

- **Integration (`send_integration_test.go`):**
  - A scheduled campaign sends nothing before `send_at` and everything after it.
  - Consent withdrawn between approval and `send_at` ends as `skipped`, with no delivery in mock `/stats`.
  - Cancel before the first claim deletes the rows and returns the campaign to draft.
  - Cancel after a claim returns `ErrAlreadySending` and changes nothing.
- **API:** `send_at` in the past, in under 1 minute, beyond 30 days, or not a valid timestamp each return `422`. Cancel on a non-scheduled campaign returns `409`.
- **Web:** the Schedule option converts Istanbul time to the right UTC instant, and the dashboard renders the scheduled state with a working cancel.

## Non-goals

Changing the time in place, recurring schedules, per-user time zones and send-time audience rebuilds.

## Left to the builder

Exact component split, the error wording, and whether the claim-time consent check is a join in `ClaimBatch` or a separate query. Either is fine if it runs under the lease.

# A/B variants: design

Date: 2026-11-27 · Bonus item from the case brief ("A/B varyantları")

## Intent

This is an A/B test in the marketing sense. Version A, the control, and version B differ in **one** element. Each version goes to a random half of the audience, and the dashboard compares their click-through rates. That shows the marketer which copy works better. The mock provider has no real users, so clicks are **simulated** and labelled as simulated everywhere they appear.

## Decisions (made with the user)

- **A real split send with simulated clicks.** It is not "show two options and pick one". That first design was replaced on 2026-11-27, after the user gave the marketing definition.
- **One variable at a time.** B changes only one element of A.

## Approaches

1. **Split test with simulated clicks (picked).** Claude writes A and B in one call. Approval splits the audience. The mock provider reports clicks. The dashboard shows CTR per variant and whether the difference is significant.
2. **Split test with delivery counts only (rejected).** Without an engagement metric, the test cannot name a winner.
3. **Two options, the marketer picks one (rejected).** It is not an A/B test, because nobody gets the other version.

## Design

### Generation
- **Schema:** `{"a": <content>, "b": {"varies": <element>, "content": <content>}}`.
- **`varies`** is one of `sms_body`, `email_subject`, `email_body`, limited to the rule's channels. The schema enum is built from the validator's whitelist.
- **One variable, checked in code:** every field outside `varies` must be byte-equal between A and B in every language, and the `varies` field must differ.
  - Error paths are prefixed `a.` or `b.`, for example `b.tr.email.body: must equal A (only email_subject may vary)`.
- Each version also passes `content.ValidateChannels`. The repair loop is unchanged.
- **Prompt:** asks for a control and a variant that tests one element, with a clear hypothesis. A different CTA, hook or subject is the usual case.

### Store
- Migration 004:
  - `campaigns.content_b JSONB NULL`
  - `campaigns.varies TEXT NULL`
  - `messages.variant TEXT NOT NULL DEFAULT 'a' CHECK (variant IN ('a','b'))`
  - `messages.clicked_at TIMESTAMPTZ NULL`
- `content` remains A, so drafts and campaigns from before the migration still work as A-only.
- Generate stores A, B and `varies`. `SetBrief` clears all three.
- **The marketer can edit both versions.** `PUT /content` takes `{content, content_b?, version}`.
  - With `content_b`, the one-variable check runs.
  - Without it, the B side is cleared, so the campaign sends A only. In the UI this is "Send A only".

### Split (in `send.Approve`)
- When `content_b` is set, each user's variant is `abs(hashtext(campaign_id || ':' || user_id)) % 2`: 0 gives `a`, 1 gives `b`.
  - It is stable, so retries and both channels give a user the same variant.
  - It is random across campaigns.
- The render `CASE` picks the copy by (variant, language).
- Consent, dedup and the `UNIQUE` key are unchanged.
- The approve response adds `{"a": n, "b": n}`.

### Clicks (simulated)
- The provider payload gains `"tags": {"campaign": "<id>", "variant": "a"}`, like the metadata real providers accept.
- The mock gives each (campaign, variant) a fixed click rate between 2% and 12%, from a hash.
  - Some messages it delivers get one click, 1–20 s later.
  - Clicks appear on `GET /events?after=<seq>` as `{seq, provider_message_id, at}`.
  - A replayed delivery is never clicked twice.
- **App:** a click poller goroutine reads `/events` every 2 s and runs `UPDATE messages SET clicked_at=$2 WHERE provider_message_id=$1 AND clicked_at IS NULL`.
  - This is idempotent, so the cursor can live in memory and restart at 0.
  - `shortcut: real providers push signed webhooks; polling avoids opening an inbound endpoint for the demo.`

### Results
- `/events` gains `variants: {a: {sent, clicked}, b: {sent, clicked}}`, plus `test: {lift, p_value, verdict}`, from a two-proportion z-test.
- **Verdicts:**
  - `"B wins"` or `"A wins"` when p < 0.05 and each variant has at least 100 sent.
  - Otherwise `"not significant yet"`.
- A metric `messages_clicked_total{channel,variant}`.

### UI
- **Composer:**
  - The editors get tabs "A · control" and "B · tests <element>".
  - In the B tab, only the field named by `varies` is editable. The other fields show as read-only copies of A, so the one-variable rule is visible.
  - "Send A only" drops B.
  - The approve button reads "Send A/B test to 788 (≈394 / 394)".
- **Dashboard:** a two-column "A/B test (simulated clicks)" panel per variant, with sent, clicks, CTR and the verdict line. A-only campaigns hide the panel.

## Tests (each fails first)

- **compose / content:**
  - Valid A and B pass.
  - B changing a second field is repaired, with a `b.` path.
  - B equal to A is rejected.
  - `varies` outside the rule's channels is rejected.
  - The canned Fake gives a valid pair.
- **send integration:**
  - The split is about 50/50 (each side 40–60% of 200+ users).
  - A user gets the same variant on both channels.
  - Each row's body comes from its variant.
  - An A-only campaign makes all rows `a`.
  - The click poller sets `clicked_at` once, even when the events are seen twice.
- **mockprovider:** the click rate is stable per (campaign, variant), a replay is never clicked twice, and `/events?after` pages.
- **stats:** the z-test gives a known p-value on a fixed input, and the verdict stays "not significant yet" under 100 sent.
- **httpapi:**
  - Generate stores `content_b` and `varies`.
  - `PUT /content` without `content_b` makes the campaign A-only.
  - `PUT /brief` clears B.
  - `/events` carries `variants` and `test`.
- **web:**
  - The tabs render, and the B tab makes only the `varies` field editable.
  - "Send A only" sends no `content_b`.
  - The dashboard panel renders the verdict.

## Non-goals

More than two variants, multivariate tests, stopping a test early to send the winner to the rest of the audience, conversions or revenue, and real click tracking links.

## Left to the builder

The exact wording, the click-delay distribution, and where the z-test lives (proposed: `internal/send/abtest.go`).

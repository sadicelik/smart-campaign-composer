# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

The primary user is a marketer at an Insider One customer. They plan an SMS and email campaign for a customer segment:

1. They describe what they want in plain Turkish or English.
2. They check who the campaign will reach and what it will say.
3. They edit the copy if needed, approve, and watch the send.

Design work optimizes for this marketer first (confirmed by the user). The Insider One case reviewers judge the product as a real marketer tool. They are not a separate audience to design for.

## Product Purpose

The marketer writes only the intent. Claude proposes the audience rule and the copy. The marketer makes the final decision.

The product turns a natural-language brief into four things:

- a validated audience rule, with a live recipient count;
- channel-limited SMS and email copy for each audience language (TR/EN);
- an optional A/B split, where B changes one element;
- a queued, rate-limited send to a mock provider, followed on a live dashboard.

Success means the marketer gets from brief to an approved, correct send in minutes. Nothing goes out that breaks consent, channel limits or dedup.

## Positioning

The model only proposes, and code decides:

- Every rule and every piece of copy from Claude is parsed strictly and validated in code.
- Invalid output is sent back to the model with the exact errors.
- The model never writes SQL, never applies consent, and never sends anything without a human approving it.

## Operating Context

The core flow is brief, then audience, then copy, then approve, then the live dashboard.

**Composer:**

- A sample brief is available.
- The audience rule shows as editable chips with recipient counts per channel.
- Copy streams in as it is written.
- There are per-language and per-channel editors with character limits.
- The A/B tabs are "A · control" and `B · tests <element>`.
- The marketer can send now or schedule a send (Istanbul time).

**Other screens:**

- The campaigns list shows each campaign's status and progress.
- The dashboard shows per-channel progress, throughput, recent failures and retries, and the A/B results with simulated clicks.

**Mock mode:** without `ANTHROPIC_API_KEY`, a mock LLM answers every brief with the same sample campaign, and the UI shows a banner saying so.

Recipients are 5,000 seeded fake users. Sends go to a mock provider that injects errors, latency and 429s. No real person is ever messaged.

## Capabilities and Constraints

**Channel and copy rules:**

- Channels are SMS and email.
- Limits are SMS ≤ 160 characters and email subject ≤ 80 characters. They are measured after placeholders are filled with the longest real value in the audience.
- The only placeholders are `{{first_name}}` and `{{city}}`.
- Copy must be plain text. Links are allowed only if the brief contains them.

**Audience and send rules:**

- Audience fields are city, age and language. Events are cart_add, purchase and product_view, within 1–365 days.
- Consent is per channel and is checked again at send time.
- The send rate is at most 100 messages per second per channel. Retries use backoff, and one person never gets the same message twice.

**Content languages:** Turkish and English, chosen per recipient's language.

**Interface language:** the decision is TR and EN, switchable (confirmed by the user). Today the interface is English only. A TR/EN toggle is planned work that does not exist yet.

**Stack:** Vue 3 front end and Go back end, run with `docker compose up` and served on localhost only, with no authentication.

**Known limits:**

- Clicks are simulated.
- There is no automatic winner for an A/B test.
- The app is sized for a demo, with a single API process.

## Brand Commitments

**Name:** Smart Campaign Composer.

**Identity:** a calm B2B console, the enterprise-console direction chosen from the design explorations (`docs/superpowers/specs/2026-12-01-enterprise-console-redesign-design.md`; decided by the user on 2026-12-01, replacing the Insider-aligned "Registered post" look). Warm-grey neutrals with one İznik-tile teal accent, Albert Sans with Fragment Mono for figures, light and dark themes. The interface is English only; message copy stays Turkish and English per recipient. Insider One's logo, name and trademarks are never used, and the product must not claim to be an official Insider One product.

## Evidence on Hand

- The brief is `docs/Smart Campaign Composer Case.md`.
- The architecture is in `README.md`, and the decisions and trade-offs are in `DECISIONS.md`.
- All data is fake seed data, and click-through rates come from the mock provider.

There are no real customers, testimonials, metrics or deployments. Future work must not invent any.

## Product Principles

1. The human makes the final decision. The tool proposes and explains, and nothing is sent without an explicit approval.
2. Show the guardrails in the work itself. Limits, consent counts, validation errors and simulated data are visible where the marketer acts, not hidden.
3. Fast from intent to send. The core path stays short, and everything else stays out of the way.
4. Honest about what is real. Mock LLM, simulated clicks and fake recipients are always labelled.

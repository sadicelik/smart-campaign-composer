# Guided workspace redesign: design

Date: 2026-11-29 · Screens: Composer, Dashboard, Campaigns list

## Intent

The user says the app "feels empty and too plain, like a form." Each screen today is grey paper with white boxes, and nothing on it is worth looking at until you type. The goal is a workspace that feels full and purposeful:
- it shows where you are in the flow;
- it shows the numbers that matter at a glance;
- on the Composer, it shows what the customer will actually receive, live, as you write.

All three screens get the same treatment so the app stays consistent. This was the user's decision.

## Goals

- **The Composer becomes three columns:** set up, write, see. A step bar runs across the top. The right column is a preview stage: a phone with the SMS and an inbox-style email, both filled in for a sample person, updating live.
- **Card surfaces with soft depth** replace flat boxes on all three screens.
- **Headline numbers get visual form:** the audience count gets an SMS/email split bar, and the dashboard channel cards get progress.
- **The Dashboard and Campaigns list** use the same cards, header pattern and status treatment.

## Non-goals

- New features, data or endpoints. Every value shown already exists in the API responses.
- A dark theme. Direction C ("control desk") was shown and set aside by the user.
- The TR/EN interface toggle from PRODUCT.md.
- Changing behaviour already shipped: the two-step approve, the replace guard, A/B locking, validation, autosave, rule-chip add and reset.

## Anti-goals

- **Decoration that hides the work.** The guardrails (limits, consent counts, errors, simulated-data labels) must stay where the marketer acts. PRODUCT.md principle 2.
- **The usual dashboard template:** identical icon-plus-number tiles, gradients behind text, emoji as icons. DESIGN.md and the Impeccable craft floor ban these.
- **Breaking accessibility already in place:** tab ARIA, live regions, focus ring, 28px targets, reduced motion.

## Constraints

- **Stack:** Vue 3 and plain scoped CSS with the tokens in `web/src/style.css`. No UI library or new dependency. IBM Plex Sans stays.
- **Brand:** neutral, no Insider One marks (PRODUCT.md).
- **Tests:** existing web tests keep passing (`npx vitest run`, 80+ tests). Most tests find elements by `data-test`, ids, roles and text, so those hooks must survive the move. Where a test checks something this design deliberately changes (for example the `rendered-sms` and `rendered-email` proofs moving into the stage), update the test to the new structure; do not delete the coverage.
- **Deadline:** the case is due 2026-12-02, so this must ship as one PR in about a day.

## Approaches (chosen with the user)

1. **Guided workspace (chosen as the base).** Step bar, cards with soft depth, a big audience number with a split bar. Keeps the colors and adds structure.
2. **Preview stage (chosen in combination).** A tinted stage with a phone (SMS) and an inbox card (email), filled in for the sample person.
3. **Control desk (dark), set aside.** Dense and bold, but a full change of look and further from a calm writing space.

**Layout of 1 + 2, chosen by the user:** three columns, Set up · Write · See. The alternative was two columns with the preview inside the drafts card behind an Edit | Preview switch. It was rejected because the preview should be visible while typing, and the empty page should be filled.

## Design

### Visual system changes (DESIGN.md is rewritten)

- **Elevation.** Cards replace flat outlined panels:
  - fill: `--panel`;
  - corners: 10px;
  - border: 1px `--line`;
  - shadow: `0 1px 2px rgba(30,35,64,.06), 0 4px 16px rgba(30,35,64,.06)`.

  This retires the "Paper-and-Line Rule". The page background stays `--paper` (#fafbfd), or a slightly cooler grey such as #f3f5fa if the cards need more contrast. That is a builder's call, settled at the visual check.
- **New tokens in `style.css`:**
  - `--shadow-card`;
  - `--radius-card: 10px`;
  - `--stage`: the preview stage background, a soft Verdigris-to-indigo tint built from the existing hues, e.g. `linear-gradient(160deg, #e9f4f2, #e4e8f5)`.
- **Kept:**
  - colors and their roles;
  - IBM Plex Sans;
  - the One Ink Rule and its armed-send exception;
  - wash-not-block status colors;
  - tabular figures;
  - the 3px Verdigris focus ring.
- **Card headers.** Each card opens with a header: title (16px/600) at the left, and optional meta (14px muted) or an action at the right. No eyebrow labels above headings.

### App shell

The top bar stays (wordmark and two links) and gets the card treatment: white with a hairline bottom border. Content width grows to 1440px max on the Composer, for three columns. Dashboard and Campaigns stay at 1080px.

### Composer

**Step bar.** A row of four pills below the top bar: **1 Brief · 2 Audience · 3 Drafts · 4 Approve**.
- It shows progress only and is not clickable.
- A step is "done" (indigo fill with ✓) when:
  - **Brief:** a campaign exists;
  - **Audience** *(builder's call)*: consenting recipients on the selected channels > 0 (`counts.sms + counts.email` for the selected channels, the same `total` that gates approve), and the rule has no unsupported parts;
  - **Drafts** *(builder's call)*: `stage === 'ready'`, no server errors (`campaign.errors`, including `b.varies`), every visible editor valid on the client (`local[...]`), and nothing unsaved (`!dirty && !saving`). This is `canApprove` without the schedule check, so a ✓ never shows while approve is blocked by the drafts;
  - **Approve:** never done on this screen, since approving navigates away.
- The current step (the first one not done) is Verdigris.
- The rest are outlined and muted.
- An `aria-label` on the bar reads e.g. "Step 3 of 4: Drafts".
- **Not sticky** *(builder's call)*: it scrolls away with the page. Only the stage (at the top) and the approve bar (at the bottom) stick.

**Columns** (≥1200px): `minmax(280px, 0.9fr) | minmax(360px, 1.25fr) | minmax(300px, 1fr)`, with 24px gaps.

**1. Set up card(s)**, left:
- **Brief card:** the brief textarea, "Create campaign" / "Update from brief" (with the replace guard as today), "Use the sample brief", and the unsupported notice.
- **Audience card:**
  - a large number: "482 people match";
  - **consent bars** *(builder's call)*: one row per selected channel. Each row has a label, a 6px track and a count, for example "SMS ▬▬▬▬▬▬▬░░░ 348 of 482". The SMS fill is indigo and the email fill is Verdigris, and each is measured against `counts.total`.
    - The two counts overlap (348 + 399 > 482), because one person can get both. So they are two tracks against the total, not two segments of one bar.
    - A channel that is not selected has no row;
  - then the rule chips (unchanged component) and the channel checkboxes.

**2. Write card**, middle. The title is "Drafts". It contains:
- the A/B tabs, "Send A only" and the A/B note;
- the language tabs;
- the editors (ChannelEditor: SMS, email subject, email body), with their counters, part ticks, hints and errors;
- "Claude is writing…" during streaming.

The inline proof boxes under the editors are removed: they move to the stage.

**3. See: the preview stage**, right:
- It sticks to the viewport top, with an offset below the step bar, while the page scrolls.
- **Background:** `--stage`.
- **Sticky offset:** `top: 16px`.
- **Before any campaign:** the stage shows a placeholder phone and inbox ("Drafts appear here").
- **While reading:** the placeholder stays.
- **While writing** *(builder's call)*: it **streams the partial copy** into the phone and inbox as it arrives, because that is the "live" moment.
- **The sample-person inputs** are always enabled once a campaign exists.
- **Contents:**
  - the sample-person control at the top: "Preview as [Ayşe] from [İstanbul]";
  - a **phone frame**: a Deep Indigo body with 24px corners and a white screen. It holds an SMS bubble with the rendered SMS (`render(field(lang,'sms','body'), preview)`) and a small caption, "SMS · up to 2 parts" *(builder's call)*.
    - The caption uses the same billing figure as the editor counter and the recap (filled with the longest real name and city), so the numbers never disagree.
    - "up to" says it is the worst case, not Ayşe's own message;
  - an **inbox card**: a white card with the card shadow, a "From: Your store · To: Ayşe" line (muted), the rendered subject (600) and the rendered body (`pre-wrap`, scrolls inside the card with a max-height so the stage fits the viewport).
- **It follows the editors:** the language tab and the A/B side (in B it shows B's copy). Only the channels in the rule are shown. With SMS only, the inbox card is hidden.
- **Stable `data-test` hooks:** `rendered-sms` and `rendered-email`.

**Footer approve bar:** unchanged in behaviour (recap, status, Send now / Schedule, two-step approve with Verdigris armed state). It becomes a card spanning all three columns, sticky at the bottom.

**Responsive behaviour:**
- **860–1199px:** two columns. Set up on the left; Write on the right, then See below Write, not sticky.
- **<860px:** one column in the order Set up, Write, See, approve bar.
- **Step bar:** it may wrap.

### Dashboard

- **Header card:**
  - a "← All campaigns" link;
  - the title "Campaign 12" with the status as a **status pill**: a wash background with matching text *(builder's call)*:
    - draft: muted text, hairline outline;
    - approved ("Queued"): Deep Indigo on a light indigo wash;
    - scheduled: Caution Amber on its wash;
    - sending: Verdigris on SMS Bubble;
    - done: white on Verdigris.

    The labels come from `STATE_TEXT`.
  - **The existing `aria-live` status lines stay** beside the pill: the state text, and "Scheduled for … (Istanbul)" with its time. The pill is visual only and is `aria-hidden`, so nothing is announced twice;
  - the brief (muted, max 72ch);
  - "Cancel schedule" when scheduled.
- **Channel cards:** SMS and email side by side, each a card with:
  - a header ("SMS");
  - a big "sent / total";
  - the progress bar, now 10px in a rounded track;
  - "% finished";
  - the counts list.

  Kept as today, restyled as cards.
- **Throughput chart and recent failures** each get a card with a header.
- **A/B panel:** a card. The verdict line becomes a prominent row: the verdict in 600 weight, with lift and p beside it. The table and the "Clicks are simulated" note are unchanged.

### Campaigns list

- The table sits in one card, with a header "Campaigns" and a "New campaign" button at the right.
- The status column becomes **status pills**, the same as on the Dashboard, covering all five statuses. In this table the pill carries the text, so it is not `aria-hidden`.
- **"Done" column:** "sent / total" plus a thin inline progress bar.
- Rows get a hover tint (`--paper`). The brief link stays the row's primary link.
- **Empty state** (no campaigns): an inviting card with one line ("No campaigns yet.") and a primary "Create the first campaign" button.

## Testing and verification

- `make test` passes.
- Existing web tests are adjusted only where structure moved, keeping the same assertions. New tests:
  - the step bar state for each stage (no campaign, audience ready, drafts ready, drafts with errors);
  - the stage shows the B copy on tab B and the selected language;
  - with SMS only, the inbox card is hidden;
  - the split bar segments are proportional and absent for unselected channels;
  - Campaigns and Dashboard status pills render the right class for each status.
- **Visual check in the browser** at 1440, ~1100 and 390 widths for all three screens (Composer: before and after drafts, armed approve). Use `impeccable shot` for the first-load states.
- The Impeccable detector finds nothing new on the changed files.
- **DESIGN.md and `.impeccable/design.json`:**
  - rewritten for the new elevation, card, stage, step bar, split bar and status pill;
  - Overview keeps the North Star "The Send Desk": the desk now has a proof stand on it;
  - this also catches up the sidecar, which is currently behind DESIGN.md.

## Left to the builder

- Exact shadow and gap values, within the stated character.
- Whether the page background moves to a cooler grey.
- The phone's exact proportions.
- How the long-body scroll inside the inbox card looks.
- Icon-free treatments. If an icon is needed (the back link arrow), use a text arrow or a small inline SVG. No icon library.
- The placeholder copy for the empty stage.

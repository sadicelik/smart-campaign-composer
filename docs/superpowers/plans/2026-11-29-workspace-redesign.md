# Guided Workspace Redesign Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** The Composer, Dashboard and Campaigns list stop feeling like plain forms. The Composer becomes a three-column guided workspace with a live phone-and-inbox preview, and all three screens share one card system.

**Architecture:**
- Shared visual primitives live in `web/src/style.css` (card tokens and classes) and in two small components: `StatusPill.vue` and `StepBar.vue`.
- The preview moves out of `Composer.vue` into `PreviewStage.vue`, which renders whatever copy the Composer passes it.
- The views compose these. No API or backend change.

**Tech Stack:** Vue 3 SFCs, scoped CSS with the tokens in `web/src/style.css`, Vitest and @vue/test-utils. No new dependencies.

**Spec:** `docs/superpowers/specs/2026-11-29-workspace-redesign-design.md`

## Global Constraints

- No UI library and no new dependency. IBM Plex Sans stays. No icon library: use a text arrow or a small inline SVG.
- Neutral brand: no Insider One marks.
- Kept from DESIGN.md: colors and roles, the One Ink Rule plus the armed-send exception, wash-not-block status colors, tabular figures, and the 3px Verdigris focus ring.
- **Card:** fill `--panel`, corners `--radius-card: 10px`, 1px `--line` border, `--shadow-card: 0 1px 2px rgba(30,35,64,.06), 0 4px 16px rgba(30,35,64,.06)`.
- **Stage background:** `--stage: linear-gradient(160deg, #e9f4f2, #e4e8f5)`.
- **Card header:** title 16px/600 at the left, optional meta (14px muted) or an action at the right. No eyebrow labels.
- **Composer width:** max 1440px.
  - **≥1200px:** columns `minmax(280px, 0.9fr) | minmax(360px, 1.25fr) | minmax(300px, 1fr)` with 24px gaps.
  - **860–1199px:** two columns, with the stage under Write and not sticky.
  - **<860px:** one column. Dashboard and Campaigns stay at 1080px.
- **Behaviour:** two-step approve, replace guard, A/B locking, validation, autosave, chip add and reset, tab ARIA, live regions and 28px targets all keep working unchanged.
- **Test hooks:** keep existing `data-test` hooks and ids, and keep `rendered-sms` / `rendered-email`. When a test asserts structure this redesign moves, update its selector and keep its assertion.
- **Status pill colors:**
  - draft: muted text, hairline outline;
  - approved ("Queued"): ink on a light indigo wash;
  - scheduled: `--warn` on `--warn-bg`;
  - sending: `--ok` on `--bubble`;
  - done: `--panel` text on `--ok`.

  Labels come from `STATE_TEXT`.

## Review Focus

1. **Overlapping consent counts.** With sms 348 and email 399 against total 482, each consent bar is a fraction of `counts.total`, and a channel that isn't selected has no row. Test in Task 3.
2. **The preview tracks the editors.** Switching to tab B or to English changes the phone and inbox to that copy, and an SMS-only rule hides the inbox. Test in Task 4.
3. **The Drafts ✓ never contradicts approve.** A client-invalid field or unsaved edit leaves Drafts not done even when `stage === 'ready'`. Test in Task 2.
4. **The live preview while writing.** Partial streamed copy shows in the phone during `stage === 'writing'`. Before any campaign, a placeholder shows. Test in Task 4.
5. **Screen readers still hear the status.** The Dashboard keeps its `aria-live` state line next to an `aria-hidden` pill. Test in Task 5.

---

### Task 1: Card tokens and the status pill

**Files:**
- Modify: `web/src/style.css` (tokens and shared classes)
- Create: `web/src/components/StatusPill.vue`
- Test: `web/src/components/StatusPill.test.js`

**Interfaces:**
- Produces:
  - CSS tokens `--shadow-card`, `--radius-card`, `--stage`, `--ink-wash: #e8eaf4`;
  - global classes `.card`, `.card-head` (flex, space-between, baseline) and `.card-head h2`/`h3` (16px/600, margin 0);
  - component `<StatusPill :status="string" :decorative="bool" />`. It renders `<span class="pill pill-<status>" :aria-hidden="decorative ? 'true' : undefined">{{ STATE_TEXT[status] ?? status }}</span>`.

- [ ] **Step 1: Write the failing test** `StatusPill.test.js`:
  - `it('labels and colours every campaign status')`: for each of `['draft','approved','scheduled','sending','done']`, mount and expect the text to equal `STATE_TEXT[s]` and `classes()` to contain `pill-${s}`;
  - `it('can be decorative')`: with `decorative: true`, `attributes('aria-hidden')` is `'true'`; without it, the attribute is undefined.
- [ ] **Step 2: Run** `cd web && npx vitest run src/components/StatusPill.test.js`. Expected: FAIL (module not found).
- [ ] **Step 3: Implement** the tokens and classes in `style.css`, and `StatusPill.vue` with the five pill colors from Global Constraints. The pill is 13px/600, `padding: 2px 10px`, `border-radius: 999px`, `white-space: nowrap`.
- [ ] **Step 4: Run** the test. Expected: PASS. Then run `npx vitest run`: all pass.
- [ ] **Step 5: Commit** `feat(web): card tokens and status pill`.

### Task 2: Step bar

**Files:**
- Create: `web/src/components/StepBar.vue`
- Modify: `web/src/views/Composer.vue` (compute steps and render the bar above the columns)
- Test: `web/src/components/StepBar.test.js`, `web/src/views/Composer.test.js`

**Interfaces:**
- Produces: `<StepBar :done="{ brief: bool, audience: bool, drafts: bool }" />`.
  - It renders `<ol class="steps" :aria-label="'Step N of 4: Name'">` with four `<li>`: Brief, Audience, Drafts, Approve.
  - Each `<li>` gets class `done` (with a ✓ after the number), `current` (the first one not done), or nothing.
  - Approve is never `done`. Not clickable, not sticky.
- In Composer: `const draftsReady = computed(...)` is `stage === 'ready' && !saving && !dirty && !(campaign.errors ?? []).length && visibleIds.every(id => local[id] !== false)`. Then `canApprove` becomes `draftsReady && total > 0 && scheduleOK`, so there is no duplicated logic. Steps:
  - `brief: !!campaign`;
  - `audience: !!campaign && total > 0 && !campaign.rule.unsupported?.length`;
  - `drafts: draftsReady`.

- [ ] **Step 1: Write the failing tests.**
  - `StepBar.test.js`, `it('marks done and current steps')`: with `done={brief:true,audience:true,drafts:false}`, the `li` 0 and 1 have `done`, li 2 has `current`, and the `aria-label` is `'Step 3 of 4: Drafts'`.
  - `StepBar.test.js`, `it('starts at Brief')`: with everything false, li 0 is `current`.
  - `Composer.test.js`, `it('shows Drafts done only when approve could proceed')`: after `ready()`, the Drafts `li` has `done`. Then `w.get('#tr-subject').setValue('')`. Without advancing timers (the edit is unsaved), the Drafts `li` does not have `done`.
- [ ] **Step 2: Run** `npx vitest run src/components/StepBar.test.js src/views/Composer.test.js`. Expected: FAIL.
- [ ] **Step 3: Implement** `StepBar.vue` and the Composer computeds. Pills: done = ink fill with panel text; current = `--ok` fill; rest = hairline outline with muted text. Each is 14px, `padding: 4px 12px`, `border-radius: 999px`, with a 6px connector line between them.
- [ ] **Step 4: Run** `npx vitest run`. Expected: all pass, including the existing approve tests.
- [ ] **Step 5: Commit** `feat(web): composer step bar`.

### Task 3: Three-column Composer with Set up / Write cards and consent bars

**Files:**
- Modify: `web/src/views/Composer.vue` (template and styles)
- Test: `web/src/views/Composer.test.js`

**Interfaces:**
- Consumes: `.card` and `.card-head` (Task 1), StepBar (Task 2).
- Produces:
  - `.workspace` grid areas `setup | write | see`, with the footer spanning all of them;
  - an empty `<aside class="see">` placeholder slot that Task 4 fills;
  - consent rows `data-test="consent-sms"` / `consent-email`, each holding a `.track > .fill` whose inline `width` is `(count / counts.total * 100)%` (0 when the total is 0) and text like `348 of 482`.

- [ ] **Step 1: Write the failing tests.**
  - `it('draws one consent bar per selected channel against everyone matched')`: with `ready({ counts: { total: 10, sms: 5, email: 6 } })`:
    - `consent-sms` text contains `5 of 10`, and its `.fill` style width is `50%`;
    - `consent-email` width is `60%`.
  - `it('has no consent bar for an unselected channel')`: with `ready({ rule: { conditions: [], channels: ['sms'], unsupported: [] } })`, `consent-email` does not exist.
- [ ] **Step 2: Run.** Expected: FAIL.
- [ ] **Step 3: Implement.**
  - **Set up column:** a Brief card (title "Brief") and an Audience card (title "Audience"; then "482 people match" at 28px/600 tabular; consent rows; RuleChips). The channel checkboxes stay inside RuleChips.
  - **Write column:** one card, title "Drafts", with all the existing A/B tabs, note, language tabs, sample… editors.
  - **Remove** the inline `<figure class="proof">` blocks and the `.sample` row. Task 4 moves them into the stage.
  - **Footer:** the approve bar becomes a `.card`, sticky at the bottom, `grid-column: 1 / -1`.
  - **Breakpoints:** as in Global Constraints. At 860–1199px, `see` sits under `write` in the right column, with `position: static`.
- [ ] **Step 4: Run** `npx vitest run`. The tests that use `rendered-sms` / `rendered-email` / `sample-person` will fail until Task 4. Mark them `it.skip` with the comment `// restored in Task 4` and note this in the commit.
- [ ] **Step 5: Commit** `feat(web): three-column composer with setup and write cards`.

### Task 4: Preview stage

**Files:**
- Create: `web/src/components/PreviewStage.vue`
- Modify: `web/src/views/Composer.vue` (render the stage in `.see`)
- Test: `web/src/components/PreviewStage.test.js`, `web/src/views/Composer.test.js` (un-skip and retarget)

**Interfaces:**
- Consumes: the `.see` slot (Task 3) and `--stage` (Task 1).
- Produces: `<PreviewStage :sms="string|null" :subject="string|null" :body="string|null" :channels="string[]" :parts="number" :person="{first_name, city}" :placeholder="bool" @update:person />`.
  - It renders the sample control (`data-test="sample-person"`, inputs `aria-label="Sample first name"` / `"Sample city"`).
  - It renders the caption `{first_name} from {city} receives`.
  - It renders the phone (`data-test="rendered-sms"`, caption `SMS · up to {parts} part(s)`) when `channels` includes `sms`. With `parts <= 1` the caption reads `SMS · 1 part`.
  - It renders the inbox card (`data-test="rendered-email"`, a "From: Your store · To: {first_name}" line, the subject, and the body with `max-height: 40vh; overflow:auto`) when `channels` includes `email`.
  - With `placeholder` true it shows a dimmed phone and inbox with the text "Drafts appear here".
- In Composer:
  - `sms`, `subject` and `body` are `render(field(lang, ch, f), preview)` for the current `lang` and `side`;
  - `parts` is the max of `smsPartsEach` for the current side and language (reuse the existing computation; extract `partsOf(body)` if needed);
  - `placeholder` is `!campaign || stage === 'reading'`.
  - The stage renders during `writing`, so partial copy streams in.
  - The stage is `position: sticky; top: 16px` at ≥1200px.

- [ ] **Step 1: Write the failing tests.**
  - `PreviewStage.test.js`:
    - `it('shows phone and inbox for both channels')`: the text includes the SMS, the subject and `Ayşe from İstanbul receives`;
    - `it('hides the inbox for an SMS-only rule')`: `channels:['sms']` gives no `rendered-email`;
    - `it('shows a placeholder before drafts')`: `placeholder:true` gives the text `Drafts appear here`;
    - `it('reports the worst-case parts')`: `parts:2` gives the caption `SMS · up to 2 parts`.
  - `Composer.test.js`:
    - un-skip the Task 3 tests. `rendered-sms` / `rendered-email` / `sample-person` now resolve inside the stage. Keep their assertions ('Merhaba Ayşe', 'Sepet', changing the name to Mehmet updates both, `Mehmet from İstanbul receives`);
    - `it('the stage follows the A/B tab')`: with `abReady()` and a click on `B · tests SMS text`, `rendered-sms` contains `Son şans Ayşe!`;
    - `it('streams partial copy into the phone while writing')`: after `create`, call `handlers.generate.delta({ attempt: 1, text: '{"a":{"tr":{"sms":{"body":"Merhaba' })`, then `flushPromises()`, then `rendered-sms` contains `Merhaba`.
- [ ] **Step 2: Run.** Expected: FAIL.
- [ ] **Step 3: Implement.**
  - **Stage:** a `--stage` background, `--radius-card`, padding 16px, a grid with 12px gaps.
  - **Phone:** width 200px, 24px corners, ink body with an 8px bezel, a white screen holding one `.bubble` (existing style), centred.
  - **Inbox card:** `.card` look, 13px meta line, subject 16px/600, body `pre-wrap`.
- [ ] **Step 4: Run** `npx vitest run`. Expected: all pass, none skipped.
- [ ] **Step 5: Commit** `feat(web): live phone and inbox preview stage`.

### Task 5: Dashboard in cards

**Files:**
- Modify: `web/src/views/Dashboard.vue`, `web/src/components/ABPanel.vue`
- Test: `web/src/views/Dashboard.test.js`

**Interfaces:**
- Consumes: `.card`, `.card-head`, StatusPill (Task 1).

- [ ] **Step 1: Write the failing test** `it('shows the status as a pill and keeps the live status line')`. With the `sending` status event from the existing first test:
  - `[data-test=status-pill]` has class `pill-sending` and `aria-hidden="true"`;
  - `.state[aria-live=polite]` still contains `Sending`.
- [ ] **Step 2: Run** `npx vitest run src/views/Dashboard.test.js`. Expected: FAIL.
- [ ] **Step 3: Implement.**
  - **Header card:** the "← All campaigns" link, an `h2` "Campaign {id}" with `<StatusPill decorative data-test="status-pill">`, the brief (muted, 72ch), the existing state or scheduled line, and Cancel schedule.
  - **Channel articles:** become `.card` with `.card-head` (the h3 name).
  - **Chart, failures (`data-test="failures"`) and ABPanel:** each wrapped in `.card` with a header.
  - **ABPanel:** the verdict row is 16px/600 for the verdict, with lift and p muted beside it.
- [ ] **Step 4: Run** `npx vitest run`. Expected: all pass.
- [ ] **Step 5: Commit** `feat(web): dashboard in cards with status pill`.

### Task 6: Campaigns list in a card

**Files:**
- Modify: `web/src/views/Campaigns.vue`
- Test: `web/src/views/Campaigns.test.js`

**Interfaces:**
- Consumes: `.card`, `.card-head`, StatusPill (Task 1, not decorative here).

- [ ] **Step 1: Write the failing tests.**
  - `it('shows status pills and a progress bar per row')`: with the existing fixture, row 0 has `.pill-done` with text `Finished`, and row 1 has `.pill-sending`. Row 0 has `.progress .fill` with style width `100%`, and row 1 has `32%` (50 of 158 is 31.6, rounded). The existing `782 / 782` and `50 / 158` text assertions stay.
  - `it('invites the first campaign when the list is empty')`: with `api.list` resolving `[]`, the text contains `No campaigns yet.` and there is a link or button `Create the first campaign` with `href="#/"`.
- [ ] **Step 2: Run** `npx vitest run src/views/Campaigns.test.js`. Expected: FAIL.
- [ ] **Step 3: Implement.**
  - The table goes inside a `.card`, with a `.card-head` holding "Campaigns" and a primary-styled `<a href="#/" class="button">New campaign</a>`. Add `a.button` to `style.css`, mirroring `button`.
  - Status cell: `<StatusPill>`.
  - Done cell: the text plus `<span class="progress"><span class="fill" :style="{ width: pct + '%' }"/></span>`, with `pct = total ? Math.round(done / total * 100) : 0`, 4px tall.
  - Row hover background is `--paper`.
  - Empty state: a card with the line and the button.
- [ ] **Step 4: Run** `npx vitest run`. Expected: all pass.
- [ ] **Step 5: Commit** `feat(web): campaigns list in a card with pills and progress`.

### Task 7: DESIGN.md, sidecar, visual check

**Files:**
- Modify: `DESIGN.md`, `.impeccable/design.json`

- [ ] **Step 1: Rewrite the affected DESIGN.md sections.**
  - **Frontmatter:** add `ink-wash`, `rounded.card: 10px`, and components `card`, `status-pill-*`, `step`, `preview-stage`.
  - **Overview:** "The Send Desk" now has a proof stand: the stage.
  - **Elevation & Depth:** replace the Paper-and-Line Rule with the card shadow and its single role (cards only).
  - **Components:** describe the step bar, consent bars, preview stage, phone, inbox card, status pill and Campaigns table.
  - **Do's and Don'ts:** shadows only on cards; no shadows on controls.
- [ ] **Step 2: Regenerate `.impeccable/design.json`** to match: the narrative, rules, and components for the card, pill, step and stage, plus the existing ones. It must parse as JSON (`python3 -c "import json;json.load(open('.impeccable/design.json'))"`).
- [ ] **Step 3: Visual check.**
  - Run `docker compose up --build -d --wait`.
  - In the browser, check the Composer at 1440 (before and after drafts, armed approve, tab B), at ~1100 and at 390 (`impeccable shot http://localhost:8080/ --viewport 390x844`). Check the Dashboard and Campaigns at 1440.
  - Fix what one look shows before looking again.
  - Run `impeccable detect --json` on the changed `.vue` files. Expected: no new findings, beyond the known `flat-type-hierarchy` from the top-bar wordmark.
  - Run `docker compose down`.
- [ ] **Step 4: Run** `make test`. Expected: exit 0.
- [ ] **Step 5: Commit** `docs(design): guided workspace system`, push the branch, and open a PR (template, `--assignee sadicelik`).

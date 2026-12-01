# Enterprise console redesign: design

Status: draft for approval · 2026-12-01 · branch `feat/enterprise-console`

## Intent

Rebuild the Vue front end so it looks and works like the design-lab prototype `design-lab/20-enterprise-console.html`. That prototype is a calm B2B console: a collapsible sidebar, a campaign table with a details drawer, a 4-step composer with a sticky summary, a live send page with toasts, and slot-based UI pieces.

The user chose it from 20 directions as the one that reads as a shippable product. The case is graded on the frontend (20%) and on the reliability of the whole flow, and the delivery deadline is 2026-12-02.

The prototype's extra sections are made **real, with backend support**:
- **Kitleler:** saved segments.
- **Şablonlar:** saved brief templates.
- **Ayarlar:** workspace settings, including the SMS sender name and email "from" that now travel with every message.

## Decisions made with the user

| Decision | Choice |
|---|---|
| Source of the design | `design-lab/20-enterprise-console.html`: layout, components, features |
| Segments, templates, settings | Real: Postgres tables, Go endpoints, validation, tests |
| Interface language | **English only.** The TR/EN UI switch is dropped. Message copy stays TR/EN per recipient: content tabs, previews and per-language validation are unchanged. |
| Dark mode | Yes, with a toggle |
| Sender name and "from" | Sent with each message to the provider, and the mock records them. The user may revisit this later. |
| Building segments | **On the Audiences page too**: a full rule editor with a live count, plus "Use in a campaign" (decided after the builder check) |
| Build approach | **A:** rebuild the shell and screens as Vue SFCs following the prototype, and keep all tested logic (api.js, lib/sms.js, the composer save/approve/guard logic, ChannelEditor and RuleChips behaviour) |

## Approaches considered

- **A. Rebuild the shell and screens, keep the tested logic.** *Chosen.* Every guardrail moves over intact. The cost is that most files in `web/src` are touched and their tests are updated.
- **B. Restyle the existing views and add three new ones.** The smallest diff, but the prototype's structure (sidebar, table plus drawer, sticky summary) doesn't fit today's views, so the result would match it in colour only.
- **C. Port the prototype file and wire it to the API.** Visually the fastest, but the prototype has a fake store, keyword "Claude", no field-level validation and no tests. Every graded guardrail would have to be re-added inside it. Rejected.

## Goals

1. **Screens:** the app matches the prototype's information architecture.
   - A sidebar: workspace name, Campaigns, Audiences, Templates, Settings, a theme toggle, and a collapse control.
   - **Campaigns:** a table with status filters and counts, search, and a details drawer (rule, copy, results). Edit, duplicate and delete actions; delete has undo.
   - **Composer:** Brief → Audience → Draft → Approve, with a sticky summary, a sticky bottom bar on mobile, and SMS and email previews.
   - **Live send:** per-channel progress, retries, 429s and failures, a delivery feed, toasts, and A/B results.
   - **Audiences:** a list of saved segments with live counts. Each segment opens in a full rule editor (the same sentence-chip RuleChips component) with a live count, and you can create one there or save it from the composer. Rename, edit the rule, delete. "Use in a campaign" opens a new composer with the segment queued: you write the brief first, because creating a campaign always needs one, and once Claude's rule arrives the segment replaces its conditions.
   - **Templates:** a list of saved briefs. Create, edit and delete. "Use this template" opens a new campaign with that brief.
   - **Settings:** an editable workspace name, SMS sender name and email from-address. A read-only "Sending rules" panel sourced from backend constants.
2. **Components:** slot-based UI pieces (Card, Field, Badge, Segmented, Switch, Modal, Drawer, Toast via `provide`/`inject`, Skeleton, EmptyState). Real loading, empty and error states driven by actual API calls.
3. **Dark mode:** light and dark themes from one set of CSS custom properties. The default follows `prefers-color-scheme`, the toggle overrides it, and the choice is remembered in `localStorage`. Both themes pass AA contrast.
4. **Guardrails:** every existing guardrail and invariant keeps working. CLAUDE.md lists them; the main ones:
   - limits measured with the longest real value;
   - consent applied in code;
   - per-language and A/B validation;
   - two-step approve with the double-click guard;
   - version conflicts (409);
   - dedup, lease and idempotency in the send path.
5. **Tests:** `make test` passes. New backend features get Go tests, the send-path change gets an integration test, and the rewritten views keep equivalent web tests.

## Non-goals

- No TR interface and no i18n layer, because the UI is English.
- No authentication, users or roles. The workspace is single and implicit.
- No fake dev panel ("simulate 503") from the prototype. Error states appear from real failures only.
- No change to the LLM prompts, the rule whitelist, the send rate or the retry policy.
- No new runtime dependencies in `web/`. Vue 3 and Vite stay as they are, and charts and icons are SVG written by hand.

## Anti-goals (a failure even if it "works")

- A guardrail that the current app enforces disappears or turns cosmetic. Examples: a limit counter that no longer blocks approve, consent counts no longer shown, A/B validation lost.
- Segments that bypass validation. A saved rule must pass `audience.Validate` on save and again when it is applied. LLM text never becomes SQL.
- Settings that claim something the system does not do. The read-only rules must come from the code's constants, not hard-coded copy.
- A dark theme that fails contrast or leaves light-only colours behind.

## Backend design

### Schema: migration `005_workspace.sql`

**`segments`:**
- `id BIGSERIAL PK`
- `name TEXT NOT NULL`, unique, case-insensitive, 1–60 characters
- `rule JSONB NOT NULL` (an `audience.Rule`)
- `created_at`, `updated_at`

**`templates`:**
- `id BIGSERIAL PK`
- `name TEXT NOT NULL`, 1–60 characters
- `brief TEXT NOT NULL`, 1–2000 characters, the same limit the composer's brief has
- `created_at`, `updated_at`

**`settings`:** a single row. `id BOOLEAN PK DEFAULT true CHECK (id)`, plus:
- `workspace_name TEXT NOT NULL`, 1–60 characters
- `sms_sender TEXT NOT NULL`: 3–11 characters of `[A-Za-z0-9 ]`, starting with a letter (alphanumeric sender ID rules)
- `email_from_name TEXT NOT NULL`, 1–60 characters
- `email_from_address TEXT NOT NULL`: a valid address, and the domain must be `example.com` or a subdomain of it, because no real mail is ever sent
- `updated_at`

**Seed:** 3–4 templates (the sample brief and a few variants), 2 segments built from valid rules, and a settings row. Suggested values: "Smart Campaign Composer" / "SHOP" / "Shop" / `news@shop.example.com`.

**Campaign snapshot:** add `sender JSONB` to `campaigns`, holding `{sms_sender, email_from_name, email_from_address}`. `send.Approve` copies it from settings inside the approve transaction. Settings edited after approve never change a campaign that is already approved or sending. The dashboard and drawer show the snapshot.

### API (all under `/api`, JSON, same error envelope as today)

| Method | Path | Notes |
|---|---|---|
| GET | `/segments` | list with `count` per segment: `{total, sms, email}` via `audience.Count`, under the current consent |
| POST | `/segments` | `{name, rule}`. The rule is checked with `audience.Validate`; 400 `invalid_rule` with field details. 409 `name_taken`. |
| PUT | `/segments/{id}` | rename and/or replace the rule, same checks |
| DELETE | `/segments/{id}` | 204 |
| POST | `/audience/count` | `{rule}`, validated with `audience.Validate`, returns `{total, sms, email}` under consent. Read-only: counts only, never returns users. Powers the Audiences editor. |
| POST | `/campaigns/{id}/duplicate` | copies brief, rule, content and `content_b` into a new **draft** (no LLM call); returns the new campaign view. Allowed from any status. |
| GET | `/templates` | list |
| POST / PUT / DELETE | `/templates[/{id}]` | name and brief limits |
| GET | `/settings` | the settings row plus `rules`, read-only: `{rate_per_channel, max_attempts, retry: "429 and 5xx, exponential backoff", dedup, schedule_window, sms_max, subject_max, body_max}`, built from the Go constants |
| PUT | `/settings` | validated fields; returns the row |

Applying a segment in the composer is not a new endpoint. The client sends a rule made of **the segment's conditions plus the campaign's current channels** through the existing `PUT /campaigns/{id}/rule`, which validates and recounts.

Applying a segment never adds or removes a channel: that would change which copy is validated and sent. The segment's own stored channels (a stored rule must pass `audience.Validate`, which requires at least one) are shown for information only. *(Builder's call.)*

**Campaign list:** `GET /campaigns` adds `channels` for each row, taken from the stored rule. There is no new name column: a campaign's name in the table, search and drawer is the first line of its brief, as today. Per-row audience counts are left out, to avoid one count query per row; sent totals stay as they are. *(Builder's call.)*

**Rules constants:** the per-channel rate of 100/s is a literal in `cmd/api/main.go` today. Move it into an exported constant in `internal/send` so that both the workers and `GET /settings` read it.

### Send path (needs an integration test, per CLAUDE.md)

- `store.ClaimBatch` also returns the campaign's sender snapshot. `store.Message` gains `From string`: the SMS sender ID for SMS, or `"Name <address>"` for email.
- `httpProvider.Send` adds `"from"` to the JSON payload.
- The mock provider requires `from` to be non-empty (400 if missing) and records the count per sender in `/stats` as `by_sender`.
- **Integration test:** approve a campaign with known settings, change the settings during the send, and assert that every message reached the provider with the approve-time sender. Also assert that dedup and idempotency are unchanged.

### Tests (Go)

- **Store:** segment, template and settings CRUD; case-insensitive name uniqueness; the single-row settings guarantee.
- **httpapi:**
  - duplicate copies rule, content and `content_b` without any LLM call;
  - `/audience/count` rejects a rule that is not on the whitelist and matches `audience.Count`;
  - validation errors for each field;
  - a segment with a rule that is not on the whitelist is rejected;
  - list counts respect consent;
  - settings `rules` match the constants.
- **send:** the integration test above.

## Frontend design

### Structure (`web/src`)

**`App.vue`: the shell.** It holds the sidebar, the main area, the toast host and the mock banner, and runs a hash router. Routes:
- `#/campaigns`, `#/campaigns/:id`: the drawer over the table
- `#/compose/new`, `#/compose/:id`
- `#/send/:id`: the live view
- `#/segments`
- `#/templates`
- `#/settings`

Existing links (`#/`, `#/campaigns/:id` as the dashboard) redirect to the new routes, so old bookmarks keep working.

**`components/ui/`:** UiCard, UiField, UiBadge, StatusBadge, UiSegmented, UiSwitch, UiModal, UiDrawer, UiToastHost plus `useToast()` (`provide`/`inject`), UiSkeleton, UiEmptyState, and an Icon (inline SVG set).

**`views/`:**
- CampaignsView (with CampaignDetail in the drawer)
- ComposerView (BriefStep, AudienceStep, DraftStep, ApproveStep)
- LiveSendView
- SegmentsView
- TemplatesView
- SettingsView

**Reused as they are, restyled only:**
- the logic of today's Composer.vue: the save chain, version handling, regenerate guard, approve two-step, stream handling and placeholder errors;
- ChannelEditor, RuleChips (sentence chips, staged edits), PreviewStage (phone and inbox), ABPanel, ThroughputChart, StepBar;
- `lib/sms.js` and `lib/time.js`.

**Audiences editor:** SegmentsView reuses RuleChips in a standalone mode with no campaign behind it. Its "Update audience" calls `POST /audience/count`, and "Save segment" calls POST or PUT `/segments`.

**Composer:** keeps today's behaviour, and adds:
- **"Apply segment":** pick a saved segment; it goes through `PUT /rule`.
- **"Save audience as segment":** save the current audience rule.
- **Start from a template:** a template prefills the brief.

**Fixed in passing (from critique 3):**
- Staged rule-chip edits that haven't been applied block Approve, with the message "Update the audience to approve".
- Every disabled-Approve state gets a reason.
- The confirm timer pauses while the approve area has focus or hover.

**Undo delete:**
- A draft or finished campaign disappears at once, and a toast offers "Undo" for 6 s.
- After 6 s the existing `POST /campaigns/delete` runs.
- If it fails (for example, the campaign went live), the row comes back with an error toast.
- Finished campaigns ask for confirmation first, then get the same undo toast.
- Bulk delete works the same way.

### Theme

**Tokens:** one set of CSS custom properties, taken from the prototype.
- **Light:** warm greys (`#F5F4F1` ground) and the İznik-tile teal accent `#0D6B66`.
- **Dark:** the same structure with values of its own, not inverted, AA-checked.

**Type:** Albert Sans for the UI and Fragment Mono for ids and figures, self-hosted in `web/public/fonts` the way the current fonts are. The Red Hat files are removed.

**Theme switching:** `<html data-theme="light|dark">` is set before the first paint by a small inline script in `index.html`, so the page never flashes the wrong theme.

**Docs:** DESIGN.md and `.impeccable/design.json` are regenerated after the build, and PRODUCT.md's identity line is updated (Insider-aligned → design 20's warm grey and teal; still never the Insider logo or name). DECISIONS.md gets entries for segments, templates and settings, the sender snapshot, undo-delete, the English-only UI, and dark mode.

### Tests (web, Vitest)

- Existing behaviour tests are carried over to the new components. They must keep covering:
  - approve gating, the double-click guard and the confirm timeout;
  - the save chain and 409;
  - consent bars;
  - SMS parts;
  - A/B validation;
  - schedule validation;
  - deletion.
- **New tests:**
  - the undo-delete timer (commit after 6 s, cancel on undo, restore on failure);
  - the theme toggle (persists, sets `data-theme`);
  - SegmentsView (list, editor count via `/audience/count`, create error shown inline);
  - applying a segment keeps the campaign's channels and calls `PUT /rule`;
  - Duplicate calls the endpoint and opens the copy;
  - TemplatesView (use → composer brief);
  - SettingsView (field validation, read-only rules render from the API);
  - staged chip edits block Approve.
- The `lib/sms.js` cases stay identical to `internal/content`'s cases.

## Order of work (the deadline drives it)

1. Backend: migration, store and API for segments, templates and settings, plus `/audience/count`, duplicate, list channels and the rate constant, with tests.
2. The sender snapshot through the send path, plus the integration test.
3. The UI kit, theme tokens and dark mode, and the shell with sidebar and router.
4. CampaignsView and drawer, with undo delete.
5. ComposerView: port the existing logic into the steps, plus segments and templates.
6. LiveSendView.
7. SegmentsView, TemplatesView and SettingsView.
8. Docs (PRODUCT, DESIGN, DECISIONS, README API table), screenshots at 1440 and 390 in both themes, `make test`.

If time runs out, cut from the bottom of step 7 (Templates first). Nothing from steps 1–6 is optional.

## Left to the builder

- Exact component boundaries inside the views.
- The icon set, which must be inline SVG.
- Copy wording, following the existing plain-English voice.
- The skeleton shapes.
- The dark palette's exact values, within AA.
- Whether segment counts are computed on list or cached per request.

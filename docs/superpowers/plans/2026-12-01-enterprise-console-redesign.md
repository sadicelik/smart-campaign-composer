# Enterprise Console Redesign Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Rebuild the Vue front end to match `design-lab/20-enterprise-console.html`, with real Audiences (segments), Templates and Settings backed by Go and Postgres. The settings' sender name and from-address travel with every message.

**Architecture:**
- **Backend first:** migration 005, then store CRUD, then httpapi routes, then the sender snapshot through `send.Approve`, `store.ClaimBatch`, the provider and the mock.
- **Frontend:** a new shell (sidebar plus hash router) and slot-based UI kit, with views rebuilt as SFCs. The proven logic and components of today's Composer, Campaigns and Dashboard move into the new views and keep their tests.

**Tech Stack:**
- Backend: Go 1.x with pgx/v5 and net/http ServeMux patterns.
- Frontend: Vue 3 SFC, Vite and Vitest with @vue/test-utils.
- Database: Postgres 16.
- No new dependencies.

**Spec:** `docs/superpowers/specs/2026-12-01-enterprise-console-redesign-design.md`. Read it in full before Task 1.

## Global Constraints

- **Invariants:** every rule in CLAUDE.md "Invariants" holds. LLM output is never SQL, consent is applied in code, there is one dedup guarantee, Mark* calls are lease-checked, and queries run through the tx inside transactions.
- **Gates:**
  - `make test` passes before every commit.
  - Any change to `internal/send` or `internal/store/messages.go` needs an integration test in `internal/send/send_integration_test.go`.
  - The hook runs `gofmt -l` and `go vet ./...` after Go edits; fix whatever it reports.
- **Dependencies and assets:**
  - No new npm or Go dependencies.
  - Icons are inline SVG.
  - Fonts are self-hosted in `web/public/fonts` with `impeccable font-fetch`: Albert Sans 400/500/600/700 and Fragment Mono 400. Remove the `red-hat-*` and `figtree-*` files.
- **UI language and theme:**
  - The UI text is **English only**. Message copy stays TR/EN per recipient.
  - Theme: `<html data-theme="light|dark">`. The default follows `prefers-color-scheme`, and the choice is saved under `localStorage` key `scc-theme` with the values `light` or `dark`. Text contrast must be at least 4.5:1 in both themes.
  - Light tokens: ground `#F5F4F1`, accent `#0D6B66` (from the prototype). Dark values are chosen by the builder.
- **Validation limits:**
  - Segment name: 1–60 chars, unique, compared with Postgres `lower(name)`.
  - Template: name 1–60 chars, brief 1–2000 chars.
  - Workspace name: 1–60.
  - `sms_sender`: `^[A-Za-z][A-Za-z0-9 ]{2,10}$`.
  - `email_from_name`: 1–60.
  - `email_from_address`: a valid address whose domain is `example.com` or ends in `.example.com`.
- **Seed (inside migration 005):**
  - Settings: `Smart Campaign Composer` / `SHOP` / `Shop` / `news@shop.example.com`.
  - Templates: 4, with the sample brief first.
  - Segments: 2, with valid rules: "İstanbul cart abandoners" (city İstanbul plus did cart_add, 30d, sms+email) and "Young English speakers" (age 18–30 plus language en, email).
- **Routes:**
  - New routes: `#/campaigns`, `#/campaigns/:id`, `#/compose/new`, `#/compose/:id`, `#/send/:id`, `#/segments`, `#/templates`, `#/settings`.
  - Redirects:
    - `#/` and `#/compose` go to `#/compose/new`.
    - `#/campaigns/:id` for a non-draft opens the drawer on the table, whose "View live" goes to `#/send/:id`.
- **Undo window:** 6000 ms.

## Review Focus

1. **Campaigns approved before migration 005 (`sender` NULL) still send.** The migration backfills `sender` for every non-draft campaign from the default settings. Covered by a test in Task 3.
2. **A pending delete survives in-app navigation.** The undo timer lives in a shared store, not in a view. If you leave Campaigns within 6 s, the delete still commits, or is undone from the toast. Covered by a test in Task 6.
3. **Segment names differing only in case conflict.** "Sepet" and "sepet" return 409 `name_taken`. Covered by a test in Task 2.
4. **A bad stored theme value falls back to the system theme.** `localStorage['scc-theme'] = 'purple'` gives the system theme, with no error. Covered by a test in Task 4.
5. **A "Use in a campaign" segment deleted before Claude's rule arrives.** The composer keeps Claude's rule and shows a toast "Segment no longer exists; kept Claude's audience". It does not fail. Covered by a test in Task 9.

---

### Task 1: Migration 005 and store CRUD

**Files:**
- Create: `internal/store/migrations/005_workspace.sql`, `internal/store/workspace.go`
- Modify: `internal/store/campaigns.go` (Campaign gains `Sender *Sender`; scan it; `ListCampaigns` unchanged otherwise)
- Test: `internal/store/workspace_test.go`

**Interfaces:**
- Produces, all in `store`:
  - `type Segment struct{ ID int64; Name string; Rule audience.Rule; CreatedAt, UpdatedAt time.Time }` with json tags `id,name,rule,created_at,updated_at`.
  - `type Template struct{ ID int64; Name, Brief string; CreatedAt, UpdatedAt time.Time }`.
  - `type Settings struct{ WorkspaceName, SMSSender, EmailFromName, EmailFromAddress string; UpdatedAt time.Time }` with json `workspace_name,sms_sender,email_from_name,email_from_address,updated_at`.
  - `type Sender struct{ SMSSender, EmailFromName, EmailFromAddress string }` with json `sms_sender,email_from_name,email_from_address`.
  - `var ErrNameTaken = errors.New("store: name taken")` and `var ErrNotFound = errors.New("store: not found")`. Reuse `ErrNotFound` if it already exists.
  - Segment functions:
    - `ListSegments(ctx, db *pgxpool.Pool) ([]Segment, error)`, ordered by name;
    - `CreateSegment(ctx, db, name string, r audience.Rule) (Segment, error)`;
    - `UpdateSegment(ctx, db, id int64, name string, r audience.Rule) (Segment, error)`;
    - `DeleteSegment(ctx, db, id int64) error`.
  - Template functions: `ListTemplates`, `CreateTemplate(ctx, db, name, brief string)`, `UpdateTemplate(ctx, db, id, name, brief)`, `DeleteTemplate(ctx, db, id)`. Same shapes as the segment functions.
  - Settings functions: `GetSettings(ctx, db) (Settings, error)` and `PutSettings(ctx, db, s Settings) (Settings, error)`.
  - `DuplicateCampaign(ctx, db, id int64) (newID int64, err error)` copies brief, rule, content and content_b into a new draft.

- [ ] **Step 1: Write the failing tests** in `workspace_test.go`, using `testutil.DB(t)`:
  - `TestSegmentCRUD`: create "VIP" → list contains it → update the name to "VIP 2" → delete → list no longer has it.
  - `TestSegmentNameUniqueIgnoringCase`: create "Sepet"; creating "sepet" returns `errors.Is(err, store.ErrNameTaken)`.
  - `TestTemplateCRUD`: same as the segment CRUD test.
  - `TestSettingsSingleRow`: `GetSettings` returns the seeded `SHOP`. After `PutSettings` with `SMSSender: "MARKA"`, `GetSettings` returns `MARKA`. `SELECT count(*) FROM settings` = 1.
  - `TestDuplicateCampaign`: a campaign with content and content_b, status set to `done`, gives a duplicate with `status='draft'` and the same brief, rule, content and content_b.
  - `TestMigrationBackfillsSender` (Review Focus 1): insert a campaign with status `done` and `sender` NULL, run the backfill statement from the migration as a SQL constant shared with the migration (or re-run the migration's UPDATE), and assert `sender->>'sms_sender' = 'SHOP'`.
- [ ] **Step 2:** Run `go test ./internal/store/ -run 'Segment|Template|Settings|Duplicate|Backfill'`. Expected: FAIL (undefined: `store.CreateSegment` …).
- [ ] **Step 3: Write `005_workspace.sql`.**
  - Create the tables from the spec (segments, templates, settings with `id boolean primary key default true check (id)`). Add `CREATE UNIQUE INDEX segments_name_lower ON segments (lower(name))`, and `ALTER TABLE campaigns ADD COLUMN sender jsonb`.
  - Seed rows from Global Constraints.
  - Backfill: `UPDATE campaigns SET sender = jsonb_build_object(...) WHERE status <> 'draft' AND sender IS NULL`.
- [ ] **Step 4: Implement the store functions in `workspace.go`.** Map unique-violation `23505` to `ErrNameTaken`. A missing row maps to `ErrNotFound`.
- [ ] **Step 5:** Run `go test ./internal/store/`. Expected: PASS. Then run `make test`. Expected: PASS.
- [ ] **Step 6: Commit** with `feat(store): segments, templates, settings and campaign duplicate`.

### Task 2: HTTP API for the workspace

**Files:**
- Create: `internal/httpapi/workspace.go`
- Modify:
  - `internal/httpapi/server.go`: register the routes.
  - `internal/httpapi/campaigns.go`: the list row gains `channels []string`; add the duplicate handler.
  - `internal/send/policy.go`: add `const RatePerChannel = 100`.
  - `cmd/api/main.go` and `internal/send/send_integration_test.go`: use `send.RatePerChannel` instead of the `100` literal.
- Test: `internal/httpapi/workspace_test.go`

**Interfaces:**
- Consumes: Task 1 store functions, `audience.Validate`, `audience.Count`, and the `fail`/`readJSON`/`writeJSON`/`pathID` helpers.
- Produces these routes and JSON shapes:
  - `GET /api/segments` → `[{id,name,rule,count:{total,sms,email},created_at,updated_at}]`.
  - `POST /api/segments` `{name,rule}` → 201 segment. Errors: 400 `bad_request` (name) and 400 `invalid_rule` with `details: []FieldError`, or `unsupported` → 400 `invalid_rule`; 409 `name_taken`.
  - `PUT /api/segments/{id}` → 200, same checks. `DELETE /api/segments/{id}` → 204, or 404 `not_found`.
  - `POST /api/audience/count` `{rule}` → 200 `{total,sms,email}`, or 400 `invalid_rule`.
  - `GET /api/templates`, `POST /api/templates` `{name,brief}`, `PUT /api/templates/{id}`, `DELETE /api/templates/{id}`.
  - `GET /api/settings` → `{settings:{…}, rules:{rate_per_channel:100, max_attempts:send.MaxAttempts, retry:"429 and 5xx, exponential backoff", dedup:"one message per campaign, person and channel", schedule_window:"1 minute to 30 days, Istanbul time", sms_max:content.MaxSMS, subject_max:content.MaxSubject, body_max:content.MaxBody}}`.
  - `PUT /api/settings` → 200 `{settings}`, or 400 `bad_request` with `details` per field (`sms_sender`, `email_from_address`, …).
  - `POST /api/campaigns/{id}/duplicate` → 201 campaign view (the same `view()` as get).
  - `GET /api/campaigns` rows gain `"channels":["sms","email"]`.

- [ ] **Step 1: Write the failing tests**, using `newServer`/`do`:
  - `TestSegmentsAPI`: POST valid → 201. GET lists it with `count.total > 0`. POST the same name in other case → 409 `name_taken` (Review Focus 3). PUT a rule with `{"field":"password"}` → 400 `invalid_rule`. DELETE → 204, then DELETE again → 404.
  - `TestAudienceCount`: the count for the seeded İstanbul rule equals the `counts` that `POST /api/campaigns` returns for the same rule through the fake LLM. An off-whitelist field gives 400.
  - `TestTemplatesAPI`: CRUD, with a 2001-char brief → 400.
  - `TestSettingsAPI`: GET returns `rules.rate_per_channel == 100`. PUT `sms_sender:"1BAD"` → 400 with a `sms_sender` detail. PUT `email_from_address:"a@gmail.com"` → 400. A valid PUT → 200 and the change persists.
  - `TestDuplicateCampaignAPI`: duplicate a generated campaign. The fake LLM's call count is unchanged, the new id differs, the status is draft, and the content equals the original's.
  - `TestListHasChannels`: list rows carry `channels`.
- [ ] **Step 2:** Run `go test ./internal/httpapi/ -run 'Segments|AudienceCount|Templates|Settings|Duplicate|ListHasChannels'`. Expected: FAIL.
- [ ] **Step 3: Implement `workspace.go`.** Validate a rule exactly as `putRule` does: `audience.Validate` plus `Unsupported`. Field validation lives in small funcs: `validName(s) bool` and `validSender(s) bool` (regex from Global Constraints), and `validFrom(addr) bool` via `net/mail.ParseAddress` plus the domain check.
- [ ] **Step 4:** Run `go test ./internal/httpapi/`, then `make test`. Expected: PASS.
- [ ] **Step 5: Commit** with `feat(api): segments, templates, settings, audience count and duplicate`.

### Task 3: Sender snapshot through the send path

**Files:**
- Modify:
  - `internal/send/approve.go`: inside the approve tx, after validation, `UPDATE campaigns SET sender = (SELECT jsonb_build_object(...) FROM settings)`.
  - `internal/store/messages.go`: `Message` gains `From string` as the **last** field (`RowToStructByPos`), and `ClaimBatch` selects it.
  - `internal/send/provider.go`: the payload adds `"from": m.From`.
  - `internal/mockprovider/provider.go`: decode `From`; an empty `From` → 400 (counted in `Failed`); new `Stats.BySender map[string]int` with json `by_sender`, keyed `"channel:from"`.
- Test: `internal/send/send_integration_test.go`, `internal/mockprovider/provider_test.go`

**Interfaces:**
- Produces: `store.Message.From`, which is `sender->>'sms_sender'` for sms and `format('%s <%s>', sender->>'email_from_name', sender->>'email_from_address')` for email, read from the message's campaign. Also `mockprovider.Stats.BySender`.

- [ ] **Step 1: Write the failing tests.**
  - `TestSenderTravelsAndIsSnapshotted` in `send_integration_test.go`:
    - set settings to `SMSSender:"FIRST"`, `EmailFromName:"First"`, `EmailFromAddress:"a@first.example.com"`;
    - approve a `draftCampaign` with both channels;
    - call `store.PutSettings` with `SECOND`;
    - `runUntilDone`.
    - Assert that `stats.BySender["sms:FIRST"]` equals the SMS sent count, `stats.BySender["email:First <a@first.example.com>"]` equals the email count, there is no key containing `SECOND`, and `assertNoDuplicates`.
  - `TestMissingFromRejected` in `provider_test.go`: POST without `from` → 400.
  - `TestPreMigrationCampaignStillSends` (Review Focus 1): approve, then null `sender` with an UPDATE and re-run the migration's backfill UPDATE, then run. All messages are sent with `from` `SHOP`.
- [ ] **Step 2:** Run `go test ./internal/send/ ./internal/mockprovider/ -run 'Sender|MissingFrom|PreMigration'` (needs `TEST_DATABASE_URL`). Expected: FAIL.
- [ ] **Step 3: Implement** the four modifications above. ClaimBatch adds a subquery on `campaigns c WHERE c.id = m.campaign_id` as the final RETURNING column, with `COALESCE(..., '')`.
- [ ] **Step 4:** Run `make test`. Expected: PASS, including every existing integration test.
- [ ] **Step 5: Commit** with `feat(send): campaigns snapshot the sender at approve; provider receives from`.

### Task 4: Theme, fonts and UI kit

**Files:**
- Create:
  - `web/src/theme.css`: tokens for light and dark, base type, focus ring.
  - `web/src/lib/theme.js`.
  - `web/src/components/ui/{UiCard,UiField,UiBadge,StatusBadge,UiSegmented,UiSwitch,UiModal,UiDrawer,UiToastHost,UiSkeleton,UiEmptyState,UiIcon}.vue`.
  - `web/src/lib/toast.js`.
- Modify:
  - `web/index.html`: an inline pre-paint theme script and font preloads.
  - `web/src/main.js`: import `theme.css`.
  - `web/src/style.css`: delete it, or reduce it to imports.
  - `web/public/fonts/*`: swap the fonts.
- Test: `web/src/lib/theme.test.js`, `web/src/lib/toast.test.js`, `web/src/components/ui/UiModal.test.js`

**Interfaces:**
- Produces:
  - `theme.js`: `initialTheme(): 'light'|'dark'`, `setTheme(t)` (sets `document.documentElement.dataset.theme` and localStorage), and `useTheme()` → `{ theme: Ref, toggle() }`.
  - `toast.js`: `TOAST_KEY` symbol. `createToasts()` returns `{ items: Ref<[]>, push({ text, tone?: 'ok'|'error'|'info', action?: { label, run }, ms?: number }) → id, dismiss(id) }`. `useToast()` = `inject(TOAST_KEY)`.
  - The `UiModal` and `UiDrawer` props `open`, `title` and `@close` both trap focus and close on Esc. `UiDrawer` opens from the right, and is a bottom sheet under 640px.
  - `UiIcon` props `name` (megaphone, users, template, settings, plus, search, x, chevron, sun, moon, undo, phone, mail, alert, check).

- [ ] **Step 1: Write the failing tests.**
  - `theme.test.js`:
    - no stored value and `matchMedia` dark → `initialTheme()==='dark'`;
    - stored `'light'` → `'light'`;
    - stored `'purple'` → falls back to the system theme (Review Focus 4);
    - `setTheme('dark')` sets `data-theme` and storage.
  - `toast.test.js`: `push({ms:6000})` auto-dismisses after `vi.advanceTimersByTime(6000)`; `dismiss` removes it immediately.
  - `UiModal.test.js`: Esc emits `close`.
- [ ] **Step 2:** Run `cd web && npx vitest run src/lib src/components/ui`. Expected: FAIL.
- [ ] **Step 3: Implement.** Fetch the fonts with `impeccable font-fetch "Albert Sans" --weights 400,500,600,700 --out web/public/fonts` and `"Fragment Mono" --weights 400`. Delete the old font files.
- [ ] **Step 4:** Run `cd web && npx vitest run`. Expected: the new tests pass. The old views may fail until Tasks 5–8, so commit only once Task 5 is green.
- [ ] **Step 5:** Commit together with Task 5.

### Task 5: Shell, sidebar, router and API client

**Files:**
- Create: `web/src/components/AppSidebar.vue`, `web/src/lib/router.js`
- Modify: `web/src/App.vue` (rewrite), `web/src/api.js` (add the functions below), `web/src/components/MockBanner.vue` (restyle)
- Test: `web/src/lib/router.test.js`, `web/src/App.test.js`

**Interfaces:**
- Consumes: Task 4 (`useTheme`, `createToasts`, `TOAST_KEY`, `UiToastHost`, `UiIcon`).
- Produces:
  - `router.js`: `parse(hash: string) → { name: 'campaigns'|'campaign'|'compose'|'send'|'segments'|'templates'|'settings', id?: number, params?: object }`. Redirects: `''`, `'#/'`, `'#/compose'` → `{name:'compose', id:null}`. `useRoute()` → a reactive route bound to `hashchange`.
  - `api.js` additions:
    - `duplicate(id)`
    - `segments: { list, create(name, rule), update(id, name, rule), remove(id) }`
    - `countRule(rule)`
    - `templates: { list, create(name, brief), update(id, name, brief), remove(id) }`
    - `settings: { get, put(s) }`
  - `App.vue` provides the toasts with `provide(TOAST_KEY, createToasts())`. It renders `AppSidebar` (workspace name from `api.settings.get()`, nav counts, theme toggle, collapse saved in localStorage `scc-sidebar`) and the routed view.

- [ ] **Step 1: Write the failing tests.**
  - `router.test.js`: `parse('#/campaigns/12')` → `{name:'campaign',id:12}`; `parse('#/')` → compose new; `parse('#/send/5')` → `{name:'send',id:5}`; an unknown hash → campaigns.
  - `App.test.js`: with the API mocked, it renders the sidebar with "Campaigns, Audiences, Templates, Settings". Clicking the theme toggle flips `document.documentElement.dataset.theme`.
- [ ] **Step 2:** Run `npx vitest run src/lib/router.test.js src/App.test.js`. Expected: FAIL.
- [ ] **Step 3:** Implement. Views not yet built render a placeholder `UiEmptyState`.
- [ ] **Step 4:** Run `npx vitest run src/lib src/App.test.js src/components/ui`. Expected: PASS.
- [ ] **Step 5: Commit** Tasks 4–5 with `feat(web): theme with dark mode, UI kit, shell and router`.

### Task 6: Campaigns table, drawer, duplicate and undo delete

**Files:**
- Create: `web/src/views/CampaignsView.vue`, `web/src/components/CampaignDetail.vue`, `web/src/lib/pendingDelete.js`
- Delete: `web/src/views/Campaigns.vue`. Move its tests into `CampaignsView.test.js`.
- Test: `web/src/views/CampaignsView.test.js`, `web/src/lib/pendingDelete.test.js`

**Interfaces:**
- Consumes: `api.list`, `api.get`, `api.duplicate`, `api.deleteCampaigns`, `useToast`, the UI kit, StatusBadge.
- Produces: `pendingDelete.js` (a module-level reactive store, so it survives view changes):
  - `schedule(ids: number[], { onCommitError })`: hides them, starts a 6000 ms timer, then calls `api.deleteCampaigns(ids)`.
  - `undo(token)`.
  - `isPending(id) → boolean`.
  - It returns a token, and the toast's "Undo" calls `undo(token)`.

- [ ] **Step 1: Write the failing tests.**
  - The six existing Campaigns tests, ported to the new markup.
  - `pendingDelete.test.js`:
    - `schedule([9])` → `isPending(9)`;
    - after 6000 ms, `deleteCampaigns` is called with `[9]`;
    - `undo` before 6000 ms → not called and not pending;
    - commit rejects → no longer pending, and `onCommitError` called with the ids;
    - (Review Focus 2) unmounting the view before 6000 ms still commits.
  - `CampaignsView.test.js`:
    - status filter chips show counts;
    - search on the brief's first line filters;
    - the row drawer shows rule, copy and results;
    - "Duplicate" calls `api.duplicate` and navigates to `#/compose/<newId>`;
    - deleting a `done` row asks for confirmation first, a draft deletes instantly with an undo toast.
- [ ] **Step 2:** Run `npx vitest run src/views/CampaignsView.test.js src/lib/pendingDelete.test.js`. Expected: FAIL.
- [ ] **Step 3:** Implement. The name column is the first line of the brief. Columns: name, status, channels, progress (sent / total), created. Bulk delete reuses `pendingDelete.schedule`.
- [ ] **Step 4:** Run the same command. Expected: PASS.
- [ ] **Step 5: Commit** with `feat(web): campaigns table, details drawer, duplicate, undo delete`.

### Task 7: Composer rebuilt as steps (logic moved over intact)

**Files:**
- Create:
  - `web/src/views/ComposerView.vue`: owns the state and logic moved from today's `Composer.vue`.
  - `web/src/components/composer/{BriefStep,AudienceStep,DraftStep,ApproveStep,ComposerSummary}.vue`: presentational, props and emits only.
- Modify:
  - `web/src/components/RuleChips.vue`: emit `dirty` (boolean) whenever the staged draft differs from the `rule` prop; add an optional `standalone` prop (no campaign; "Update audience" emits `apply`, unchanged).
  - `ChannelEditor.vue`, `PreviewStage.vue`, `StepBar.vue`, `ABPanel.vue`: restyle only, to the new tokens.
- Delete: `web/src/views/Composer.vue`. Port `Composer.test.js` into `ComposerView.test.js`.
- Test: `web/src/views/ComposerView.test.js`, `web/src/components/RuleChips.test.js`

**Interfaces:**
- Consumes:
  - the `id` prop (`null` for new);
  - `params.segment`, a segment id queued by "Use in a campaign";
  - `params.template`, a template id that prefills the brief;
  - `api.segments.list`, `api.templates.list`, `useToast`.
- Produces: no new exports. Its behaviour is defined by the tests.

- [ ] **Step 1: Port the 46 existing Composer tests.** Keep each test's assertions and update only the selectors. They must keep proving:
  - the save chain and 409;
  - approve gating, the double-click guard and the 8 s timeout;
  - consent bars;
  - the SMS parts recap;
  - A/B lock and compare;
  - the schedule window;
  - the regenerate guard;
  - placeholder and server errors;
  - 404 for a missing id;
  - "Nobody matches".
- [ ] **Step 2: Add the new failing tests.**
  - `blocks approve while rule edits are staged`: RuleChips emits `dirty: true`, the Approve button is disabled, and the status reads `Update the audience to approve`.
  - `every disabled approve says why`: with total 0 and no drafts, the status reads `Nobody to send to. Widen the audience to approve.`
  - `confirm timer pauses while the approve area has focus`: arm, focus inside the approve area, advance 10000 ms → still armed. Blur, advance 8000 ms → disarmed.
  - `apply segment keeps the campaign's channels`: campaign channels `['sms']`, segment rule channels `['sms','email']` → `api.putRule` is called with the segment's conditions and `channels:['sms']`.
  - `save audience as segment`: calls `api.segments.create(name, currentRule)`; a 409 shows an inline error.
  - `template prefills the brief`.
  - `approve navigates to the live view`: after `api.approve` resolves, `location.hash === '#/send/7'` (today it goes to `#/campaigns/7`).
- [ ] **Step 3:** Run `npx vitest run src/views/ComposerView.test.js src/components/RuleChips.test.js`. Expected: FAIL.
- [ ] **Step 4: Implement.** Layout per the prototype:
  - the step content on the left and `ComposerSummary` sticky on the right, with audience counts, channels, languages, parts, schedule and the Approve area;
  - under 860px, the summary collapses to a fixed bottom bar.

  "Use in a campaign" flow: when `params.segment` is set and Claude's rule arrives (after `api.create`), fetch the segment and `putRule` with its conditions and the campaign's channels. If it was deleted, toast `Segment no longer exists; kept Claude's audience` (the test for this is in Task 9).
- [ ] **Step 5:** Run `npx vitest run`. Expected: all tests in this task pass.
- [ ] **Step 6: Commit** with `feat(web): composer as steps with sticky summary, segments and templates`.

### Task 8: Live send view

**Files:**
- Create: `web/src/views/LiveSendView.vue`
- Delete: `web/src/views/Dashboard.vue`. Port `Dashboard.test.js` into `LiveSendView.test.js`.
- Modify: `ThroughputChart.vue` (restyle). `ABPanel.vue` is used here.
- Test: `web/src/views/LiveSendView.test.js`

**Interfaces:**
- Consumes: the `id` prop, `stream('/campaigns/:id/events')`, `stream('/stats/stream')`, `api.get`, `api.cancel`, `useToast`.

- [ ] **Step 1: Port the 7 Dashboard tests**, and add:
  - a toast "Send finished: N sent · M failed" fires once when the status turns `done`;
  - the header shows the campaign's sender snapshot (`From: SHOP · Shop <news@shop.example.com>`);
  - the chart renders only while queued or sending.
- [ ] **Step 2:** Run `npx vitest run src/views/LiveSendView.test.js`. Expected: FAIL.
- [ ] **Step 3: Implement** per the prototype's Live view:
  - progress per channel against 100/s;
  - delivered, retrying, 429 and failed counts;
  - a delivery feed;
  - the phone and inbox;
  - A/B results with the verdict;
  - cancel for scheduled sends.
- [ ] **Step 4:** Run the same command. Expected: PASS.
- [ ] **Step 5: Commit** with `feat(web): live send view`.

### Task 9: Audiences, Templates and Settings views

**Files:**
- Create: `web/src/views/{SegmentsView,TemplatesView,SettingsView}.vue`
- Test: `web/src/views/{SegmentsView,TemplatesView,SettingsView}.test.js`, plus one test in `ComposerView.test.js`

**Interfaces:**
- Consumes: Task 5's api functions, RuleChips `standalone`, `useToast`.

- [ ] **Step 1: Write the failing tests.**
  - `SegmentsView`:
    - lists segments with counts;
    - opening one shows RuleChips;
    - "Update audience" calls `api.countRule` and shows `{total, sms, email}`;
    - saving a duplicate name shows `That name is already used` inline;
    - "Use in a campaign" navigates to `#/compose/new?segment=<id>`.
  - `TemplatesView`: CRUD, with name and brief limits shown inline; "Use this template" navigates to `#/compose/new?template=<id>`.
  - `SettingsView`:
    - renders the read-only rules from `api.settings.get().rules` (asserts `100 messages per second per channel`);
    - an invalid `sms_sender` shows the server's field error inline;
    - saving toasts `Settings saved`.
  - `ComposerView`, Review Focus 5: `params.segment` pointing to a segment that now returns 404 → Claude's rule is kept, and a toast reads `Segment no longer exists; kept Claude's audience`.
- [ ] **Step 2:** Run `npx vitest run src/views`. Expected: FAIL.
- [ ] **Step 3:** Implement. `router.parse` reads the `?segment=` and `?template=` query after the hash path into `params`; add a case to `router.test.js`.
- [ ] **Step 4:** Run `npx vitest run`. Expected: PASS.
- [ ] **Step 5: Commit** with `feat(web): audiences, templates and settings`.

### Task 10: Docs, visual check, full gate

**Files:**
- Modify: `PRODUCT.md` (Identity line), `DECISIONS.md` (Frontend section), `README.md` (API table, screens), `CLAUDE.md` (Layout line if paths changed)
- Regenerate: `DESIGN.md`, `.impeccable/design.json`

- [ ] **Step 1: Update the docs.**
  - PRODUCT.md identity: warm grey and İznik teal per design 20; never the Insider logo or name.
  - DECISIONS.md entries, each with its rejected alternatives:
    - segments are real and validated on save and on apply, and applying keeps the channels;
    - templates;
    - settings, with the rules taken from constants;
    - the sender snapshot at approve;
    - undo delete with a 6 s commit;
    - the English-only UI;
    - dark mode;
    - duplicate on the server without an LLM call.
  - README: add the new routes to the API table and update the screens list.
- [ ] **Step 2:** Run `docker compose up --build -d`. Screenshot `#/campaigns`, `#/compose/4`, `#/send/9`, `#/segments`, `#/templates` and `#/settings` at 1440×900 and 390×844, in light and dark, with `impeccable shot`. Fix overflow, contrast and overlap.
- [ ] **Step 3:** Run `impeccable detect --json web/src`. Expected: `[]` or only justified advisories.
- [ ] **Step 4:** Run `make test`. Expected: all Go packages `ok` and all web tests passed.
- [ ] **Step 5: Commit** with `docs: enterprise console redesign`. DESIGN.md is regenerated by the impeccable documenter at finish.

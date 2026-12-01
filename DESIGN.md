---
name: Smart Campaign Composer
description: A calm B2B console for composing, approving and watching an AI-drafted SMS and email campaign.
colors:
  bg: "#F5F4F1"
  surface: "#FFFFFF"
  raised: "#FBFAF8"
  sunken: "#EEECE8"
  hover: "#F2F0EC"
  row-hover: "#FAF9F6"
  line: "#E4E1DB"
  line-strong: "#D1CDC5"
  text: "#1E1C19"
  text-secondary: "#504C45"
  text-tertiary: "#686359"
  iznik-teal: "#0D6B66"
  iznik-teal-fill: "#0D6B66"
  iznik-teal-fill-hover: "#0A5853"
  iznik-teal-weak: "#E3F0EE"
  iznik-teal-ink: "#09504C"
  iznik-teal-ring: "rgba(13,107,102,.16)"
  glaze-grey: "#6F8E8B"
  ok: "#2E6A35"
  ok-bg: "#E6F1E4"
  warn: "#875200"
  warn-bg: "#FAF0DA"
  err: "#AE261C"
  err-bg: "#FBE9E6"
  info: "#45495F"
  info-bg: "#ECEDF1"
  switch-off: "#C9C4BB"
  scrim: "rgba(30,28,25,.38)"
  toast-ground: "#24221F"
  toast-text: "#F4F2EE"
  dark-bg: "#141311"
  dark-surface: "#1D1B18"
  dark-raised: "#211F1C"
  dark-sunken: "#181715"
  dark-hover: "#25231F"
  dark-row-hover: "#22201D"
  dark-line: "#2E2B27"
  dark-line-strong: "#433F38"
  dark-text: "#EEEBE5"
  dark-text-secondary: "#C6C1B8"
  dark-text-tertiary: "#9D978C"
  dark-iznik-teal: "#3FB2A9"
  dark-iznik-teal-fill: "#117A73"
  dark-iznik-teal-fill-hover: "#14897F"
  dark-iznik-teal-weak: "#163634"
  dark-iznik-teal-ink: "#8FDAD2"
  dark-iznik-teal-ring: "rgba(63,178,169,.28)"
  dark-glaze-grey: "#7FA6A2"
  dark-ok: "#86CF91"
  dark-ok-bg: "#1B2F1D"
  dark-warn: "#E5B357"
  dark-warn-bg: "#33270F"
  dark-err: "#FF8A7D"
  dark-err-bg: "#3A1B17"
  dark-info: "#B6BAD0"
  dark-info-bg: "#252733"
  dark-switch-off: "#4A463F"
  dark-scrim: "rgba(0,0,0,.55)"
typography:
  figure:
    fontFamily: "Albert Sans, system-ui, -apple-system, Segoe UI, sans-serif"
    fontSize: "28px"
    fontWeight: 600
    lineHeight: 1.1
    letterSpacing: "-0.02em"
    fontFeature: "\"tnum\" 1"
  headline:
    fontFamily: "Albert Sans, system-ui, -apple-system, Segoe UI, sans-serif"
    fontSize: "22px"
    fontWeight: 600
    lineHeight: 1.25
    letterSpacing: "-0.015em"
  title:
    fontFamily: "Albert Sans, system-ui, -apple-system, Segoe UI, sans-serif"
    fontSize: "15px"
    fontWeight: 600
    lineHeight: 1.5
    letterSpacing: "-0.005em"
  body:
    fontFamily: "Albert Sans, system-ui, -apple-system, Segoe UI, sans-serif"
    fontSize: "14px"
    fontWeight: 400
    lineHeight: 1.5
    fontFeature: "\"tnum\" 1"
  meta:
    fontFamily: "Albert Sans, system-ui, -apple-system, Segoe UI, sans-serif"
    fontSize: "12.5px"
    fontWeight: 400
    lineHeight: 1.5
  label:
    fontFamily: "Albert Sans, system-ui, -apple-system, Segoe UI, sans-serif"
    fontSize: "13px"
    fontWeight: 600
    lineHeight: 1.5
  mono:
    fontFamily: "Fragment Mono, ui-monospace, Menlo, monospace"
    fontSize: "12.5px"
    fontWeight: 400
    letterSpacing: "-0.01em"
rounded:
  r1: "6px"
  r2: "10px"
  pill: "999px"
spacing:
  s1: "4px"
  s2: "8px"
  s3: "12px"
  s4: "16px"
  s5: "24px"
  s6: "32px"
  s7: "48px"
components:
  button-primary:
    backgroundColor: "{colors.iznik-teal-fill}"
    textColor: "#FFFFFF"
    typography: "{typography.body}"
    rounded: "{rounded.r1}"
    padding: "0 14px"
    height: "34px"
  button-primary-hover:
    backgroundColor: "{colors.iznik-teal-fill-hover}"
  button-secondary:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.text}"
    rounded: "{rounded.r1}"
    padding: "0 14px"
    height: "34px"
  button-secondary-hover:
    backgroundColor: "{colors.hover}"
  button-ghost:
    textColor: "{colors.text-secondary}"
    rounded: "{rounded.r1}"
    padding: "0 14px"
    height: "34px"
  button-danger:
    backgroundColor: "{colors.err}"
    textColor: "#FFFFFF"
    rounded: "{rounded.r1}"
    padding: "0 14px"
    height: "34px"
  button-small:
    padding: "0 10px"
    height: "28px"
  icon-button:
    textColor: "{colors.text-secondary}"
    rounded: "{rounded.r1}"
    size: "32px"
  input:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.text}"
    rounded: "{rounded.r1}"
    padding: "0 10px"
    height: "36px"
  card:
    backgroundColor: "{colors.surface}"
    rounded: "{rounded.r2}"
    padding: "16px"
  badge:
    backgroundColor: "{colors.sunken}"
    textColor: "{colors.text-secondary}"
    typography: "{typography.meta}"
    rounded: "{rounded.pill}"
    padding: "0 8px"
    height: "22px"
  badge-sending:
    backgroundColor: "{colors.iznik-teal-weak}"
    textColor: "{colors.iznik-teal-ink}"
  nav-item:
    textColor: "{colors.text-secondary}"
    rounded: "{rounded.r1}"
    padding: "0 10px"
    height: "36px"
  nav-item-active:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.text}"
  filter-tab-active:
    backgroundColor: "{colors.iznik-teal-weak}"
    textColor: "{colors.iznik-teal-ink}"
    rounded: "{rounded.r1}"
    height: "32px"
  toast:
    backgroundColor: "{colors.toast-ground}"
    textColor: "{colors.toast-text}"
    rounded: "{rounded.r2}"
    padding: "12px 8px 12px 14px"
  modal:
    backgroundColor: "{colors.surface}"
    rounded: "{rounded.r2}"
    width: "460px"
  drawer:
    backgroundColor: "{colors.surface}"
    width: "480px"
---

# Design System: Smart Campaign Composer

## Overview

**Creative North Star: "The Quiet Console"**

A warm-grey operations console in the family of good B2B admin tools: a sunken sidebar, a sticky translucent top bar with breadcrumbs, and content held in white cards on a stone-coloured ground. Nothing decorates. Hierarchy comes from weight, tone and a 1px line, and depth stays shallow. The interface is meant to be read at working speed by a marketer who checks a count, a limit or a consent number and moves on.

One colour carries intent: İznik teal, the glaze of the tiles, chosen over the default SaaS blue or indigo. It marks the primary action, the current place, focus, and progress. Everything else is warm neutral, and status meaning lives in its own muted tones. Both themes are first-class. The dark theme has its own values, not an inversion, and every text pair is at least 4.5:1.

Albert Sans sets all prose and numbers, with tabular figures on by default so counts line up. Fragment Mono appears only where a value is literal: campaign numbers, character counters, variant tags, the "writing" indicator and preview captions.

**Key Characteristics:**
- Warm-grey neutrals (bg, surface, sunken, raised) layered by tone and a 1px line, never by colour.
- One accent, İznik teal, in four roles: stroke, fill, weak wash, ink on wash.
- Albert Sans for everything readable; Fragment Mono for literal values only.
- Light and dark themes switched by `data-theme` on `<html>`, set before first paint.
- Compact density: 34px buttons, 36px inputs and nav rows, 14px body.

## Colors

Warm stone neutrals with a single deep teal; status tones are separate, muted and always paired with a wash.

### Primary
- **İznik Teal** (`iznik-teal`): the stroke form of the accent. Focus outlines, the focused input border, the on state of the switch, progress fills (minibar, tracks, send bar), the current step's number ring, the active nav icon, the active underline tab, and the armed ring on the composer summary. In dark it lifts to `dark-iznik-teal` so strokes stay visible.
- **İznik Teal Fill** (`iznik-teal-fill`, hover `iznik-teal-fill-hover`): the surface form, always under white text. Primary buttons, the workspace monogram, completed step discs. In dark it stays deep (`dark-iznik-teal-fill`) so white text keeps 5.18:1.
- **Teal Wash** (`iznik-teal-weak`) with **Teal Ink** (`iznik-teal-ink`): the selected-state pair. Active filter tab, selected table row, current segment in a list, the current step, the bulk-selection toolbar, the "sending" badge, variant tags, verdicts, new inbox rows, the confirm recap.
- **Glaze Grey** (`glaze-grey`): a desaturated teal-grey, used only as the second series in a two-part bar (variant B in the A/B split, the second channel track). It is a data companion, never an action colour.

### Neutral
- **Stone Ground** (`bg`): page background.
- **Surface** (`surface`): cards, modal, drawer, inputs, the active nav item.
- **Raised** (`raised`): card and modal footers, table header row, dashed example briefs.
- **Sunken** (`sunken`): the sidebar, neutral badges, chips, empty-state and template icon tiles, tracks, the code chip.
- **Hover** (`hover`) and **Row Hover** (`row-hover`): pointer feedback on ghost controls and table rows.
- **Line** (`line`) and **Line Strong** (`line-strong`): dividers and card borders; input and secondary-button borders.
- **Text / Text Secondary / Text Tertiary** (`text`, `text-secondary`, `text-tertiary`): primary copy, control labels, and meta. Tertiary still clears 5:1 on `sunken`.

### Status tones
Each tone is a text colour on its own wash, used as a pair: `ok`/`ok-bg` (done, delivered, valid), `warn`/`warn-bg` (scheduled, mock-mode banner, notices), `err`/`err-bg` (errors, failed sends, destructive actions), `info`/`info-bg` (approved). Campaign status maps fixed: draft neutral, scheduled warn, approved info, sending accent with a pulsing dot, done ok.

### Named Rules
**The One Glaze Rule.** İznik teal is the only hue that means "act here", "you are here" or "in progress". No second accent, no gradient, no tinted cards. Status colours report state; they never decorate.

**The Pair Rule.** Teal ink sits only on teal wash, and status text only on its own wash. White text sits only on `iznik-teal-fill` or `err` in light.

**The Own Values Rule.** Dark is a second palette with its own values, not an inversion. A new token gets both a light and a `:root[data-theme=dark]` value, or it does not ship.

## Typography

**Display Font:** none. The system has no display face.
**Body Font:** Albert Sans (with system-ui, -apple-system, Segoe UI, sans-serif), self-hosted woff2, weights 400 to 700, Latin and Latin Extended subsets so Turkish renders in the face.
**Label/Mono Font:** Fragment Mono 400 (with ui-monospace, Menlo, monospace).

**Character:** a plain, slightly geometric grotesque that stays legible at 12.5px, paired with a narrow mono that marks a value as literal rather than prose.

### Hierarchy
- **Figure** (600, 28px, 1.1, -0.02em): the matching-people count in the composer. KPI values on the live view use 22px 600; schedule recap values 18px 600.
- **Headline** (600, 22px, 1.25, -0.015em): page titles; 20px at 900px and below.
- **Title** (600, 15px): card titles and empty-state headings. Modal titles 16px, drawer titles 17px, template rows 14.5px.
- **Body** (400, 14px, 1.5): all copy and controls. Tabular figures are on globally.
- **Meta** (400, 12.5 to 13.5px, `text-tertiary`): card subtitles, page subtitles, table headers (500), hints, counts.
- **Label** (600, 13px): field labels. Section labels inside drawers are 12.5px 600 with 0.01em tracking, in sentence case.
- **Mono** (400, 12.5px, -0.01em): campaign numbers ("No. 12"), character counters, variant tags (11.5px), preview captions (12px).

### Named Rules
**The Literal Mono Rule.** Fragment Mono marks values a person might copy or compare (ids, counts against a limit, variant keys). It never sets headings or prose.

**The Sentence Case Rule.** Labels, section titles and buttons are sentence case. No uppercase tracking labels above headings.

## Layout

An app shell: a 236px sticky sidebar (64px when collapsed, desktop only) beside a column holding a 56px sticky top bar and the content. Content is centred at max 1280px with 24px top, 32px side and 48px bottom padding. Spacing follows a 4px base (4, 8, 12, 16, 24, 32, 48); cards and grids gap at 16px, page header to content at 24px.

Page structure repeats: a page header (title, meta line, actions pushed right), then cards. The composer is a two-column grid with a 300px sticky summary (top 72px); audience and draft sections split again into a main column and a 280 to 300px side column. Segments and Templates use a 300px list beside a detail card. The live view uses a five-up KPI strip of 1px-gapped cells, then a 1.15:1 two-column grid.

Breakpoints: at 1180px every two-column grid stacks and the summary stops sticking. At 900px the sidebar becomes an off-canvas 248px drawer behind a scrim, breadcrumbs keep only the last item, the campaigns table reflows into two-column row cards, KPI cells go two-up, and the composer gains a fixed bottom bar (`.mbar`) with the message total and a Review button. On coarse pointers buttons grow to 40px (small buttons 34px).

## Elevation & Depth

Mostly flat and tonal. Surfaces separate by the step from `bg` to `surface` to `sunken`, plus a 1px `line`. Two shadows exist and nothing else.

### Shadow Vocabulary
- **Hairline lift** (`--sh1`: `0 1px 2px rgba(30,28,25,.06)`; dark `0 1px 2px rgba(0,0,0,.4)`): cards, secondary buttons, the active nav item and segmented option, the step bar, the phone frame.
- **Pop** (`--shpop`: `0 16px 40px -12px rgba(30,28,25,.28), 0 2px 6px rgba(30,28,25,.08)`; dark at .7/.4 black): only for things above the page: modal, drawer, toasts, the mobile sidebar.

The top bar uses translucency instead of shadow (`topbar` at 92% with an 8px blur). Scrims are warm (`scrim`) in light and 55% black in dark.

### Named Rules
**The Two Shadows Rule.** At rest a surface gets the hairline or nothing. The pop shadow belongs to overlays only.

## Shapes

Gently rounded and consistent: 6px (`r1`) for controls, inputs, nav rows, notices and tabs; 10px (`r2`) for cards, modal, toasts and mail previews; full pills for badges and the switch. Icon tiles round at 10 to 12px, the workspace monogram at 8px. Borders are 1px; the only 1.5px stroke is the step-number ring. Icons are Lucide outlines at a 1.75 stroke, 14 to 18px, inheriting `currentColor`.

## Components

### Shell and sidebar
- **Sidebar:** `sunken` panel with a right `line`. Workspace monogram (teal fill, white initials) and name at top; four nav links with icons; a full-width primary "New campaign" button, theme toggle and collapse toggle at the foot.
- **Nav states:** rest `text-secondary`; hover `hover` wash; current page (`aria-current=page`) becomes a white chip with the hairline shadow and a teal icon. Counts sit right in meta tone. Collapsed shows icons only, with the label as a tooltip.
- **Top bar:** breadcrumbs (workspace, section, record) with chevrons; the last crumb is bold `text`. A warn-toned mock banner sits under it when the LLM or provider is mocked.

### Buttons
- **Shape:** 6px radius, 34px tall, 14px medium label, optional 16px leading icon at a 6px gap.
- **Primary:** teal fill, white text; hover darker fill. One primary per region.
- **Secondary:** surface, `line-strong` border, hairline shadow; hover `hover`.
- **Ghost:** no fill, `text-secondary`; hover wash.
- **Danger:** `err` fill, white text, used only in confirm modals and the bulk toolbar.
- **Icon button:** 32px square ghost (36px in mobile table rows); the danger variant washes `err-bg` on hover.
- **Disabled:** 50% opacity, not-allowed cursor (icon buttons 35%).

### Inputs / Fields
- **Style:** 36px (32px small), `surface`, `line-strong` border, 6px radius. Hover darkens the border to `text-tertiary`.
- **Focus:** border turns teal plus a 3px `iznik-teal-ring` halo; no outline.
- **Error:** `aria-invalid` sets an `err` border; the field shows an alert icon and message in `err`, linked by `aria-describedby`. A counter in the label row turns `err` 600 when over.
- **Select:** native with a drawn chevron. **Switch:** 32x18 track, `switch-off` to teal, 14px white knob. **Segmented control:** sunken track, pressed option lifts to a white chip.

### Cards / Containers
- **Corner Style:** 10px. **Background:** `surface`. **Border:** 1px `line`. **Shadow:** hairline.
- **Structure:** header (15px title, meta subtitle, right-side actions), 16px body, optional `raised` footer with a top line.

### Table (campaigns)
A card with a toolbar (filter tabs with counts, search at right). Header row on `raised` in meta tone; 12px cells with line dividers; rows wash `row-hover` on hover and teal wash when open in the drawer. Status badge, channel icons, a 96px progress minibar in teal, and right-aligned ghost icon actions. Selecting rows swaps in a teal-wash bulk toolbar. Below 900px rows become two-line cards with actions on the right.

### Chips and badges
- **Badge:** 22px pill, 12.5px medium, tone pair from the status map, optional 6px dot; the sending badge's dot pulses.
- **Filter tab:** 32px ghost; active is teal wash with teal ink.
- **Rule chip (audience):** a condition reads as a sentence on a sunken pill; clicking opens its controls in place, and a dashed pill adds a condition. **Toggle chip** (`.tog`): 28px bordered; pressed is teal wash, teal border, teal ink.
- **Detail chip** (`.chip`): 6px sunken tag with a bold key, used in drawers.

### Drawer
Right-hand 480px panel (full width on phones) over a scrim, with pop shadow. Header holds a meta line (status badge and mono number) above a 17px title and a close button; scrolling body with 24px gaps; `raised` footer with actions, destructive last and pushed right. Slides in 240ms.

### Modal
460px max, 10px radius, pop shadow. A 36px icon tile (neutral, danger or accent tone) beside the 16px title; body indented to the title; `raised` footer with actions right-aligned, Cancel first and autofocused on destructive confirms. Both dialogs trap Tab, close on Escape, and return focus to the opener.

### Toast with undo
A fixed dark slab (`toast-ground`) in both themes, bottom right (above the mobile bar on phones), 380px max. Tone shows only in the icon colour. One optional action button (e.g. "Undo") and a dismiss button; a 2px teal countdown bar drains along the bottom for the toast's lifetime (5s default). The region is `aria-live=polite`.

### Skeleton, empty and error states
- **Skeleton:** shimmering `skel-a`/`skel-b` bars; the table variant mirrors the real column grid (name, pill, three cells) and drops to two columns on phones.
- **Empty:** centred 44px sunken icon tile, 15px title, meta body (420px max), and up to two actions (primary first).
- **Error:** the same block with an `err` tile and `role=alert`, the server message as body, and a "Try again" secondary button.

### Step bar (composer)
A card-like strip of four steps (Brief, Audience, Drafts, Approve). Only the current step is on screen; each button opens its step, and the steps after Brief stay disabled until the campaign exists. Number in a 24px ring; current step gets teal wash, teal ring and teal number; finished steps get a filled teal disc with a check. Hints hide at 900px.

### Composer summary
A sticky card beside every step, there before the campaign exists (values show `—`). It lists people, per-channel counts, SMS parts, languages, A/B element and send time as label/value rows, then a status line that always says why approval is blocked, and full-width actions: "Continue to <next step>" on Brief, Audience and Drafts, the Approve button on Approve. Send now or Schedule (Istanbul time) lives in the Approve step's "When to send" card. Approving is two-step: the first click arms the card (a 2px teal ring) and shows a teal-wash recap of who receives what; the second click confirms; Back or Escape disarms.

### Previews
A dark phone frame (fixed device colours in both themes) with the SMS as a left bubble, then a mail window with a sunken title bar, subject and body. The live view adds a lock-screen notification phone and an inbox list where new rows wash teal. Channel editors use the shared field: a 13px/600 label with the count right-aligned on the same line, the standard `.input` textarea (teal focus ring), and under SMS and subject a 4px ruler that fills teal, turns `warn` past one billed part and `err` past the limit, with surface-coloured ticks where a Turkish SMS spills into its next part. Errors are `.field-e` lines with an alert icon.

### Audience builder
Conditions are rows (`.cond`): a 110px key (City, Age, Language, Activity), the controls, and a 32px danger icon button to remove the row; rows are joined by an `AND` divider. A "Send by" row of SMS/Email toggles sits above them. Cities are `.tog` toggles (one city is sent as `eq`, more as `in`); age is a select and number inputs; language a segmented control; activity two selects and a days input kept together on one line. A problem the server would refuse shows as `.cond-err` under its row and disables "Update audience". An add row offers City, Age, Language (one each) and Activity. Beside it, a Reach card (big number, per-channel consent bars) and a "Who they are" card listing the first six matches with a check or cross per channel.

### Focus, motion and theme
- **Focus:** a global `:focus-visible` rule draws a 2px `iznik-teal` outline at a 2px offset with a 4px corner. Text inputs and selects replace it with the teal border and 3px ring. Sections the composer scrolls to take programmatic focus (`tabindex=-1`) without a ring.
- **Motion:** colour and border transitions run 120ms; switch 150ms; view change 140ms (fade plus a 4px rise); modal 160ms fade with a 180ms rise-and-scale from 98%; toast 220ms; drawer 240ms slide; live feed rows 300ms drop-in with `move` reflow; sidebar collapse 200ms and mobile slide 220ms. Entrances use `cubic-bezier(.2,.8,.2,1)`. The skeleton shimmers on a 1.4s linear loop and the sending dot pulses on 1.4s.
- **Reduced motion:** under `prefers-reduced-motion: reduce` every animation and transition collapses to 0.001ms with one iteration, the skeleton shimmer stops, and smooth scrolling is off.
- **Theme:** `<html data-theme="light|dark">` selects the palette; dark values live in `:root[data-theme=dark]` with `color-scheme:dark`. An inline script in `index.html` sets the attribute before first paint from `localStorage['scc-theme']`, falling back to `prefers-color-scheme`. `lib/theme.js` reads the same key and the sidebar toggle writes it; blocked storage falls back silently to the system theme.

## Do's and Don'ts

### Do:
- **Do** use `iznik-teal-fill` for filled actions and `iznik-teal` for strokes, focus and progress, swapping both through the dark palette.
- **Do** pair every status or selected text colour with its own wash (`ok`/`ok-bg`, `iznik-teal-ink`/`iznik-teal-weak`).
- **Do** give every focusable element the 2px teal outline at 2px offset; inputs use the teal border plus the 3px ring instead.
- **Do** set literal values (ids, counters, variant keys) in Fragment Mono 12.5px and everything else in Albert Sans with tabular figures.
- **Do** build new screens from page header, cards, the 4px spacing scale and the two radii (6px, 10px).
- **Do** keep loading, empty and error states for every list: skeleton in the real column shape, an empty block with a next action, an error block with Try again.
- **Do** keep motion to 120 to 300ms with `cubic-bezier(.2,.8,.2,1)` for entrances, and let the global reduced-motion rule flatten it.

### Don't:
- **Don't** introduce a second accent hue, gradients, or tinted card backgrounds.
- **Don't** put the pop shadow on anything that is not an overlay.
- **Don't** use uppercase tracked labels above headings, or mono for prose.
- **Don't** hard-code colours in components; add a token with light and dark values.
- **Don't** use status tones as series or brand colours.
- **Don't** use Insider One's name, logo or marks anywhere in the UI.

### Where the build breaks these rules
These are defects the shipped code carries today. They are recorded so nobody copies them; they are not part of the system.
- **Three selection idioms.** Campaign filters use teal-wash tabs, the composer's variant and language tabs use a teal underline (`.tabs-u`), and Settings uses the segmented control. Pick by context; do not add a fourth.
- **The toast countdown vanishes under reduced motion.** The `.toast-bar` override's `!important` shorthand resets its duration to zero and outranks the inline duration, so the bar drains at once instead of staying as a timer.
- **Hard-coded values outside tokens:** the dark toast palette, and the phone preview's device colours (intentional, as they depict a device). Several views carry inline styles, including a ghost delete button coloured by `style="color: var(--err)"` instead of a class.
- **Leftovers:** `ThroughputChart.vue` (shown on the live send page while a campaign sends) still uses old aliases and a green series colour; `--r3` and `--accent-h` are defined but unused; `.verdict` is defined globally and again, differently, in `ABPanel.vue`.

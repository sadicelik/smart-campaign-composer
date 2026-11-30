---
name: Smart Campaign Composer
description: A send desk where a marketer fills in a registered-post slip for an AI-drafted campaign and franks it once.
colors:
  paper: "#efebe4"
  cream-2: "#e6e0d6"
  panel: "#ffffff"
  field: "#fafafa"
  ink: "#261a28"
  ink-hover: "#3d2c40"
  muted: "#6b5f6c"
  line: "#d9d1c5"
  action: "#d4381d"
  action-hover: "#b92f17"
  aqua: "#4edcce"
  aqua-wash: "#d7f5f1"
  ok: "#0b6b63"
  warn: "#7a4b05"
  warn-bg: "#f7e7b4"
  error: "#b42a14"
  error-bg: "#fbe3dc"
typography:
  display:
    fontFamily: "Red Hat Display, system-ui, sans-serif"
    fontSize: "80px"
    fontWeight: 800
    lineHeight: 0.9
    letterSpacing: "-0.04em"
    fontFeature: "tnum"
  figure:
    fontFamily: "Red Hat Display, system-ui, sans-serif"
    fontSize: "40px"
    fontWeight: 800
    lineHeight: 0.9
    letterSpacing: "-0.04em"
    fontFeature: "tnum"
  headline:
    fontFamily: "Red Hat Display, system-ui, sans-serif"
    fontSize: "32px"
    fontWeight: 800
    lineHeight: 1.1
    letterSpacing: "-0.02em"
  title:
    fontFamily: "Red Hat Display, system-ui, sans-serif"
    fontSize: "22px"
    fontWeight: 700
    lineHeight: 1.25
    letterSpacing: "-0.02em"
  body:
    fontFamily: "Figtree, system-ui, sans-serif"
    fontSize: "16px"
    fontWeight: 400
    lineHeight: 1.5
  button:
    fontFamily: "Figtree, system-ui, sans-serif"
    fontSize: "15px"
    fontWeight: 700
    lineHeight: 1
  label:
    fontFamily: "Red Hat Mono, ui-monospace, monospace"
    fontSize: "12px"
    fontWeight: 500
    lineHeight: 1.3
    letterSpacing: "0.04em"
  code:
    fontFamily: "Red Hat Mono, ui-monospace, monospace"
    fontSize: "13px"
    fontWeight: 500
    fontFeature: "tnum"
rounded:
  field: "6px"
  sheet: "14px"
  phone: "36px"
  pill: "999px"
spacing:
  xs: "4px"
  sm: "8px"
  md: "12px"
  lg: "16px"
  xl: "24px"
  2xl: "32px"
components:
  button-primary:
    backgroundColor: "{colors.ink}"
    textColor: "{colors.panel}"
    typography: "{typography.button}"
    rounded: "{rounded.pill}"
    padding: "11px 18px"
  button-primary-hover:
    backgroundColor: "{colors.ink-hover}"
  button-live:
    backgroundColor: "{colors.action}"
    textColor: "{colors.panel}"
    typography: "{typography.button}"
    rounded: "{rounded.pill}"
    padding: "14px 24px"
  button-live-hover:
    backgroundColor: "{colors.action-hover}"
  button-live-disabled:
    backgroundColor: "transparent"
    textColor: "{colors.muted}"
  button-secondary:
    backgroundColor: "transparent"
    textColor: "{colors.ink}"
    rounded: "{rounded.pill}"
    padding: "11px 18px"
  button-secondary-hover:
    backgroundColor: "{colors.ink}"
    textColor: "{colors.paper}"
  nav-link:
    textColor: "{colors.ink}"
    rounded: "{rounded.pill}"
    padding: "9px 16px"
  nav-link-hover:
    backgroundColor: "{colors.cream-2}"
  nav-link-current:
    backgroundColor: "{colors.ink}"
    textColor: "{colors.paper}"
  step-current:
    backgroundColor: "{colors.ink}"
    textColor: "{colors.paper}"
    rounded: "{rounded.pill}"
    padding: "8px 14px"
  step-done:
    backgroundColor: "{colors.aqua-wash}"
    textColor: "{colors.ink}"
    rounded: "{rounded.pill}"
    padding: "8px 14px"
  status-pill-sending:
    backgroundColor: "{colors.aqua}"
    textColor: "{colors.ink}"
    rounded: "{rounded.pill}"
    padding: "3px 12px"
  status-pill-done:
    backgroundColor: "{colors.ink}"
    textColor: "{colors.paper}"
    rounded: "{rounded.pill}"
    padding: "3px 12px"
  status-pill-scheduled:
    backgroundColor: "{colors.warn-bg}"
    textColor: "{colors.ink}"
    rounded: "{rounded.pill}"
    padding: "3px 12px"
  status-pill-approved:
    backgroundColor: "{colors.cream-2}"
    textColor: "{colors.ink}"
    rounded: "{rounded.pill}"
    padding: "3px 12px"
  rule-chip:
    backgroundColor: "{colors.panel}"
    textColor: "{colors.ink}"
    rounded: "{rounded.pill}"
    padding: "0 4px 0 14px"
  sheet:
    backgroundColor: "{colors.panel}"
    rounded: "{rounded.sheet}"
    padding: "20px 24px"
  recessed-panel:
    backgroundColor: "{colors.cream-2}"
    rounded: "{rounded.sheet}"
    padding: "20px"
  field:
    backgroundColor: "{colors.field}"
    textColor: "{colors.ink}"
    rounded: "{rounded.field}"
    padding: "12px 14px"
  send-slip:
    backgroundColor: "{colors.panel}"
    rounded: "{rounded.sheet}"
    padding: "14px 24px"
  postmark:
    textColor: "{colors.ink}"
    size: "112px"
---

# Design System: Smart Campaign Composer

## Overview

**Creative North Star: "Registered Post"**

A campaign is a registered consignment. The composer is a counter where the marketer fills in a send slip: who it goes to, what it says, what it costs. Approving franks the slip with a round ink postmark. The campaign list and the dashboard read as the post office's tracking register: ruled rows, tabular figures, mono codes.

The ground is warm cream paper, the writing is a deep aubergine ink, and the voice is Insider-aligned (palette and faces pinned from `docs/mockups/theme.css`; never the Insider logo or name). Each screen leads with one white sheet; everything else sits directly on the cream. Depth comes from ink rules and tone, never from floating shadows. Coral appears only where the marketer can act right now, so the eye always finds the next commitment.

Density is that of a working desk: poster-scale figures where a number decides (the audience count, the sent count), and compact mono labels and codes everywhere else.

**Key Characteristics:**
- Cream ground, ink text, one white sheet per screen.
- Coral is reserved for the one live action; aqua is a fill with ink on top.
- Red Hat Display for headings and deciding figures, Figtree for reading, Red Hat Mono for slip labels, codes and table heads.
- Everything interactive is a pill; sheets have 14px corners; fields have 6px.
- Flat: depth is drawn with inset ink rules, a dotted perforation and punched notches.
- One round, rotated ink postmark marks a franked or delivered consignment.

## Colors

A warm paper-and-ink palette with one hot signal (coral) and one cool fill (aqua).

### Primary
- **Live Coral** (`action`): the one action that can run now on a screen: Create campaign on a fresh composer, Approve on the slip's stub, New campaign on the register. White text on it. Darkens to **Pressed Coral** (`action-hover`) on hover.

### Secondary
- **Signal Aqua** (`aqua`): fills only, always with ink on top or beside it: the email consent track, the Sending status pill, the sent portion of register and list progress bars, and text selection.
- **Aqua Wash** (`aqua-wash`): completed steps in the step bar and the SMS preview bubble.

### Neutral
- **Cream Paper** (`paper`): the ground of every screen, and the colour the postmark's inner ring and the slip's notches are cut from.
- **Cream Recess** (`cream-2`): recessed surfaces: the preview stage, progress tracks, the approved pill, nav hover, the selected list row.
- **Sheet White** (`panel`): the one sheet a screen leads with, the send slip, rule chips, tables.
- **Field White** (`field`): text fields and the phone screen; row hover in the register.
- **Aubergine Ink** (`ink`): all text, primary buttons, the current nav item and step, slip rules, the postmark, focus rings. **Ink Lift** (`ink-hover`) is its hover.
- **Faded Ink** (`muted`): secondary text, mono labels, table heads, the disabled live action's text.
- **Hairline** (`line`): 1px table rules, field borders, the dashed Add-condition outline, the disabled live action's outline.

### Status
- **Ledger Green** (`ok`): "good" as text, where aqua would fail contrast (the drafting indicator, the email figure in the throughput caption).
- **Amber** (`warn` on `warn-bg`): notices, the mock banner, the Scheduled pill, the SMS ruler past one billed part.
- **Brick** (`error` on `error-bg`): errors, the over-limit ruler, failed bar segments, the bulk-delete bar and danger buttons.

### Named Rules
**The One Live Action Rule.** Coral marks only an action that can run now, and a screen has at most one. When that action cannot run, it drops to a transparent pill with a 1.5px hairline outline and faded-ink text; it never stays coral while disabled. The brand mark's half-coral disc is the only other coral in the build.

**The Ink-On-Aqua Rule.** Aqua is a fill, never text or a hairline. Whatever sits on it is ink (9.9:1). Where "good" must be read as text, use Ledger Green.

## Typography

**Display Font:** Red Hat Display (with system-ui), weights 500-800, self-hosted.
**Body Font:** Figtree (with system-ui), weights 400-700, self-hosted.
**Label/Mono Font:** Red Hat Mono (with ui-monospace), weights 400-500, self-hosted.

**Character:** A tight, heavy display face for the facts that decide, a friendly open sans for reading, and a mono that makes every label and number look stamped onto a form.

### Hierarchy
- **Display** (800, 80px, 0.9, -0.04em, tabular): the audience count on the composer; the one number the step turns on.
- **Figure** (800, 40px on the slip, 44px in the register, 0.9-1, -0.04em, tabular): the slip's cost columns and the delivery register's sent counts. Drops to 24px / 32px on phones.
- **Headline** (800, 32px, 1.1, -0.02em): one h1 per screen. 28px on phones for the brief.
- **Title** (700, 22px, 1.25): section heads (Drafts, Delivery register, What was sent) and the A/B verdict.
- **Body** (400, 16px, 1.5): reading text; guidance capped near 60ch.
- **Button** (Figtree 700, 15px, 1; 16px on the live action).
- **Label** (Red Hat Mono 500, 12px, 0.04em, uppercase): slip column labels, table heads, consent-track labels, phone captions.
- **Code** (Red Hat Mono 500, 13-15px, tabular): consignment numbers, dates, ids, character counters, percentages.

### Named Rules
**The Tabular Figures Rule.** Every number a marketer compares (counts, ids, dates, percentages, counters) is set with tabular numerals, in Red Hat Display when it decides and Red Hat Mono when it records.

## Layout

The composer is a three-column grid inside 1440px (brief and audience, drafts, preview) with the step bar spanning the top and the send slip spanning the bottom, 32px gaps and 24px / 32px page padding. A fresh composer shows only two columns. Under 1200px the preview drops below the drafts; under 860px everything stacks to one column with 16px padding. The preview column is sticky and its height stops above the sticky slip.

The list and the dashboard sit in a 1120px column with 24px vertical rhythm. The top bar is a 64px row: brand left, pill nav right, wrapping on phones.

Spacing steps observed: 4, 8, 12, 16, 24, 32px, with 6, 10, 14, 18 and 20px for component internals.

## Elevation & Depth

Flat. No surface casts a shadow (`--shadow-card: none`). Depth is drawn in two ways: tone (white sheet on cream paper, cream recess under the preview) and ink rules (inset `box-shadow` strokes that read as printed lines, not lift).

### Shadow Vocabulary
- **Slip rule** (`box-shadow: inset 0 0 0 1.5px var(--ink)`): the send slip and an open rule chip.
- **Armed rule** (`box-shadow: inset 0 0 0 3px var(--ink)`): the slip while Approve is waiting for its confirm.
- **Outline pill** (`box-shadow: inset 0 0 0 1.5px var(--ink)`): the secondary button; in hairline (`--line`) for the disabled live action and the draft pill; in brick for danger buttons.
- **Postmark rings** (`border: 2px solid ink; box-shadow: inset 0 0 0 5px var(--paper), inset 0 0 0 6.5px var(--ink)`): the double ring.

### Named Rules
**The Ruled-Not-Raised Rule.** A surface that needs emphasis gets a thicker ink rule, never a drop shadow.

## Shapes

Three corner families: full pills (999px) for everything you press or read as a token (buttons, nav, steps, status pills, rule chips, tracks, the mock banner, the bulk bar); 14px sheets for containers (the sheet, the slip, the preview stage, notices, the inbox proof); 6px for text fields. Circles are reserved for the postmark, the brand mark, the slip's punched notches and the round remove button. The phone frame is 36px outside, 27px inside.

## Components

### Buttons
Pills, heavy labels, no shadow.
- **Shape:** full pill (999px).
- **Primary:** ink fill, white text, 11px / 18px padding. Hover lifts to Ink Lift; active nudges down 1px.
- **Live action:** coral fill, white text, 14px / 24px, 16px label. Disabled: transparent with a hairline outline and faded text (see The One Live Action Rule).
- **Secondary:** transparent with a 1.5px ink outline; hover inverts to ink with cream text.
- **Link:** underlined ink text, 3px offset, no pill.
- **Danger (register bulk delete):** white with a brick outline; armed it fills brick with white text.
- **Disabled (others):** 40% opacity, not-allowed cursor.

### Navigation
Pill links in Figtree 600 15px. Hover fills Cream Recess; the current page fills ink with cream text. The brand is Red Hat Display 800 19px beside a 22px disc, half coral and half ink.

### Step Bar
A row of four pills, not clickable. Upcoming steps are faded text with no fill; done steps are Aqua Wash with ink text and a small drawn tick; the current step is ink with cream text, because ink means "act here".

### Status Pills
Figtree 700 13px, 3px / 12px, full pill. Draft: hairline outline, faded text. Approved: Cream Recess. Scheduled: amber wash. Sending: aqua with ink, the one live state. Done: ink with cream text.

### Rule Chips
Each audience condition reads as a sentence on a white pill (Figtree 600 15px), with a 36px round remove button that turns brick on hover. Clicking the sentence opens it in place: the chip widens to a full row, takes 14px corners and a 1.5px ink rule, and shows small 6px-corner fields. "+ Add condition" is a dashed-hairline pill select.

### Inputs / Fields
- **Style:** Field White, 1px hairline border, 6px corners, 12px / 14px padding.
- **Focus:** the border turns ink; no glow.
- **Error:** the border turns brick, and the counter turns brick at 600.
- A 6px pill ruler under each SMS field fills ink, turns amber past one billed part, brick when over.

### The Sheet
The one white surface a screen leads with: the Drafts column on the composer, the register on the list, the delivery register on the dashboard. White, 14px corners, 20px / 24px padding, no border, no shadow. Sections around it are panes on the cream, separated by a 1px hairline and 24px.

### Send Slip (signature)
A sticky white slip across the bottom of the composer, ruled in 1.5px ink, holding a row of labelled columns: mono uppercase labels over Red Hat Display figures (To, SMS, Email) and mono codes (Consignment No., Languages). Its stub on the right is torn off by a 2px dotted ink perforation, with two 20px half-circle notches punched out of the top and bottom edges in Cream Paper. The stub holds the send-time choice and the coral Approve. When Approve asks for confirmation the slip's rule thickens to 3px and the postmark lands over the stub. On phones the stub moves below the slip, the perforation turns horizontal, the notches go, and only the counts that cost money stay.

### Postmark (signature)
One round dated stamp, 112px, rotated -12deg: a 2px ink ring, a cream gap and a 1.5px inner ring. Inside: "İSTANBUL" in mono 9.5px with 0.12em tracking, the date in Red Hat Display 800 13px, then the consignment number (or "DELIVERED" once finished). It appears only where a consignment is franked (the armed slip) or has been franked (the dashboard header).

**Frank motion:** on the armed slip it lands in 220ms with `cubic-bezier(0.16, 1, 0.3, 1)`, from -4deg, 1.35x and transparent to -12deg, 1x and opaque. Under `prefers-reduced-motion: reduce` it appears with no animation.

### Register Tables
The campaign list and the dashboard are ruled registers. Heads are mono 12px uppercase in faded ink; rows are split by 1px hairlines; ids, dates and progress are mono with tabular figures. In the list the brief is the row's name, one bold ink line ellipsised; a 96px aqua progress bar sits under the count; picked rows wash Cream Recess. The delivery register is a sheet with one row per channel: the channel in Red Hat Display 700 17px, the sent count at 44px, a 10px pill bar (aqua sent, brick failed), and columns only for states that happened. On phones list rows restack into a two-line grid and the register folds extra columns into one mono line.

### Focus
Every focusable element shows a 2px solid ink outline at a 3px offset. Text fields replace the outline with an ink border.

### Motion
Motion is minimal: the postmark's 220ms frank, and the SMS ruler's 150ms width transition. Both are removed under reduced motion. Buttons press down 1px on active.

## Do's and Don'ts

### Do:
- **Do** give each screen exactly one white sheet and leave everything else on Cream Paper.
- **Do** keep coral for the one action that can run now, and drop it to a hairline outline when that action is disabled.
- **Do** put ink on top of aqua, and use Ledger Green when "good" must be read as text.
- **Do** set every compared number in tabular figures: Red Hat Display 800 when it decides, Red Hat Mono when it records.
- **Do** use mono uppercase 12px labels only as form and column labels (slip columns, table heads, consent tracks).
- **Do** draw emphasis with inset ink rules (1.5px, 3px when armed), never with lift.
- **Do** keep the postmark to franked or delivered consignments, and keep its frank to 220ms with none under reduced motion.

### Don't:
- **Don't** use coral for decoration, headings, links, charts or a second button on the same screen.
- **Don't** use aqua as text, as a hairline or as a thin chart stroke on white (1.7:1).
- **Don't** add drop shadows or floating cards; the system is flat.
- **Don't** use the Insider logo or name; the palette and faces are the only borrowed identity.
- **Don't** put a mono label above a heading as a kicker; labels name fields and columns only.
- **Don't** add a second postmark-like stamp or seal to any other surface.

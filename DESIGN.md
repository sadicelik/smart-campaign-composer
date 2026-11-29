---
name: Smart Campaign Composer
description: A calm send desk where a marketer proofs an AI-drafted campaign and approves it once.
colors:
  deep-indigo: "#1e2340"
  verdigris: "#0b7f73"
  cool-paper: "#fafbfd"
  panel-white: "#ffffff"
  slate-muted: "#5d6380"
  hairline: "#dfe2ec"
  caution-amber: "#8a5607"
  caution-wash: "#fdf3e1"
  alert-red: "#b93a32"
  alert-wash: "#fbeceb"
  sms-bubble: "#e9f4f2"
typography:
  display:
    fontFamily: "IBM Plex Sans, system-ui, -apple-system, Segoe UI, sans-serif"
    fontSize: "28px"
    fontWeight: 600
    lineHeight: 1.5
    fontFeature: "tnum"
  headline:
    fontFamily: "IBM Plex Sans, system-ui, -apple-system, Segoe UI, sans-serif"
    fontSize: "20px"
    fontWeight: 600
    lineHeight: 1.5
  title:
    fontFamily: "IBM Plex Sans, system-ui, -apple-system, Segoe UI, sans-serif"
    fontSize: "16px"
    fontWeight: 600
    lineHeight: 1.5
  body:
    fontFamily: "IBM Plex Sans, system-ui, -apple-system, Segoe UI, sans-serif"
    fontSize: "16px"
    fontWeight: 400
    lineHeight: 1.5
  label:
    fontFamily: "IBM Plex Sans, system-ui, -apple-system, Segoe UI, sans-serif"
    fontSize: "14px"
    fontWeight: 400
    lineHeight: 1.5
  caption:
    fontFamily: "IBM Plex Sans, system-ui, -apple-system, Segoe UI, sans-serif"
    fontSize: "13px"
    fontWeight: 400
    lineHeight: 1.5
    fontFeature: "tnum"
rounded:
  sm: "4px"
  md: "6px"
  lg: "8px"
  bubble: "16px 16px 16px 4px"
spacing:
  xs: "4px"
  sm: "8px"
  md: "12px"
  lg: "16px"
  xl: "24px"
  2xl: "32px"
components:
  button-primary:
    backgroundColor: "{colors.deep-indigo}"
    textColor: "{colors.panel-white}"
    typography: "{typography.title}"
    rounded: "{rounded.md}"
    padding: "9px 16px"
  button-secondary:
    backgroundColor: "{colors.panel-white}"
    textColor: "{colors.deep-indigo}"
    typography: "{typography.title}"
    rounded: "{rounded.md}"
    padding: "9px 16px"
  button-link:
    textColor: "{colors.deep-indigo}"
    typography: "{typography.body}"
    padding: "0"
  tab:
    textColor: "{colors.slate-muted}"
    typography: "{typography.body}"
    padding: "8px 12px"
  tab-active:
    textColor: "{colors.deep-indigo}"
    typography: "{typography.title}"
    padding: "8px 12px"
  textarea:
    backgroundColor: "{colors.panel-white}"
    textColor: "{colors.deep-indigo}"
    typography: "{typography.body}"
    rounded: "{rounded.md}"
    padding: "10px 12px"
  textarea-sms:
    backgroundColor: "{colors.sms-bubble}"
    textColor: "{colors.deep-indigo}"
    typography: "{typography.body}"
    rounded: "{rounded.bubble}"
    padding: "10px 12px"
  rule-chip:
    backgroundColor: "{colors.panel-white}"
    textColor: "{colors.deep-indigo}"
    rounded: "{rounded.sm}"
    padding: "6px 8px 6px 12px"
  panel:
    backgroundColor: "{colors.panel-white}"
    rounded: "{rounded.lg}"
    padding: "16px 18px"
  notice-caution:
    backgroundColor: "{colors.caution-wash}"
    textColor: "{colors.deep-indigo}"
    rounded: "{rounded.md}"
    padding: "12px 14px"
  notice-error:
    backgroundColor: "{colors.alert-wash}"
    textColor: "{colors.alert-red}"
    rounded: "{rounded.md}"
    padding: "12px 14px"
  progress-bar:
    backgroundColor: "{colors.hairline}"
    height: "10px"
---

# Design System: Smart Campaign Composer

## Overview

**Creative North Star: "The Send Desk"**

The interface is an editor's desk: the place where a campaign gets checked before it goes out. The marketer reads each line the model wrote, sees how many people it will reach and why, fixes what is wrong, and makes one deliberate approve. Everything on the desk serves that last decision, so surfaces stay quiet and the copy, the counts and the guardrails are what the eye lands on.

The mood is **calm, exact and accountable**:

- **Calm:** cool paper, one dark ink, no shadows, no motion beyond a limit ruler filling up.
- **Exact:** numbers are tabular and limits are counted live. Errors name the field and the reason.
- **Accountable:** consent counts, simulated data and mock mode are stated where the marketer acts, never tucked away.

Density is moderate. It is a working tool with room to read the copy, not a dashboard packed edge to edge.

**Key Characteristics:**

- Flat, with borders: white panels and hairline rules on cool paper. There are no drop shadows.
- One voice of ink (Deep Indigo), with Verdigris as the "go" and progress signal.
- A single typeface (IBM Plex Sans) in two weights. Hierarchy comes from size and weight, not from color.
- SMS copy is shaped like a message bubble. Email copy reads as a plain mail body.
- Status colors (amber, red) appear only as text on a pale wash, never as solid blocks.

## Colors

A restrained cool palette: one dark ink for authority, one teal signal, and paired text-and-wash colors for caution and error.

### Primary

- **Deep Indigo** (`deep-indigo`): the ink of the whole system. It is used for body text, headings, primary buttons (white text on indigo), the active tab underline and the SMS line in the throughput chart. Authority comes from this single dark color, not from saturation.

### Secondary

- **Verdigris** (`verdigris`): the "it's working" signal. It is used for the keyboard focus ring (3px outline), the sent share of progress bars, the character-limit ruler, the "writing…" status and the email line in the throughput chart.

### Neutral

- **Cool Paper** (`cool-paper`): the page background behind everything.
- **Panel White** (`panel-white`): every raised surface. That covers the top bar, cards, channel panels, tables, text areas, the sticky approve bar and chart frames.
- **Slate Muted** (`slate-muted`): secondary text such as table headers, counters, figure captions, inactive tabs and helper notes.
- **Hairline** (`hairline`): 1px borders and dividers, and the empty track of progress bars and rulers.
- **SMS Bubble** (`sms-bubble`): a soft teal tint that fills the SMS editor and preview, so SMS copy reads as a message on a phone.

### Status

- **Caution Amber** on **Caution Wash** (`caution-amber`, `caution-wash`): the mock-mode banner, retrying counts and notices that need attention but block nothing.
- **Alert Red** on **Alert Wash** (`alert-red`, `alert-wash`): validation errors, an over-limit counter, failed counts, the rate cap line on the chart, and blocking notices.

### Named Rules

**The One Ink Rule.** Deep Indigo is the only color for text and primary actions. No second brand color carries a button or a heading. The one exception is the armed send: once the approve is clicked and waits for its confirm, the button fills with Verdigris and the approve bar takes the SMS Bubble wash, so the moment of commitment looks different from everything else.

**The Wash-Not-Block Rule.** Status colors appear as text on their pale wash, or as a thin bar segment. Never fill a large area with solid amber or red.

## Typography

**Body Font:** IBM Plex Sans (with system-ui, -apple-system, Segoe UI, sans-serif), loaded from Google Fonts in weights 400 and 600.

**Character:** a sober grotesque with an engineered, slightly technical voice. It suits a tool that checks limits and counts, and its two weights keep the hierarchy plain.

### Hierarchy

- **Display** (600, 28px, tabular figures): headline numbers. That covers the recipient count, the sent / total figure on each channel and the dashboard campaign title.
- **Headline** (600, 20px): section headings in the composer, such as Audience and Drafts.
- **Title** (600, 16px): field labels, channel headings, the active tab and button text. The wordmark in the top bar is 18px.
- **Body** (400, 16px, line-height 1.5): briefs, copy editors and running text. Email copy is limited to 66ch, the brief to 72ch and SMS bubbles to 46ch.
- **Label** (400, 14px): metadata such as dashboard figures, tables, captions, the schedule time and the mock banner.
- **Caption** (400, 13px, tabular figures): character counters, field errors and preview inputs.

### Named Rules

**The Tabular Numbers Rule.** Every number that changes or is compared (counts, counters, progress, rates) uses `font-variant-numeric: tabular-nums`, so it doesn't jitter as it updates.

## Layout

- **Composer:** a two-column workspace, max 1280px wide and centered, with 32px gaps and 24px padding.
  - The columns are the brief and audience at 5fr (min 300px) and the drafts at 7fr (min 360px).
  - A full-width approve bar sits below them and stays at the bottom of the window (`position: sticky`).
  - Below 860px it becomes one column with 16px padding.
- **Dashboard:** a single column, max 1080px, with 18px gaps. Channel panels fill an auto-fit grid of columns at least 300px wide.
- **Campaigns list:** a single column, max 1080px, with one full-width table.
- **Spacing rhythm:** 4 / 8 / 12 / 16 / 24 / 32px. Columns stack with 14px gaps, and the drafts list uses 18px.

## Elevation & Depth

The system is fully flat: there is no `box-shadow` anywhere. Depth comes from tone and line. White panels sit on Cool Paper and are outlined with a 1px Hairline border. The sticky approve bar uses the same treatment, so it reads as part of the desk rather than a floating layer.

### Named Rules

**The Paper-and-Line Rule.** A surface is raised by being white with a hairline border, never by a shadow. If something needs more emphasis, give it more space or a heavier weight, not elevation.

## Shapes

Corners are gently rounded and grow with the size of the element: 4px for small inputs and rule chips, 6px for buttons, text areas, notices and chart frames, and 8px for panels and the approve bar. The one shape with character is the **SMS bubble**: 16px corners with a 4px bottom-left "tail", used for the SMS editor and preview. Progress bars and rulers are rounded pill tracks (10px and 4px tall).

## Components

### Buttons

- **Shape:** gently rounded (6px), with 9px × 16px padding and 600-weight text.
- **Primary:** white text on Deep Indigo with an indigo border. It is used for the main action on each step, for example Create campaign or Send A/B test.
- **Secondary:** Deep Indigo text on white with the same indigo border.
- **Link:** underlined indigo text with no padding or background. It is used for inline actions such as "Use the sample brief".
- **Disabled:** 45% opacity with a not-allowed cursor.
- **Armed send:** approving takes two clicks. After the first, the button reads "Confirm: send N messages" and fills with Verdigris, and the approve bar turns SMS Bubble with a Verdigris border. A second click within 400 ms of the first is ignored. After 8 s the confirm disarms and the status line says so.
- **Focus:** a 3px Verdigris outline with a 2px offset, applied to every focusable element.

### Tabs

- **Style:** plain text on a hairline baseline. Inactive tabs are Slate Muted. The active tab is Deep Indigo, 600 weight, with a 2px indigo underline.
- **Use:** language tabs and the A/B tabs. The A/B tabs read `A · control` and `B · tests <element>`.

### Inputs / Fields

- **Text area:** a white fill, 1px Hairline border, 6px corners and 10px × 12px padding. Long fields such as the brief and email body resize vertically.
- **SMS text area:** filled with SMS Bubble and shaped like a bubble.
- **Proof bubble:** once drafts are ready, each SMS editor is followed by the rendered message as a sample recipient receives it ("Ayşe from İstanbul receives"), in a read-only SMS bubble with a muted 13px caption.
- **Email proof:** the email body editor is followed by the rendered email in the same way: a Panel White card with a Hairline border, 6px corners and 12px × 14px padding, the subject in 600 weight above the body (`pre-wrap`, 66ch max).
- **Sample person:** one compact row under the language tabs, "Preview as [Ayşe] from [İstanbul]", in 14px muted text with small inline inputs. It drives both proofs.
- **Limit ruler:** a 4px track under each editor that fills with Verdigris. It turns Alert Red past the limit, next to a tabular "n/max · k SMS parts" counter. For SMS with Turkish letters (UCS-2), thin Panel White ticks mark where the next billed part starts (70 and 134 characters), and the fill turns Caution Amber once the SMS needs more than one part. It animates in 0.15s and stays still under `prefers-reduced-motion`.
- **Invalid:** the border turns Alert Red, and the errors list in red 13px text below the field.
- **Locked (B tab):** the text area dims to 60% opacity with a not-allowed cursor and a muted "· same as A" note.

### Rule Chips

- **Style:** a white chip with a 1px Hairline border on all sides and 4px corners. There is no one-sided accent bar. Each chip holds a condition with inline selects and inputs, plus a muted × that turns red on hover.
- **Use:** the editable audience rule in the composer.

### Cards / Panels

- **Corner style:** 8px.
- **Background:** Panel White on Cool Paper, with a 1px Hairline border.
- **Shadow strategy:** none (see Elevation & Depth).
- **Internal padding:** 16px × 18px for dashboard channel panels and 14px × 18px for the approve bar.

### Notices and Banner

- **Notice:** text on Caution Wash (amber) or Alert Wash (red), with 6px corners and 12px × 14px padding.
- **Mock banner:** a full-width strip under the top bar, amber text on Caution Wash at 14px, stating that the mock LLM is in use.

### Navigation

- **Top bar:** white, with a hairline bottom border and 14px × 24px padding. The wordmark is at the left (18px, 600) and two text links are at the right, 20px apart.
- **Current page:** marked with an underline offset by 4px and `aria-current="page"`. There is no pill and no fill.

### Progress and Data

- **Progress bar:** a 10px Hairline track whose segments are Verdigris for sent and Alert Red for failed.
- **Throughput chart:** a white SVG frame 160px tall, with a 2px line per channel (SMS in indigo, email in Verdigris) and a dashed red line at the rate cap.
- **Tables:** 14px text, a muted 600-weight header and hairline row rules, on white.

## Do's and Don'ts

### Do:

- **Do** use the CSS variables in `web/src/style.css` (`--ink`, `--ok`, `--line`, `--muted`, `--panel` for Panel White, and the others). Never hard-code their hex values.
- **Do** raise a surface with white and a 1px Hairline border, with 8px corners for panels and 6px for controls.
- **Do** show status as text on its wash: amber on `--warn-bg`, red on `--error-bg`.
- **Do** use tabular figures for every live or compared number.
- **Do** keep the 3px Verdigris focus outline on every focusable control.
- **Do** label simulated or mock data where it is shown. For example, the A/B panel says its clicks are simulated.

### Don't:

- **Don't** add drop shadows or floating layers. The system is flat.
- **Don't** introduce a second accent color for buttons or headings. Deep Indigo carries all actions.
- **Don't** fill large areas with solid status colors.
- **Don't** add motion beyond small state feedback, and always honor `prefers-reduced-motion`.
- **Don't** use Insider One's logo, colors or marks. The product identity stays neutral.

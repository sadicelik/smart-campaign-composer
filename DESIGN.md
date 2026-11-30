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
  ink-wash: "#e8eaf4"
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
  card: "10px"
  bubble: "16px 16px 16px 4px"
  full: "999px"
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
  rule-chip:
    backgroundColor: "{colors.ink-wash}"
    textColor: "{colors.deep-indigo}"
    rounded: "{rounded.full}"
    padding: "0 4px 0 12px"
  card:
    backgroundColor: "{colors.panel-white}"
    rounded: "{rounded.card}"
    padding: "16px 18px"
  step-done:
    backgroundColor: "{colors.sms-bubble}"
    textColor: "{colors.verdigris}"
    padding: "4px 12px"
  step-current:
    backgroundColor: "{colors.deep-indigo}"
    textColor: "{colors.panel-white}"
    padding: "4px 12px"
  status-pill-approved:
    backgroundColor: "{colors.ink-wash}"
    textColor: "{colors.deep-indigo}"
    padding: "2px 10px"
  status-pill-scheduled:
    backgroundColor: "{colors.caution-wash}"
    textColor: "{colors.caution-amber}"
    padding: "2px 10px"
  status-pill-sending:
    backgroundColor: "{colors.deep-indigo}"
    textColor: "{colors.panel-white}"
    padding: "2px 10px"
  status-pill-done:
    backgroundColor: "{colors.sms-bubble}"
    textColor: "{colors.verdigris}"
    padding: "2px 10px"
  preview-phone:
    backgroundColor: "{colors.deep-indigo}"
    width: "220px"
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

The desk is a guided workspace. A step bar says where the marketer is (Brief, Audience, Drafts, Approve). The composer is laid out as set up · write · see, and the third column is a **proof stand**: a phone and an inbox showing what the customer receives, filled in for a sample person, updating as the copy is written.

The mood is **calm, exact and accountable**:

- **Calm:** cool paper, one dark ink, soft card depth, no motion beyond a limit ruler filling up.
- **Exact:** numbers are tabular and limits are counted live. Errors name the field and the reason.
- **Accountable:** consent counts, simulated data and mock mode are stated where the marketer acts, never tucked away.

Density is moderate. It is a working tool with room to read the copy, not a dashboard packed edge to edge.

**Key Characteristics:**

- White cards with a hairline border and a soft, low shadow on cool paper. Only cards are raised, never controls.
- What the customer receives is always in view: the SMS on a phone, the email in an inbox.
- One voice of ink (Deep Indigo), with Verdigris as the "go" and progress signal.
- A single typeface (IBM Plex Sans) in two weights. Hierarchy comes from size and weight, not from color.
- SMS copy is shaped like a message bubble. Email copy reads as a plain mail body.
- Status colors (amber, red) appear only as text on a pale wash, never as solid blocks.

## Colors

A restrained cool palette: one dark ink for authority, one teal signal, and paired text-and-wash colors for caution and error.

### Primary

- **Deep Indigo** (`deep-indigo`): the ink of the whole system. It is used for body text, headings, primary buttons (white text on indigo), the active tab underline and the SMS line in the throughput chart. Authority comes from this single dark color, not from saturation.

### Secondary

- **Verdigris** (`verdigris`): the "done and good" signal. It is used for finished steps and the Finished pill (always as text on the SMS Bubble wash), the sent share of progress bars, the finished-send receipt, the "writing…" status and the keyboard focus ring (3px outline). Neutral measures (the limit ruler, consent bars, chart lines) never use it: they are Deep Indigo or Slate Muted.

### Neutral

- **Cool Paper** (`cool-paper`): the page background behind everything.
- **Panel White** (`panel-white`, `--panel`): every raised surface. That covers the top bar, cards, text areas, the sticky approve bar, the phone screen and the inbox card.
- **Ink Wash** (`ink-wash`): a pale indigo tint behind the "Queued" status pill.
- **Slate Muted** (`slate-muted`): secondary text such as table headers, counters, figure captions, inactive tabs and helper notes.
- **Hairline** (`hairline`): 1px borders and dividers, and the empty track of progress bars and rulers.
- **SMS Bubble** (`sms-bubble`): a soft teal tint for the SMS bubble on the preview phone, so SMS copy reads as a message on a phone. The SMS editor itself stays plain white.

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
- **Page** (600, 28px, h1): one per screen: "What do you want to send?", "Campaigns", or the campaign's name on the Dashboard.
- **Headline** (600, 20px, h2): sections and cards ("Audience", "Drafts", "SMS", "What was sent").
- **Title** (600, 16px): field labels, the active tab and button text. The wordmark in the top bar is 18px and is not a heading.
- **Key figure** (600, 48px, tabular): the audience count, the one number the Audience step exists for. Each type step is at least 1.25× the one below it.
- **Body** (400, 16px, line-height 1.5): briefs, copy editors and running text. Email copy is limited to 66ch, the brief to 72ch and SMS bubbles to 46ch.
- **Label** (400, 14px): metadata such as dashboard figures, tables, captions, the schedule time and the mock banner.
- **Caption** (400, 13px, tabular figures): character counters, field errors and preview inputs.

### Named Rules

**The Tabular Numbers Rule.** Every number that changes or is compared (counts, counters, progress, rates) uses `font-variant-numeric: tabular-nums`, so it doesn't jitter as it updates.

## Layout

- **Composer:** max 1440px wide and centered, with 24px gaps and padding.
  - The step bar spans the top.
  - At 1200px and wider, there are three columns: set up (`minmax(320px, 1fr)`: the Brief and Audience cards), write (`minmax(380px, 1.2fr)`: the Drafts card) and see (`minmax(300px, 0.9fr)`: the preview stage, sticky at 16px from the top).
  - From 860 to 1199px there are two columns, with the stage under the Drafts card and not sticky.
  - Below 860px everything stacks in one column with 16px padding.
  - A full-width approve card stays at the bottom of the window (`position: sticky`).
- **Composer:** Brief and Audience are plain sections on the page ground, split by a hairline; the Drafts card is the one raised surface. Before a campaign exists, the preview column is hidden and the Drafts card explains what Claude proposes.
- **Dashboard:** a single column, max 1080px, with 18px gaps. A plain header (the brief's first line as the title, the id as meta), channel cards (SMS first) as the raised surfaces, then plain sections: the receipt once finished, A/B, throughput while live, what was sent, and recent problems.
- **Campaigns list:** a single column, max 1080px, with one card holding the table.
- **Spacing rhythm:** 4 / 8 / 12 / 16 / 24 / 32px. Columns stack with 14px gaps, and the drafts list uses 18px.

## Elevation & Depth

Depth has one level: the **card**. A card is Panel White with a 1px Hairline border, 10px corners and a soft, low shadow (`--shadow-card: 0 1px 2px rgba(30,35,64,.06), 0 4px 16px rgba(30,35,64,.06)`). It sits on Cool Paper. The preview stage is the one surface tinted instead of raised (a flat Ink Wash). The inbox on it is flat: a hairline border, no shadow.

### Named Rules

**The One-Level Rule.** Only cards are raised, and they all share `--shadow-card`. Use as few as the screen needs: one card leads, everything else is a plain section (`.pane`) on the page ground. Controls, chips, pills and text areas stay flat. If something needs more emphasis, give it more space or weight, not a deeper shadow.

## Shapes

Corners are gently rounded and grow with the size of the element: 4px for small inputs, 6px for buttons, text areas, notices and chart frames, 10px for cards and the preview stage, and 24px for the phone. Steps, status pills and rule chips are fully rounded. The one shape with character is the **SMS bubble**: 16px corners with a 4px bottom-left "tail", used for the SMS editor and preview. Progress bars and rulers are rounded pill tracks (10px and 4px tall).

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
- **SMS text area:** plain, like the email fields. The bubble shape and tint live only on the preview phone, so the editor and the proof are not doubled.
- **Limit ruler:** a 4px track under each editor that fills with Deep Indigo. It turns Alert Red past the limit, next to a tabular "n/max · k SMS parts" counter. For SMS with Turkish letters (UCS-2), thin Panel White ticks mark where the next billed part starts (70 and 134 characters), and the fill turns Caution Amber once the SMS needs more than one part. It animates in 0.15s and stays still under `prefers-reduced-motion`.
- **Invalid:** the border turns Alert Red, and the errors list in red 13px text below the field.
- **Locked (B tab):** the text area dims to 60% opacity with a not-allowed cursor and a muted "· same as A" note.

### Rule Chips

- **Style:** each condition reads as a plain sentence ("added to cart in the last 7 days") on a fully rounded Ink Wash pill, with a muted × that turns red on hover. Clicking the sentence opens that condition in place as a white box (hairline, 6px corners) with its selects and inputs and a "Done" link. A newly added condition opens straight away. The sentences match the server's `audience.Describe`.
- **Use:** the editable audience rule in the composer.

### Cards

- **Shape:** 10px corners, Panel White, 1px Hairline border, `--shadow-card`.
- **Header:** each card opens with a title (16px, 600) at the left and optional meta or an action at the right. There are no eyebrow labels above headings.
- **Internal padding:** 16px × 18px, and 14px × 18px for the approve card.

### Step Bar

- **Style:** four fully rounded pills (14px, 4px × 12px padding, 6px apart): Brief, Audience, Drafts, Approve. A done step is Verdigris text on the SMS Bubble wash with a ✓. The current step is Deep Indigo with white 600-weight text: ink marks where to act. Steps still to come are outlined in Hairline with muted text.
- **Behaviour:** progress only, not clickable, not sticky. Drafts is done exactly when nothing about the copy blocks approval, and Approve is never done on the composer. The bar's `aria-label` reads e.g. "Step 3 of 4: Drafts".

### Audience Card

- **Headline:** "482 people match" with the number in Display.
- **Consent bars:** one row per selected channel, each with a label, a 6px rounded track and a tabular "348 of 482". SMS fills with Deep Indigo and email with Slate Muted, each measured against everyone matched. A person can opt in to both, so the bars do not add up.

### Preview Stage

- **Surface:** a flat Ink Wash, 10px corners, 16px padding. At 1200px and wider it sticks 16px from the top.
- **Sample person:** "Preview as [Ayşe] from [İstanbul]" (14px muted, small inline inputs), then the caption "Ayşe from İstanbul receives".
- **Phone:** 200px wide, a Deep Indigo body with 24px corners and an 8px bezel, a Panel White screen holding one SMS bubble. Below it the caption reads "SMS · up to N parts", the same worst-case figure as the editor counter.
- **Inbox:** a flat Panel White box (hairline border, no shadow) with a muted "From: Your store · To: Ayşe" line, the subject in 600 weight and the body (`pre-wrap`, scrolling inside the card after 40vh). It is hidden when the rule has no email channel.
- **States:** before drafts exist, a dimmed phone and inbox with "Drafts appear here". While drafts are being written, the copy streams in. The stage follows the language and A/B side on screen.

### Status Pill

- **Style:** 13px, 600, fully rounded, 2px × 10px.
  - draft: muted with a Hairline outline;
  - Queued: Deep Indigo on Ink Wash;
  - Scheduled: Caution Amber on Caution Wash;
  - Sending: Panel White on Deep Indigo (the one live state);
  - Finished: Verdigris on SMS Bubble.
- **Use:** the campaigns table, and next to the dashboard title. On the dashboard it is `aria-hidden`, and a visually hidden live line announces the status. The scheduled line with its time stays visible.

### Notices and Banner

- **Notice:** text on Caution Wash (amber) or Alert Wash (red), with 6px corners and 12px × 14px padding.
- **Mock banner:** a full-width strip under the top bar, amber text on Caution Wash at 14px, stating that the mock LLM is in use.

### Navigation

- **Top bar:** white, with a hairline bottom border and 14px × 24px padding. The wordmark is at the left (18px, 600) and two text links are at the right, 20px apart.
- **Current page:** marked with an underline offset by 4px and `aria-current="page"`. There is no pill and no fill.

### Progress and Data

- **Progress bar:** a 10px Hairline track whose segments are Verdigris for sent and Alert Red for failed.
- **Throughput chart:** a white SVG frame 160px tall, with a 2px line per channel (SMS in indigo, email in dashed Slate Muted), shown only while a send is live and a dashed red line at the rate cap.
- **Tables:** 14px text, a muted 600-weight header and hairline row rules, inside a card. Campaign rows tint with Cool Paper on hover. The brief is the row's title: one bold line with an ellipsis, underlined on hover or focus. The Progress column shows "done / total" over a 4px Verdigris line. Below 640px each row stacks: status and progress on top, the brief on two lines.
- **Empty campaigns list:** a card with "No campaigns yet.", one muted line and a primary "Create the first campaign" button.

## Do's and Don'ts

### Do:

- **Do** use the CSS variables in `web/src/style.css` (`--ink`, `--ok`, `--line`, `--muted`, `--panel` for Panel White, and the others). Never hard-code their hex values.
- **Do** let one card lead each screen (`.card`), and put the rest in plain sections (`.pane`), with 10px corners for cards and 6px for controls.
- **Do** keep what the customer receives in view while the copy is written.
- **Do** show status as text on its wash: amber on `--warn-bg`, red on `--error-bg`.
- **Do** use tabular figures for every live or compared number.
- **Do** keep the 3px Verdigris focus outline on every focusable control.
- **Do** label simulated or mock data where it is shown. For example, the A/B panel says its clicks are simulated.

### Don't:

- **Don't** put shadows on anything but cards, and don't add a second, deeper shadow level.
- **Don't** introduce a second accent color for buttons or headings. Deep Indigo carries all actions.
- **Don't** fill large areas with solid status colors.
- **Don't** add motion beyond small state feedback, and always honor `prefers-reduced-motion`.
- **Don't** use Insider One's logo, colors or marks. The product identity stays neutral.

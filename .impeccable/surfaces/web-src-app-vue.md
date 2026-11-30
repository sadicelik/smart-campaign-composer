---
version: 1
slug: "web-src-app-vue"
primary_target: "web/src/App.vue"
related_targets: ["web/src/views/Composer.vue","web/src/views/Campaigns.vue","web/src/views/Dashboard.vue"]
---

# Surface brief: Smart Campaign Composer web app

Scope: the whole web app (Composer, Campaigns list, Dashboard). Visitor mode: Operate.
Audience and job: a marketer turns a brief into an approved, correct SMS/email send in minutes, then watches it.
Constraints: palette and type pinned by the user to docs/mockups/theme.css (Insider-aligned; no Insider logo or name). All behaviour, copy, guardrails and tests stay.
Memorable moment: approving franks the send slip with a dated postmark.
Unresolved: TR/EN interface toggle (planned, not in this build).

## Direction contract

THESIS: A campaign is a registered consignment. The composer fills in a send slip; approving franks it. It refuses the category default of a grey three-card builder with a blue button.

OWN-WORLD: Cream ground #efebe4, ink #261a28, coral #d4381d only on the one live action per screen, and aqua #4edcce as a fill under ink. Red Hat Display carries headings and poster-scale figures, Figtree the body, and Red Hat Mono the slip labels and codes. Pill buttons, 14px sheets, hairlines in #d9d1c5, a perforated tear line, and one round ink postmark.

STORY: The marketer reads who (the 80+ count), what (drafts and the preview proof), and what it costs (the slip's tabular figures), then approves once and sees the postmark. The list and the dashboard read as a tracking register.

FIRST VIEWPORT: Top bar with the brand and the pill nav. Left: the brief and the audience on the cream ground, with the count at 80px and the chips as sentences. Centre: Drafts, the only white sheet. Right: the phone and inbox proof on a cream-2 panel. Bottom: the full-width send slip, whose stub holds the coral Approve.

FORM: Registered post, list position 3, seed:f9b8cbe0e631b8b9. Raises: coral reserved for the live action (orienteering), poster-scale counts (metro), tabular columns (datamatics), one 12-column grid (Crouwel), a dense list (doujin).

FINISH: unreviewed and undocumented is unfinished; this build ends with the finish review, the verdict, DESIGN.md, and every shipping raster carrying its provenance

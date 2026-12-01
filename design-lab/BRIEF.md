# Design lab brief: Smart Campaign Composer panel

Each designer builds ONE self-contained HTML page in this folder, `design-lab/`.

The page is a working, clickable prototype of a Vue-style web panel. It does not need to be Vue, but it must behave like the app: real state in JS and real interactions, not pictures of screens.

The ten pages must look and feel completely different from each other. Each one leads with a different quality: professionalism, creativity, modernity, trust, friendliness, power-user speed, and so on.

## The product (facts; never contradict them)

- **What it is:** a marketer writes a campaign brief in plain Turkish or English. Claude turns it into an **audience rule** and **SMS + email copy**. The marketer previews, edits and **approves**. Messages go through a queue to a **mock provider**, and a live view shows the send.
- **Sample brief:** "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun."
- **Flow:** Brief → Audience → Draft → Approve, then Sending and Done (live).
- **Users:** 5,000 fake seeded users.
  - Fields: first name, last name, email, phone (+90 5xx), city, age 18–70, language tr/en, sms_opt_in, email_opt_in, events.
  - Events: cart_add, purchase, product_view, each with a date.
  - Cities include İstanbul, Ankara, İzmir, Bursa, Antalya, Adana, Konya, Gaziantep, Kayseri, Eskişehir, Trabzon and Samsun.
- **Audience rule:** AND-joined conditions on city, age (gte, lte, between), language, and "did / did not <event> in the last N days" (1–365).
  - Consent is per channel. People without SMS consent never get SMS, and the same for email.
  - Show the live count and the opted-in counts per channel, for example "482 people · SMS 348 · Email 399".
- **Content limits:**
  - SMS is at most 160 characters. Turkish letters (ş ğ ı ç ö ü İ) switch it to the UCS-2 encoding: 70 characters for a single part, then 67 per part. Show billed parts.
  - The email subject is at most 80 characters, and the body is at most 5000.
  - Placeholders are `{{first_name}}` and `{{city}}`. The preview fills them in for a sample person, such as "Ayşe, İstanbul".
- **Languages:** copy exists in Turkish and English. Each recipient gets the copy in their own language. Show both as tabs or side by side.
- **A/B:** an optional variant B changes exactly ONE element (SMS body, email subject or email body). The audience splits 50/50. The results view shows the click-through rate per variant and a verdict.
- **Scheduling:**
  - "Send now" or "Schedule" at a date and time in Istanbul time, between 1 minute and 30 days ahead.
  - A scheduled campaign can be cancelled.
- **Sending:**
  - At most 100 messages per second per channel.
  - The mock provider sometimes returns errors, latency and HTTP 429, which are retried with backoff. Show retrying and failed counts.
  - One person never gets the same message twice.
  - Statuses: draft, scheduled, queued, sending, finished (and failed counts).
- **Past campaigns:** list or track them with status and metrics. They can be **added (new), edited (opens in the composer), deleted (with a confirm) and duplicated**. Only drafts and finished campaigns can be deleted.
- **Audience filtering:** a rich, pleasant filter area where the marketer narrows users. It updates the count live and shows a sample of the matching people (name, city, channel consent).
- **"Going to users":** visibly show messages reaching recipients, for example a phone receiving the SMS, an inbox receiving the email, a live feed of per-recipient deliveries, or an animation of a send. This is a core requirement.

Use realistic Turkish names and plausible numbers. Generate the users in JS with a seeded random function, so the counts are consistent and the filters really filter.

**Interface language:** Turkish by default, with a working TR / EN switch for the interface itself. The copy content has its own TR / EN tabs. Turkish characters must render correctly.

## Every page MUST

1. Be a single file, `NN-slug.html`, with inline CSS and JS.
   - External scripts may come only from cdnjs.cloudflare.com, cdn.jsdelivr.net/npm or unpkg.com, each pinned to an exact version (for example three@0.160.0).
   - Fonts come from Google Fonts.
2. Include the shared feedback button: `<script src="notes.js" defer></script>` just before `</body>`. Do not restyle it or recreate it.
   - It sits fixed at the top-right (14px). Keep roughly a 200×56px area at the top-right free of your own controls, or push your top bar's right-side controls left of it.
3. Contain all of these views or areas, navigable without a page reload (tabs or a hash router):
   - the campaign dashboard (past campaigns plus add, edit, delete and duplicate);
   - the composer (Brief → Audience → Draft → Approve);
   - the audience filter;
   - SMS and email previews;
   - A/B;
   - scheduling;
   - language tabs;
   - a live send or results view.
4. Work at 1440×900 and at 390×844, with no horizontal page scroll.
5. Meet basic accessibility: contrast of at least 4.5:1 for text, visible focus, real buttons and inputs, labels, and `prefers-reduced-motion` respected for any big motion or WebGL.
6. Assets: prefer open-licensed ones.
   - Icons: Lucide (ISC), Phosphor (MIT), Tabler (MIT) or Heroicons (MIT), from a CDN or inline SVG.
   - Textures and HDRIs: Poly Haven (CC0).
   - Kenney (CC0).
   - Your own SVG, CSS or WebGL shaders.
   - Credit any CC-BY asset in a small footer line.
   - No stock-photo hotlinks that may break. No Insider One logo or name.
7. Never use emoji as icons. No lorem ipsum. No "Lorem", "Acme" or "John Doe".

## Craft bar: read before designing

Read these installed skills and apply them:
- `~/.claude/skills/antislop/SKILL.md` and `~/.claude/skills/antislop-ui/SKILL.md`: the anti-generic rules.
- `~/.claude/skills/antialgorithm/SKILL.md`: refuse the first average pick.
- `~/.claude/skills/unslop-anything/SKILL.md`.
- For a 3D or WebGL page, also `~/.claude/skills/threejs-scene/SKILL.md`.

Read them quickly: skim the rules, then build.

Avoid the AI-default looks unless your direction explicitly calls for them:
- a purple or blue gradient SaaS with glass cards;
- a cream background with a serif display font and a terracotta accent;
- near-black with one neon accent and glowing edges;
- identical three-card feature rows.

Avoid Inter, Space Grotesk, IBM Plex, DM Sans and Playfair as the display face unless the direction needs them.

## Verify before you report

The design lab server runs at http://localhost:4747. Screenshot your page at both sizes and look at the images:

```
"$IMPECCABLE" shot "http://localhost:4747/NN-slug.html" --viewport 1440x900,390x844 --out <scratch-dir>/NN
```

Fix what is broken: overflow, overlap with the top-right note button, unreadable text, a blank WebGL canvas, or console errors that break the page. Then report.

Report back with only:
- the file path;
- one line on the direction;
- one line on the signature interaction;
- one line on anything you could not finish.

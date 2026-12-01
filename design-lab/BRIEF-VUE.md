# Vue round (pages 11–20): addendum to BRIEF.md

Read `BRIEF.md` first. All of it still applies: the product facts, the required views, the feedback button, accessibility, assets, the craft bar, and verifying before you report. This addendum adds one hard rule and the code shape.

## The hard rule: Vue 3 only

The real app is Vue 3, so every page in this round must be a Vue 3 app.

**JavaScript**
- Exactly one external script: `<script src="https://unpkg.com/vue@3.5.13/dist/vue.global.prod.js"></script>`.
- No other JS library: no three.js, GSAP, Chart.js, D3, Alpine, jQuery, icon-font scripts or CSS frameworks with JS.
- Everything else is plain browser APIs used from Vue (canvas, SVG, the Web Animations API, plain WebGL from a Vue component if your direction truly needs it).
- The page's own UI must be driven by Vue: `Vue.createApp({...})` mounted on `#app`. Do not write DOM-manipulation code beside it.
- The one exception is the shared `notes.js` feedback button. It is the reviewers' tool, not part of the page, and stays exactly as BRIEF.md says.

**CSS, fonts and icons**
- CSS is your own, inline in `<style>`. No Tailwind CDN and no UI kits.
- Google Fonts is fine.
- Icons are inline SVG: hand-drawn, or copied from Lucide, Tabler or Phosphor source (credit them in a footer comment).

## Code shape (build it the way a Vue developer would)

**Components:** split the UI into real components registered on the app (`app.component('CampaignList', {...})`). Use string templates or `<template id="…">` blocks. Expect 8–20 components, for example:
- CampaignList
- Composer
- StepBar
- AudienceFilter
- SmsPreview
- EmailPreview
- AbPanel
- ScheduleField
- LiveSend
- LangSwitch

**State and data flow**
- One reactive store (`Vue.reactive`) holds the users, campaigns and the draft. Counts, the matching users, SMS parts and the like are `computed`.
- Use `props` down and `emits` up between components, with `v-model` on your own inputs (`modelValue` / `update:modelValue`).
- `watch` the send simulation and the filters where needed.

**Routing:** a small hash router (`ref(location.hash)` plus a `hashchange` listener) renders views with `<component :is>` or `v-if`. The back button must work.

**Motion and lists**
- Use `<Transition>` and `<TransitionGroup>` for view changes, list inserts and removals, and the live delivery feed.
- Respect `prefers-reduced-motion`.

**Interface language:** an `i18n` object for TR/EN UI strings, read through a `t('key')` helper. The copy content has its own TR/EN tabs, as before.

The page must run with no console errors and no Vue warnings. Test it in the browser after `vue.global.prod.js`; for debugging you may swap in `vue.global.js` temporarily, but ship the prod build.

## Different from what exists

Pages 01–10 already exist in this folder (Swiss ledger, mission control, Kanban board, chat composer, trust vault, neo-brutal, 3D map, power grid, timeline, node canvas). Open one or two to see what to avoid repeating.

Your page must not reuse their palettes, fonts or signature ideas.

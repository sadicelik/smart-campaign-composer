<script setup>
import { STATE_TEXT } from '../lib/labels.js'

// decorative: the status is also announced elsewhere (e.g. a live region), so hide the pill from screen readers.
defineProps({ status: String, decorative: Boolean })
</script>

<template>
  <span class="pill" :class="`pill-${status}`" :aria-hidden="decorative ? 'true' : undefined">{{ STATE_TEXT[status] ?? status }}</span>
</template>

<style scoped>
.pill { display: inline-block; font-size: 13px; font-weight: 600; line-height: 1.5; padding: 2px 10px; border-radius: 999px; white-space: nowrap; }
.pill-draft { color: var(--muted); box-shadow: inset 0 0 0 1px var(--line); }
.pill-approved { color: var(--ink); background: var(--ink-wash); }
.pill-scheduled { color: var(--warn); background: var(--warn-bg); }
.pill-sending { color: var(--panel); background: var(--ink); } /* the one live state reads as active */
.pill-done { color: var(--ok); background: var(--bubble); } /* Verdigris means good/finished, always on its wash */
</style>

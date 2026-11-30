<script setup>
import { STATE_TEXT } from '../lib/labels.js'

// decorative: the status is also announced elsewhere (e.g. a live region), so hide the pill from screen readers.
defineProps({ status: String, decorative: Boolean })
</script>

<template>
  <span class="pill" :class="`pill-${status}`" :aria-hidden="decorative ? 'true' : undefined">{{ STATE_TEXT[status] ?? status }}</span>
</template>

<style scoped>
.pill { display: inline-block; font: 700 13px/1.5 var(--body); padding: 3px 12px; border-radius: 999px; white-space: nowrap; }
.pill-draft { color: var(--muted); box-shadow: inset 0 0 0 1.5px var(--line); }
.pill-approved { color: var(--ink); background: var(--cream-2); }
.pill-scheduled { color: var(--ink); background: var(--warn-bg); }
.pill-sending { color: var(--ink); background: var(--aqua); } /* the one live state: aqua fill, ink on top */
.pill-done { color: var(--paper); background: var(--ink); }
</style>

<script setup>
// Where the marketer is in the flow. Progress only: not clickable, and Approve is never done here
// because approving leaves the composer.
import { computed } from 'vue'

const props = defineProps({ done: { type: Object, required: true } }) // { brief, audience, drafts }
const steps = [
  { key: 'brief', name: 'Brief' },
  { key: 'audience', name: 'Audience' },
  { key: 'drafts', name: 'Drafts' },
  { key: 'approve', name: 'Approve' },
]
const current = computed(() => steps.findIndex((s) => !props.done[s.key]))
</script>

<template>
  <ol class="steps" :aria-label="`Step ${current + 1} of 4: ${steps[current].name}`">
    <li v-for="(s, i) in steps" :key="s.key" :class="{ done: done[s.key], current: i === current }">
      {{ i + 1 }} {{ s.name }}<span v-if="done[s.key]" aria-hidden="true"> ✓</span>
    </li>
  </ol>
</template>

<style scoped>
.steps { list-style: none; margin: 0; padding: 0; display: flex; flex-wrap: wrap; align-items: center; gap: 6px; }
.steps li { font-size: 14px; padding: 4px 12px; border-radius: 999px; color: var(--muted); box-shadow: inset 0 0 0 1px var(--line); background: var(--panel); }
.steps li.done { background: var(--bubble); color: var(--ok); box-shadow: none; } /* Verdigris = finished, as on the status pill */
.steps li.current { background: var(--ink); color: var(--panel); box-shadow: none; font-weight: 600; } /* ink = where to act */
</style>

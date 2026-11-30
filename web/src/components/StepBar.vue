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
      {{ i + 1 }} {{ s.name }}<svg v-if="done[s.key]" class="tick" viewBox="0 0 16 16" width="12" height="12" aria-hidden="true"><path d="m3 8.5 3.2 3L13 4.5" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" /></svg>
    </li>
  </ol>
</template>

<style scoped>
.steps { list-style: none; margin: 0; padding: 0; display: flex; flex-wrap: wrap; align-items: center; gap: 4px; }
.steps li { font: 600 14px/1 var(--body); padding: 8px 14px; border-radius: 999px; color: var(--muted); }
.steps li.done { background: var(--aqua-wash); color: var(--ink); }
.steps li { display: inline-flex; align-items: center; gap: 6px; white-space: nowrap; }
.steps li.current { background: var(--ink); color: var(--paper); } /* ink = where to act */
@media (max-width: 640px) { .steps { flex-wrap: nowrap; gap: 2px; } .steps li { padding: 6px 9px; font-size: 13px; gap: 4px; } }
</style>

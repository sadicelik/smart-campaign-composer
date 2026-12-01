<script setup>
// Where the marketer is in the flow. Each step jumps to its section; Approve is never done
// here, because approving leaves the composer.
import { computed } from 'vue'

const props = defineProps({ done: { type: Object, required: true } }) // { brief, audience, drafts }
defineEmits(['go'])
const steps = [
  { key: 'brief', name: 'Brief', target: 'step-brief', hint: 'The intent' },
  { key: 'audience', name: 'Audience', target: 'step-audience', hint: 'Who gets it' },
  { key: 'drafts', name: 'Drafts', target: 'step-draft', hint: 'What they read' },
  { key: 'approve', name: 'Approve', target: 'step-approve', hint: 'Send or schedule' },
]
const current = computed(() => steps.findIndex((s) => !props.done[s.key]))
</script>

<template>
  <ol class="stepbar steps" :aria-label="`Step ${current + 1} of 4: ${steps[current].name}`">
    <li v-for="(s, i) in steps" :key="s.key" :class="{ done: done[s.key], current: i === current }">
      <button type="button" :aria-current="i === current ? 'step' : null" @click="$emit('go', s.target)">
        <span class="sn" aria-hidden="true">
          <svg v-if="done[s.key]" viewBox="0 0 24 24" width="13" height="13"><path d="M20 6 9 17l-5-5" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round" /></svg>
          <template v-else>{{ i + 1 }}</template>
        </span>
        <span style="min-width: 0"><span class="sl">{{ s.name }}</span><span class="ss">{{ s.hint }}</span></span>
      </button>
    </li>
  </ol>
</template>

<style scoped>
.steps { list-style: none; }
.steps li { flex: 1; min-width: 0; display: flex; }
.steps button { width: 100%; }
.ss { display: block; }
@media (max-width: 900px) { .ss { display: none; } .steps button { padding: 6px 8px; gap: 6px; } }
</style>

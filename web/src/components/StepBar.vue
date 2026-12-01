<script setup>
// The four steps of the composer. Only the current step is on screen; the later steps
// open once the campaign exists.
defineProps({
  current: { type: String, required: true },
  done: { type: Object, required: true }, // { brief, audience, drafts }
  canGo: { type: Function, required: true },
})
defineEmits(['go'])
const steps = [
  { key: 'brief', name: 'Brief', hint: 'The intent' },
  { key: 'audience', name: 'Audience', hint: 'Who gets it' },
  { key: 'drafts', name: 'Drafts', hint: 'What they read' },
  { key: 'approve', name: 'Approve', hint: 'Send or schedule' },
]
</script>

<template>
  <ol class="stepbar steps" aria-label="Campaign steps">
    <li v-for="(s, i) in steps" :key="s.key" :class="{ done: done[s.key] && current !== s.key }">
      <button type="button" :aria-current="current === s.key ? 'step' : null" :disabled="!canGo(s.key)" @click="$emit('go', s.key)">
        <span class="sn" aria-hidden="true">
          <svg v-if="done[s.key] && current !== s.key" viewBox="0 0 24 24" width="13" height="13"><path d="M20 6 9 17l-5-5" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round" /></svg>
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

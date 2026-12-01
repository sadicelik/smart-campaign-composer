<script setup>
import { computed } from 'vue'
import UiBadge from './UiBadge.vue'
import { STATE_TEXT } from '../../lib/labels.js'

// decorative: the status is also announced elsewhere (e.g. a live region).
const props = defineProps({ status: String, decorative: Boolean })
const tone = computed(() => ({ draft: 'neutral', scheduled: 'warn', approved: 'info', sending: 'accent', done: 'ok' })[props.status] ?? 'neutral')
</script>

<template>
  <UiBadge :tone="tone" dot :class="`pill-${status}`" :aria-hidden="decorative ? 'true' : undefined">{{ STATE_TEXT[status] ?? status }}</UiBadge>
</template>

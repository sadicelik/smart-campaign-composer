<script setup>
import { onMounted, ref } from 'vue'
import { api } from '../api.js'

const mock = ref(false)
onMounted(async () => {
  try {
    mock.value = (await api.meta()).llm === 'mock'
  } catch {
    /* banner is informational; the API being down shows elsewhere */
  }
})
</script>

<template>
  <p v-if="mock" class="banner" role="status">
    Demo mode: Claude is not connected, so every brief gets the same sample campaign. Messages go to a simulated provider.
    <span class="dev">(Set <code>ANTHROPIC_API_KEY</code> in <code>.env</code> to connect it.)</span>
  </p>
</template>

<style scoped>
.banner { margin: 0; padding: 8px 24px; background: var(--warn-bg); color: var(--warn); font-size: 14px; }
code { font-size: 13px; }
.dev { opacity: 0.85; }
</style>

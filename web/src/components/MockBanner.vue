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
.banner { margin: 0 32px; padding: 8px 16px; border-radius: 999px; background: var(--warn-bg); color: var(--warn); font-size: 14px; }
@media (max-width: 640px) { .banner { margin: 0 16px; border-radius: 10px; font-size: 13px; padding: 6px 12px; } .dev { display: none; } }
code { font: 500 13px var(--mono); }
.dev { opacity: 0.85; }
</style>

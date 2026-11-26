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
    Mock LLM: every brief gets the same sample campaign. Set <code>ANTHROPIC_API_KEY</code> in <code>.env</code> for real output.
  </p>
</template>

<style scoped>
.banner { margin: 0; padding: 8px 24px; background: var(--warn-bg); color: var(--warn); font-size: 14px; }
code { font-size: 13px; }
</style>

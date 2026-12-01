<script setup>
import { onMounted, ref } from 'vue'
import { api } from '../api.js'
import UiIcon from './ui/UiIcon.vue'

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
    <UiIcon name="info" :size="15" />
    <span>Demo mode: Claude is not connected, so every brief gets the same sample campaign. Messages go to a simulated provider.
      <span class="dev">Set <code class="code-chip">ANTHROPIC_API_KEY</code> in <code class="code-chip">.env</code> to connect it.</span></span>
  </p>
</template>

<style scoped>
.banner { display: flex; gap: 8px; align-items: flex-start; margin: 0; padding: 8px 24px; background: var(--warn-bg); color: var(--warn); font-size: 13px; border-bottom: 1px solid var(--line); }
.banner svg { flex: none; margin-top: 2px; }
@media (max-width: 900px) { .banner { padding: 8px 16px; } .dev { display: none; } }
</style>

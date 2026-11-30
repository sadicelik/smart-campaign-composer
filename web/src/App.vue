<script setup>
// Hash routing: #/ composer, #/compose/:id saved draft, #/campaigns list, #/campaigns/:id dashboard.
import { computed, onBeforeUnmount, ref } from 'vue'
import MockBanner from './components/MockBanner.vue'
import Composer from './views/Composer.vue'
import Campaigns from './views/Campaigns.vue'
import Dashboard from './views/Dashboard.vue'

const hash = ref(location.hash)
const onHash = () => (hash.value = location.hash)
window.addEventListener('hashchange', onHash)
onBeforeUnmount(() => window.removeEventListener('hashchange', onHash))

const route = computed(() => {
  const d = hash.value.match(/^#\/compose\/(\d+)/)
  if (d) return { view: Composer, props: { id: Number(d[1]) } }
  const m = hash.value.match(/^#\/campaigns\/(\d+)/)
  if (m) return { view: Dashboard, props: { id: Number(m[1]) } }
  if (hash.value.startsWith('#/campaigns')) return { view: Campaigns, props: {} }
  return { view: Composer, props: {} }
})
</script>

<template>
  <header class="top">
    <a href="#/" class="brand">Smart Campaign Composer</a>
    <nav aria-label="Main">
      <a href="#/" :aria-current="route.view === Composer ? 'page' : undefined">New campaign</a>
      <a href="#/campaigns" :aria-current="route.view !== Composer ? 'page' : undefined">Campaigns</a>
    </nav>
  </header>
  <MockBanner />
  <main>
    <component :is="route.view" v-bind="route.props" :key="hash" />
  </main>
</template>

<style>
.top { display: flex; align-items: baseline; justify-content: space-between; padding: 14px 24px; border-bottom: 1px solid var(--line); background: var(--panel); }
.top .brand { font-size: 18px; font-weight: 600; letter-spacing: -0.01em; }
.top a { color: var(--ink); text-decoration: none; }
.top nav { display: flex; gap: 20px; }
.top nav a[aria-current='page'] { text-decoration: underline; text-underline-offset: 4px; }
</style>

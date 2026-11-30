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
    <a href="#/" class="brand"><i aria-hidden="true" />Smart Campaign Composer</a>
    <nav aria-label="Main">
      <a href="#/" :aria-current="route.view === Composer && !route.props.id ? 'page' : undefined">New campaign</a>
      <a href="#/campaigns" :aria-current="route.view !== Composer || route.props.id ? 'page' : undefined">Campaigns</a>
    </nav>
  </header>
  <MockBanner />
  <main>
    <component :is="route.view" v-bind="route.props" :key="hash" />
  </main>
</template>

<style>
.top { display: flex; align-items: center; justify-content: space-between; gap: 12px 16px; flex-wrap: wrap; padding: 12px 32px; min-height: 64px; }
.top .brand { display: flex; align-items: center; gap: 10px; font: 800 19px/1.1 var(--head); letter-spacing: -0.03em; color: var(--ink); text-decoration: none; }
/* The mark: half a postmark ring, half ink. */
.top .brand i { width: 22px; height: 22px; border-radius: 50%; background: conic-gradient(var(--action) 0 50%, var(--ink) 0); flex: none; }
.top nav { display: flex; gap: 4px; }
.top nav a { text-decoration: none; padding: 9px 16px; border-radius: 999px; font-weight: 600; font-size: 15px; white-space: nowrap; }
.top nav a:hover { background: var(--cream-2); }
.top nav a[aria-current='page'] { background: var(--ink); color: var(--paper); }
@media (max-width: 640px) { .top { padding: 10px 16px; } .top .brand { font-size: 17px; } .top nav a { padding: 8px 12px; font-size: 14px; } }
</style>

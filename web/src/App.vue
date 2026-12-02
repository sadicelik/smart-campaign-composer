<script setup>
// Shell: sidebar, top bar with breadcrumbs, the routed view, and the toast host.
import { computed, onBeforeUnmount, onMounted, provide, ref } from 'vue'
import { api } from './api.js'
import { parse, useRoute } from './lib/router.js'
import { TOAST_KEY, createToasts } from './lib/toast.js'
import { workspace } from './lib/workspace.js'
import AppSidebar from './components/AppSidebar.vue'
import MockBanner from './components/MockBanner.vue'
import UiIcon from './components/ui/UiIcon.vue'
import UiToastHost from './components/ui/UiToastHost.vue'
import UiEmptyState from './components/ui/UiEmptyState.vue'
import ComposerView from './views/ComposerView.vue'
import CampaignsView from './views/CampaignsView.vue'
import LiveSendView from './views/LiveSendView.vue'
import SegmentsView from './views/SegmentsView.vue'
import TemplatesView from './views/TemplatesView.vue'
import SettingsView from './views/SettingsView.vue'

// Imported eagerly: the app is small, and a lazily loaded chunk 404s in any tab left open across a redeploy.
const views = {
  compose: ComposerView,
  campaigns: CampaignsView,
  campaign: CampaignsView,
  send: LiveSendView,
  segments: SegmentsView,
  templates: TemplatesView,
  settings: SettingsView,
}
const titles = { compose: 'Composer', campaigns: 'Campaigns', campaign: 'Campaigns', send: 'Live send', segments: 'Audiences', templates: 'Templates', settings: 'Settings' }

provide(TOAST_KEY, createToasts())
const { hash, stop } = useRoute()
onBeforeUnmount(stop)
const route = computed(() => parse(hash.value))
const menu = ref(false)
const crumb = computed(() => {
  const r = route.value
  const c = [workspace.name || 'Workspace', titles[r.name]]
  if (r.id) c.push(r.name === 'compose' ? `Draft ${r.id}` : `Campaign ${r.id}`)
  return c
})

onMounted(() => {
  // The sidebar counts every section from the start; each view keeps its own count current after that.
  const load = (get, apply) => get().then(apply, () => {}) // the shell still works; views report their own errors
  load(api.settings.get, (s) => (workspace.name = s.settings.workspace_name))
  load(api.list, (l) => (workspace.campaigns = l.length))
  load(api.segments.list, (l) => (workspace.segments = l.length))
  load(api.templates.list, (l) => (workspace.templates = l.length))
})
</script>

<template>
  <div class="shell" :class="{ collapsed: workspace.collapsed }">
    <AppSidebar :section="route.name" :open="menu" @close="menu = false" />
    <Transition name="fade"><div v-if="menu" class="dscrim only-m" style="z-index: 29" @click="menu = false" /></Transition>
    <div class="main">
      <header class="topbar">
        <button type="button" class="ibtn only-m" aria-label="Open menu" :aria-expanded="menu" @click="menu = true"><UiIcon name="menu" :size="18" /></button>
        <nav class="crumbs" aria-label="Breadcrumb">
          <template v-for="(c, i) in crumb" :key="i">
            <UiIcon v-if="i" name="chevR" :size="14" />
            <b v-if="i === crumb.length - 1" aria-current="page">{{ c }}</b><span v-else>{{ c }}</span>
          </template>
        </nav>
      </header>
      <MockBanner />
      <main id="main" class="content">
        <component :is="views[route.name]" v-if="views[route.name]" :id="route.id ?? undefined" :key="route.name === 'campaign' || route.name === 'campaigns' ? 'campaigns' : hash" :params="route.params" />
        <UiEmptyState v-else icon="activity" :title="titles[route.name]" body="This section is on its way." />
      </main>
    </div>
    <UiToastHost />
  </div>
</template>

<script setup>
import { computed } from 'vue'
import UiIcon from './ui/UiIcon.vue'
import { useTheme } from '../lib/theme.js'
import { toggleSidebar, workspace } from '../lib/workspace.js'

defineProps({ section: String, open: Boolean })
const emit = defineEmits(['close'])
const { theme, toggle } = useTheme()
const collapsed = computed(() => workspace.collapsed)
const links = [
  ['campaigns', 'megaphone', 'Campaigns'],
  ['segments', 'users', 'Audiences'],
  ['templates', 'template', 'Templates'],
  ['settings', 'settings', 'Settings'],
]
const counts = { campaigns: () => workspace.campaigns, segments: () => workspace.segments, templates: () => workspace.templates }
const current = (key, section) => section === key || (key === 'campaigns' && ['compose', 'send', 'campaign'].includes(section))
const initials = (name) => (name || 'SC').split(/\s+/).map((w) => w[0]).join('').slice(0, 2).toUpperCase()


</script>

<template>
  <aside class="side" :class="{ open }" aria-label="Main">
    <div class="ws">
      <div class="ws-logo" aria-hidden="true">{{ initials(workspace.name) }}</div>
      <div class="ws-t hide-c">
        <div class="ws-name">{{ workspace.name || 'Workspace' }}</div>
        <div class="ws-sub">SMS and email campaigns</div>
      </div>
      <button type="button" class="ibtn only-m" style="margin-left: auto" aria-label="Close menu" @click="emit('close')"><UiIcon name="x" :size="18" /></button>
    </div>
    <nav class="nav" aria-label="Sections">
      <a v-for="l in links" :key="l[0]" :href="'#/' + l[0]" :aria-current="current(l[0], section) ? 'page' : null"
        :title="collapsed ? l[2] : null" @click="emit('close')">
        <UiIcon :name="l[1]" :size="17" /><span class="hide-c">{{ l[2] }}</span>
        <span v-if="counts[l[0]]?.()" class="count num hide-c">{{ counts[l[0]]() }}</span>
      </a>
    </nav>
    <div class="side-foot">
      <a href="#/compose/new" class="btn btn-p" style="margin: 0 2px 6px" @click="emit('close')"><UiIcon name="plus" :size="16" /><span class="hide-c">New campaign</span></a>
      <button type="button" class="side-btn" data-test="theme-toggle" :aria-label="theme === 'dark' ? 'Switch to light theme' : 'Switch to dark theme'"
        :title="collapsed ? 'Theme' : null" @click="toggle">
        <UiIcon :name="theme === 'dark' ? 'sun' : 'moon'" :size="17" /><span class="hide-c">{{ theme === 'dark' ? 'Light theme' : 'Dark theme' }}</span>
      </button>
      <button type="button" class="side-btn only-d" :aria-label="collapsed ? 'Expand sidebar' : 'Collapse sidebar'" @click="toggleSidebar">
        <UiIcon name="panel" :size="17" /><span class="hide-c">Collapse</span>
      </button>
    </div>
  </aside>
</template>

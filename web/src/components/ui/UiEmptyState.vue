<script setup>
import UiIcon from './UiIcon.vue'
defineProps({ icon: { type: String, default: 'inbox' }, title: String, body: String, tone: { type: String, default: 'neutral' } })
</script>

<template>
  <div class="empty" :class="tone" :role="tone === 'error' ? 'alert' : null">
    <div class="empty-ic"><UiIcon :name="icon" :size="22" /></div>
    <h3>{{ title }}</h3>
    <p v-if="body">{{ body }}</p>
    <div v-if="$slots.default" class="acts"><slot /></div>
  </div>
</template>

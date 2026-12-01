<script setup>
import { computed } from 'vue'
import { ICONS } from '../../lib/icons.js'
const props = defineProps({ name: String, size: { type: Number, default: 16 } })
const html = computed(() => ICONS[props.name] || '')
</script>

<template>
  <!-- eslint-disable-next-line vue/no-v-html -- paths come from our own icon table, never from data -->
  <svg :width="size" :height="size" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75"
    stroke-linecap="round" stroke-linejoin="round" aria-hidden="true" focusable="false" v-html="html" />
</template>

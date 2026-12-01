<script setup>
defineProps({ tone: { type: String, default: 'neutral' }, dot: Boolean })
</script>

<template>
  <span class="badge" :class="'b-' + tone"><span v-if="dot" class="bd" /><slot /></span>
</template>

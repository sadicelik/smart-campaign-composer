<script setup>
import UiIcon from './UiIcon.vue'
defineProps({ label: String, hint: String, error: String, count: String, srLabel: Boolean })
let uid = 0
const id = `f${Date.now().toString(36)}${++uid}${Math.random().toString(36).slice(2, 6)}`
</script>

<template>
  <div class="field" :class="{ err: !!error }">
    <div class="field-l">
      <label :for="id" :class="{ sr: srLabel }">{{ label }}</label>
      <span v-if="count" class="field-c num" aria-live="polite">{{ count }}</span>
    </div>
    <slot :id="id" :desc="error || hint ? id + '-d' : undefined" :invalid="!!error" />
    <p v-if="error" :id="id + '-d'" class="field-e"><UiIcon name="alert" :size="14" /><span>{{ error }}</span></p>
    <p v-else-if="hint" :id="id + '-d'" class="field-h">{{ hint }}</p>
  </div>
</template>

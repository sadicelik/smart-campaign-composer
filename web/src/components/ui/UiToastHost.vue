<script setup>
import UiIcon from './UiIcon.vue'
import { useToast } from '../../lib/toast.js'
const toast = useToast()
const icon = (x) => (x.tone === 'error' ? 'alert' : x.tone === 'ok' ? 'check' : 'info')
</script>

<template>
  <div class="toasts" role="region" aria-label="Notifications" aria-live="polite">
    <TransitionGroup name="toast">
      <div v-for="x in toast.items.value" :key="x.id" class="toast" :class="x.tone === 'error' ? 't-err' : 't-' + x.tone">
        <UiIcon :name="icon(x)" :size="16" />
        <div class="toast-m"><p class="toast-t">{{ x.text }}</p><p v-if="x.body" class="toast-b">{{ x.body }}</p></div>
        <button v-if="x.action" type="button" class="tact" @click="toast.act(x)">{{ x.action.label }}</button>
        <button type="button" class="tx" aria-label="Dismiss" @click="toast.dismiss(x.id)"><UiIcon name="x" :size="14" /></button>
        <span class="toast-bar" :style="{ animationDuration: x.ms + 'ms' }" />
      </div>
    </TransitionGroup>
  </div>
</template>

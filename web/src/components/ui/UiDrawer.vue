<script setup>
import UiIcon from './UiIcon.vue'
import { useDialog } from './useDialog.js'

const props = defineProps({ open: Boolean, title: String })
const emit = defineEmits(['close'])
const { box, keys } = useDialog(props, emit)
const tid = `d${Math.random().toString(36).slice(2, 8)}`
</script>

<template>
  <Teleport to="body">
    <Transition name="fade"><div v-if="open" class="dscrim" @click="emit('close')" /></Transition>
    <Transition name="drawer">
      <aside v-if="open" ref="box" class="drawer" role="dialog" aria-modal="true" :aria-labelledby="tid" @keydown="keys">
        <header class="drawer-h">
          <div style="flex: 1; min-width: 0"><slot name="kicker" /><h2 :id="tid">{{ title }}</h2></div>
          <button type="button" class="ibtn" aria-label="Close" @click="emit('close')"><UiIcon name="x" :size="18" /></button>
        </header>
        <div class="drawer-b"><slot /></div>
        <footer v-if="$slots.foot" class="drawer-f"><slot name="foot" /></footer>
      </aside>
    </Transition>
  </Teleport>
</template>

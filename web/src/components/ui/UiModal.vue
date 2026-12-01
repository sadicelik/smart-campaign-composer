<script setup>
import UiIcon from './UiIcon.vue'
import { useDialog } from './useDialog.js'

const props = defineProps({ open: Boolean, title: String, icon: String, tone: { type: String, default: '' } })
const emit = defineEmits(['close'])
const { box, keys } = useDialog(props, emit)
const tid = `m${Math.random().toString(36).slice(2, 8)}`
</script>

<template>
  <Teleport to="body">
    <Transition name="modal">
      <div v-if="open" class="scrim" @mousedown.self="emit('close')">
        <div ref="box" class="modal" role="dialog" aria-modal="true" :aria-labelledby="tid" @keydown="keys">
          <div class="modal-h">
            <div v-if="icon" class="modal-ic" :class="tone"><UiIcon :name="icon" :size="18" /></div>
            <h2 :id="tid">{{ title }}</h2>
          </div>
          <div class="modal-b"><slot /></div>
          <div class="modal-f"><slot name="foot" /></div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

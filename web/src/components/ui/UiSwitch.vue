<script setup>
defineProps({ modelValue: Boolean })
defineEmits(['update:modelValue'])
</script>

<template>
  <button type="button" class="switch" role="switch" :aria-checked="modelValue" @click="$emit('update:modelValue', !modelValue)">
    <span class="trk" /><span><slot /><small v-if="$slots.sub"><slot name="sub" /></small></span>
  </button>
</template>

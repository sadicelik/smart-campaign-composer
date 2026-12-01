<script setup>
defineProps({ modelValue: [String, Boolean], options: Array, label: String })
defineEmits(['update:modelValue'])
</script>

<template>
  <div class="seg" role="group" :aria-label="label">
    <button v-for="o in options" :key="String(o.value)" type="button" :aria-pressed="modelValue === o.value"
      @click="$emit('update:modelValue', o.value)">{{ o.label }}</button>
  </div>
</template>

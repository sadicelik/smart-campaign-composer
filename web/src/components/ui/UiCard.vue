<script setup>
defineProps({ title: String, sub: String, pad: { type: Boolean, default: true }, tag: { type: String, default: 'section' } })
</script>

<template>
  <component :is="tag" class="card">
    <header v-if="title || $slots.head || $slots.actions" class="card-h">
      <div>
        <h2 v-if="title" class="card-t">{{ title }}</h2>
        <p v-if="sub" class="card-s">{{ sub }}</p>
        <slot name="head" />
      </div>
      <div v-if="$slots.actions" class="card-a"><slot name="actions" /></div>
    </header>
    <div :class="{ 'card-b': pad }"><slot /></div>
    <footer v-if="$slots.foot" class="card-f"><slot name="foot" /></footer>
  </component>
</template>

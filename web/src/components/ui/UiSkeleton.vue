<script setup>
defineProps({ kind: { type: String, default: 'lines' }, rows: { type: Number, default: 3 } })
</script>

<template>
  <div aria-hidden="true">
    <template v-if="kind === 'table'">
      <div v-for="i in rows" :key="i" class="skel-row">
        <div class="skel-lines"><div class="skel" style="width: 70%" /><div class="skel" style="width: 40%; height: 10px" /></div>
        <div class="skel" style="width: 70px; height: 20px; border-radius: 999px" />
        <div class="skel" style="width: 60%" />
        <div class="skel" style="width: 80%" />
        <div class="skel" style="width: 50%" />
      </div>
    </template>
    <div v-else class="skel-lines"><div v-for="i in rows" :key="i" class="skel" :style="{ width: [92, 78, 85, 60, 70][i % 5] + '%' }" /></div>
  </div>
</template>

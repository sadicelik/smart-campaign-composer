<script setup>
import { onMounted, ref } from 'vue'
import { api } from '../api.js'

const list = ref(null)
const problem = ref('')
onMounted(async () => {
  try {
    list.value = await api.list()
  } catch (e) {
    problem.value = e.message
  }
})
const stateText = { draft: 'Draft', approved: 'Queued', scheduled: 'Scheduled', sending: 'Sending', done: 'Finished' }
const done = (t) => (t?.sent ?? 0) + (t?.failed ?? 0) + (t?.skipped ?? 0)
const total = (t) => Object.values(t ?? {}).reduce((a, b) => a + b, 0)
</script>

<template>
  <div class="list">
    <h2>Campaigns</h2>
    <p v-if="problem" class="error" role="alert">{{ problem }}</p>
    <p v-else-if="list && !list.length">No campaigns yet. <a href="#/">Create the first one.</a></p>
    <table v-else-if="list">
      <thead><tr><th>#</th><th>Brief</th><th>Status</th><th>Done</th></tr></thead>
      <tbody>
        <tr v-for="c in list" :key="c.id">
          <td>{{ c.id }}</td>
          <td class="brief">
            <a v-if="c.status !== 'draft'" :href="`#/campaigns/${c.id}`">{{ c.brief }}</a>
            <a v-else :href="`#/compose/${c.id}`">{{ c.brief }}</a>
          </td>
          <td>{{ stateText[c.status] }}</td>
          <td>{{ c.status === 'draft' ? '–' : `${done(c.totals)} / ${total(c.totals)}` }}</td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<style scoped>
.list { max-width: 1080px; margin: 0 auto; padding: 24px; }
table { width: 100%; border-collapse: collapse; background: #fff; }
th, td { text-align: left; padding: 8px 10px; border-bottom: 1px solid var(--line); vertical-align: top; }
th { color: var(--muted); font-weight: 600; }
.brief { max-width: 60ch; }
.brief a { color: var(--ink); }
.error { color: var(--error); }
</style>

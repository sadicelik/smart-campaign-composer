<script setup>
import { onMounted, ref } from 'vue'
import { api } from '../api.js'
import StatusPill from '../components/StatusPill.vue'

const list = ref(null)
const problem = ref('')
onMounted(async () => {
  try {
    list.value = await api.list()
  } catch (e) {
    problem.value = e.message
  }
})
const done = (t) => (t?.sent ?? 0) + (t?.failed ?? 0) + (t?.skipped ?? 0)
const pct = (t) => (total(t) ? Math.round((done(t) / total(t)) * 100) : 0)
const total = (t) => Object.values(t ?? {}).reduce((a, b) => a + b, 0)
</script>

<template>
  <div class="list">
    <p v-if="problem" class="error" role="alert">{{ problem }}</p>
    <section v-else-if="list && !list.length" class="card empty">
      <h2>No campaigns yet.</h2>
      <p class="muted">Write a brief and Claude drafts the audience and the copy.</p>
      <a href="#/" class="button">Create the first campaign</a>
    </section>
    <section v-else-if="list" class="card">
      <div class="card-head"><h2>Campaigns</h2><a href="#/" class="button">New campaign</a></div>
    <table>
      <thead><tr><th>#</th><th>Brief</th><th>Status</th><th>Done</th></tr></thead>
      <tbody>
        <tr v-for="c in list" :key="c.id">
          <td>{{ c.id }}</td>
          <td class="brief">
            <a v-if="c.status !== 'draft'" :href="`#/campaigns/${c.id}`">{{ c.brief }}</a>
            <a v-else :href="`#/compose/${c.id}`">{{ c.brief }}</a>
          </td>
          <td><StatusPill :status="c.status" /></td>
          <td class="done">
            <template v-if="c.status === 'draft'">–</template>
            <template v-else>
              {{ done(c.totals) }} / {{ total(c.totals) }}
              <span class="progress" aria-hidden="true"><span class="fill" :style="{ width: pct(c.totals) + '%' }" /></span>
            </template>
          </td>
        </tr>
      </tbody>
    </table>
    </section>
  </div>
</template>

<style scoped>
.list { max-width: 1080px; margin: 0 auto; padding: 24px; }
table { width: 100%; border-collapse: collapse; margin-top: 12px; }
tbody tr:hover { background: var(--paper); }
.done { font-variant-numeric: tabular-nums; white-space: nowrap; }
.progress { display: block; width: 96px; height: 4px; margin-top: 4px; border-radius: 2px; background: var(--line); overflow: hidden; }
.progress .fill { display: block; height: 100%; background: var(--ok); }
.empty { display: grid; gap: 10px; justify-items: start; padding: 32px; }
.empty h2, .empty p { margin: 0; }
.card-head h2 { font-size: 20px; }
th, td { text-align: left; padding: 8px 10px; border-bottom: 1px solid var(--line); vertical-align: top; }
th { color: var(--muted); font-weight: 600; }
.brief { max-width: 60ch; }
.brief a { color: var(--ink); }
.error { color: var(--error); }
</style>

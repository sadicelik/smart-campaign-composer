<script setup>
import { computed, onMounted, ref } from 'vue'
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

// Only drafts and finished campaigns can go; the server re-checks and keeps any that went live.
const deletable = (c) => c.status === 'draft' || c.status === 'done'
const picked = ref(new Set())
const confirming = ref(false)
const busy = ref(false)
const note = ref('')
const choices = computed(() => (list.value ?? []).filter(deletable).map((c) => c.id))
const allPicked = computed(() => choices.value.length > 0 && choices.value.every((id) => picked.value.has(id)))
const somePicked = computed(() => picked.value.size > 0 && !allPicked.value)
const plural = (n, word) => `${n} ${word}${n === 1 ? '' : 's'}`
const no = (id) => String(id).padStart(4, '0')
const when = (t) => (t ? new Date(t).toLocaleString('en-GB', { day: '2-digit', month: 'short', hour: '2-digit', minute: '2-digit', timeZone: 'Europe/Istanbul' }) : '')

function toggle(id, on) {
  const next = new Set(picked.value)
  on ? next.add(id) : next.delete(id)
  picked.value = next
  confirming.value = false
}
function toggleAll(on) {
  picked.value = new Set(on ? choices.value : [])
  confirming.value = false
}
async function remove() {
  busy.value = true
  note.value = ''
  try {
    const ids = list.value.map((c) => c.id).filter((id) => picked.value.has(id))
    const { deleted, kept } = await api.deleteCampaigns(ids)
    list.value = list.value.filter((c) => !deleted.includes(c.id))
    picked.value = new Set()
    note.value = kept.length
      ? `${plural(deleted.length, 'campaign')} deleted. ${kept.length === 1 ? '1 campaign was' : kept.length + ' campaigns were'} kept: it is no longer a draft or finished.`
      : `${plural(deleted.length, 'campaign')} deleted.`
  } catch (e) {
    note.value = e.message
  } finally {
    busy.value = false
    confirming.value = false
  }
}
</script>

<template>
  <div class="list">
    <p v-if="problem" class="error" role="alert">{{ problem }}</p>
    <section v-else-if="list && !list.length" class="card empty">
      <h1>No campaigns yet.</h1>
      <p class="muted">Write a brief and Claude drafts the audience and the copy.</p>
      <a href="#/" class="button go">Create the first campaign</a>
    </section>
    <section v-else-if="list" class="card">
      <div class="card-head"><h1>Campaigns</h1><a href="#/" class="button go">New campaign</a></div>
      <div v-if="picked.size" class="bulk">
        <template v-if="!confirming">
          <span>{{ plural(picked.size, 'campaign') }} selected</span>
          <button class="danger" data-test="delete" @click="confirming = true">Delete {{ picked.size }}</button>
          <button class="link" @click="toggleAll(false)">Clear</button>
        </template>
        <template v-else>
          <strong>Delete {{ plural(picked.size, 'campaign') }}? This can't be undone.</strong>
          <button class="danger armed" data-test="confirm-delete" :disabled="busy" @click="remove">Yes, delete</button>
          <button class="link" :disabled="busy" @click="confirming = false">Back</button>
        </template>
      </div>
      <p role="status" class="note">{{ note }}</p>
    <table>
      <thead><tr>
        <th class="pick"><input type="checkbox" data-test="select-all" aria-label="Select all drafts and finished campaigns"
          :checked="allPicked" :indeterminate="somePicked" :disabled="!choices.length" @change="toggleAll($event.target.checked)" /></th>
        <th class="id">No.</th><th class="date">Created</th><th>Brief</th><th class="st">Status</th><th class="done">Progress</th>
      </tr></thead>
      <tbody>
        <tr v-for="c in list" :key="c.id" :class="{ picked: picked.has(c.id) }">
          <td class="pick">
            <input type="checkbox" :checked="picked.has(c.id)" :disabled="!deletable(c)"
              :aria-label="deletable(c) ? `Select campaign ${c.id}` : `Campaign ${c.id} is live and can't be deleted`"
              :title="deletable(c) ? null : 'Live campaigns can\'t be deleted'"
              @change="toggle(c.id, $event.target.checked)" />
          </td>
          <td class="id">{{ no(c.id) }}</td>
          <td class="date">{{ when(c.created_at) }}</td>
          <td class="brief">
            <a :href="c.status === 'draft' ? `#/compose/${c.id}` : `#/campaigns/${c.id}`" :title="c.brief">{{ c.brief }}</a>
          </td>
          <td class="st"><StatusPill :status="c.status" /></td>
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
.list { max-width: 1120px; margin: 0 auto; padding: 24px 32px; }
table { width: 100%; border-collapse: collapse; margin-top: 12px; table-layout: fixed; }
th.id { width: 4.5em; } th.date { width: 9.5em; }
.date { white-space: nowrap; } th.st { width: 8em; } th.done { width: 9em; }
.id, .date { color: var(--muted); font: 500 13px/1.9 var(--mono); font-variant-numeric: tabular-nums; }
tbody tr:hover { background: var(--field); }
.done { font: 500 13px var(--mono); font-variant-numeric: tabular-nums; white-space: nowrap; }
.progress { display: block; width: 96px; height: 6px; margin-top: 4px; border-radius: 999px; background: var(--cream-2); overflow: hidden; }
.progress .fill { display: block; height: 100%; background: var(--aqua); }
.empty { display: grid; gap: 10px; justify-items: start; padding: 32px; }
.empty h1, .empty p { margin: 0; }
th, td { text-align: left; padding: 10px; border-bottom: 1px solid var(--line); vertical-align: top; }
th { color: var(--muted); font: 500 12px var(--mono); text-transform: uppercase; letter-spacing: 0.04em; }
/* The brief is the campaign's name here: one bold line, full text on hover. */
.brief a { display: block; color: var(--ink); font-weight: 600; text-decoration: none; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.brief a:hover, .brief a:focus-visible { text-decoration: underline; text-underline-offset: 3px; }
.error { color: var(--error); }
.pick { width: 36px; }
.pick input { width: 18px; height: 18px; margin: 3px 0 0; accent-color: var(--ink); }
.pick input:disabled { opacity: 0.35; }
tbody tr.picked { background: var(--ink-wash); }
.bulk { display: flex; align-items: center; gap: 14px; flex-wrap: wrap; margin-top: 12px; padding: 8px 8px 8px 18px; border-radius: 999px; background: var(--error-bg); }
button.danger { background: var(--panel); color: var(--error); box-shadow: inset 0 0 0 1.5px var(--error); }
button.danger:hover:not(:disabled) { background: var(--error-bg); }
button.danger.armed { background: var(--error); color: var(--panel); }
button.danger.armed:hover:not(:disabled) { background: #93220f; }
.note { margin: 8px 0 0; min-height: 0; color: var(--muted); }
.note:empty { margin: 0; }
/* Phones: each campaign becomes a stacked row; the brief gets two lines. */
@media (max-width: 640px) {
  .list { padding: 16px; }
  table, tbody { display: block; }
  thead tr { display: flex; align-items: center; gap: 8px; }
  thead th:not(.pick) { display: none; }
  thead th.pick::after { content: 'Select all'; margin-left: 8px; font-weight: 400; }
  thead th.pick { width: auto; display: flex; align-items: center; border: 0; }
  tbody tr { display: grid; grid-template-columns: 36px auto auto 1fr; grid-template-areas: 'pick id st done' 'pick brief brief brief'; gap: 4px 8px; padding: 10px 0; border-bottom: 1px solid var(--line); }
  tbody td { border: 0; padding: 0; }
  td.pick { grid-area: pick; } td.st { grid-area: st; } td.done { grid-area: done; justify-self: end; } td.brief { grid-area: brief; }
  td.id { grid-area: id; } td.date { display: none; } /* the number stays: it is what tells repeat briefs apart */
  .brief a { white-space: normal; display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; }
}
</style>

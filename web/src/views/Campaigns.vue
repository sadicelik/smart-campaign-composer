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
      <h2>No campaigns yet.</h2>
      <p class="muted">Write a brief and Claude drafts the audience and the copy.</p>
      <a href="#/" class="button">Create the first campaign</a>
    </section>
    <section v-else-if="list" class="card">
      <div class="card-head"><h2>Campaigns</h2><a href="#/" class="button">New campaign</a></div>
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
        <th>#</th><th>Brief</th><th>Status</th><th>Done</th>
      </tr></thead>
      <tbody>
        <tr v-for="c in list" :key="c.id" :class="{ picked: picked.has(c.id) }">
          <td class="pick">
            <input type="checkbox" :checked="picked.has(c.id)" :disabled="!deletable(c)"
              :aria-label="deletable(c) ? `Select campaign ${c.id}` : `Campaign ${c.id} is live and can't be deleted`"
              :title="deletable(c) ? null : 'Live campaigns can\'t be deleted'"
              @change="toggle(c.id, $event.target.checked)" />
          </td>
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
.pick { width: 36px; }
.pick input { width: 18px; height: 18px; margin: 3px 0 0; accent-color: var(--ink); }
.pick input:disabled { opacity: 0.35; }
tbody tr.picked { background: var(--ink-wash); }
.bulk { display: flex; align-items: center; gap: 14px; flex-wrap: wrap; margin-top: 12px; padding: 10px 12px; border-radius: 6px; background: var(--error-bg); }
button.danger { background: var(--panel); color: var(--error); border-color: var(--error); }
button.danger.armed { background: var(--error); color: var(--panel); }
.note { margin: 8px 0 0; min-height: 0; color: var(--muted); }
.note:empty { margin: 0; }
</style>

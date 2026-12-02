<script setup>
// Campaigns: a filterable table, a details drawer, duplicate, and delete with undo.
import { computed, onMounted, ref, watch } from 'vue'
import { api } from '../api.js'
import { useToast } from '../lib/toast.js'
import { workspace } from '../lib/workspace.js'
import { isHidden, schedule, undo } from '../lib/pendingDelete.js'
import { deletable, finishedCount, formatDay, nameOf, plural, totalCount } from '../lib/campaign.js'
import UiCard from '../components/ui/UiCard.vue'
import UiIcon from '../components/ui/UiIcon.vue'
import UiModal from '../components/ui/UiModal.vue'
import UiDrawer from '../components/ui/UiDrawer.vue'
import UiSkeleton from '../components/ui/UiSkeleton.vue'
import UiEmptyState from '../components/ui/UiEmptyState.vue'
import StatusBadge from '../components/ui/StatusBadge.vue'
import CampaignDetail from '../components/CampaignDetail.vue'

const props = defineProps({ id: Number })
const toast = useToast()
const state = ref('loading')
const error = ref('')
const rows = ref([])
const q = ref('')
const filter = ref('all')
const picked = ref(new Set())
const confirm = ref(null) // { ids, title }
const detail = ref(null)

async function load() {
  state.value = 'loading'
  try {
    rows.value = (await api.list()).map((c) => ({ ...c, name: nameOf(c) }))
    state.value = 'ready'
  } catch (e) {
    error.value = e.message
    state.value = 'error'
  }
}
onMounted(load)

const visible = computed(() => rows.value.filter((c) => !isHidden(c.id)))
watch(() => visible.value.length, (n) => (workspace.campaigns = n), { immediate: true })
const group = (s) => (s === 'approved' || s === 'sending' ? 'live' : s)
const tabs = [['all', 'All'], ['draft', 'Drafts'], ['scheduled', 'Scheduled'], ['live', 'Live'], ['done', 'Finished']]
const counts = computed(() => {
  const o = { all: visible.value.length, draft: 0, scheduled: 0, live: 0, done: 0 }
  for (const c of visible.value) o[group(c.status)]++
  return o
})
const shown = computed(() => {
  const needle = q.value.trim().toLocaleLowerCase('tr')
  return visible.value.filter((c) => (filter.value === 'all' || group(c.status) === filter.value) &&
    (!needle || c.name.toLocaleLowerCase('tr').includes(needle) || String(c.id) === needle))
})
const pct = (t) => (totalCount(t) ? Math.round((finishedCount(t) / totalCount(t)) * 100) : 0)

const choices = computed(() => shown.value.filter(deletable).map((c) => c.id))
const allPicked = computed(() => choices.value.length > 0 && choices.value.every((id) => picked.value.has(id)))
function toggle(id, on) {
  const next = new Set(picked.value)
  on ? next.add(id) : next.delete(id)
  picked.value = next
}
const toggleAll = (on) => (picked.value = new Set(on ? choices.value : []))

// Drafts go at once (undo covers mistakes); anything with a send history asks first.
function askDelete(ids) {
  const list = rows.value.filter((c) => ids.includes(c.id))
  if (list.length === 1 && list[0].status === 'draft') return remove(ids)
  confirm.value = { ids, title: list.length === 1 ? `Delete “${list[0].name}”?` : `Delete ${list.length} campaigns?` }
}
function remove(ids) {
  confirm.value = null
  picked.value = new Set()
  if (ids.includes(props.id)) location.hash = '#/campaigns'
  const token = schedule(ids, {
    onKept: (kept) => toast.push({ text: `${plural(kept.length, 'campaign')} ${kept.length === 1 ? 'was' : 'were'} kept`, body: 'It is no longer a draft or finished, or the delete failed.', tone: 'error' }),
  })
  toast.push({ text: `${plural(ids.length, 'campaign')} deleted`, action: { label: 'Undo', run: () => undo(token) }, ms: 6000 })
}

async function duplicate(c) {
  try {
    const copy = await api.duplicate(c.id)
    workspace.campaigns++ // this list unmounts on the way to the copy, so it can't recount (#74)
    toast.push({ text: 'Copy created', body: 'Opened as a new draft.', tone: 'ok' })
    location.hash = `#/compose/${copy.id}`
  } catch (e) {
    toast.push({ text: 'Could not duplicate', body: e.message, tone: 'error' })
  }
}

watch(() => props.id, async (id) => {
  detail.value = null
  if (!id) return
  try {
    const d = await api.get(id)
    if (props.id === id) detail.value = d // a slower reply for an earlier row must not replace this one (#68)
  } catch (e) {
    if (props.id !== id) return
    toast.push({ text: `Campaign ${id} could not be opened`, body: e.message, tone: 'error' })
  }
}, { immediate: true })
const openRow = computed(() => rows.value.find((c) => c.id === props.id))
const close = () => (location.hash = '#/campaigns')
</script>

<template>
  <div>
    <div class="page-h">
      <div><h1>Campaigns</h1><p>{{ state === 'ready' ? plural(visible.length, 'campaign') : 'Loading…' }}</p></div>
      <div class="acts">
        <a class="btn btn-s" href="#/templates"><UiIcon name="template" />Start from a template</a>
        <a class="btn btn-p" href="#/compose/new"><UiIcon name="plus" />New campaign</a>
      </div>
    </div>
    <UiCard :pad="false">
      <div class="toolbar">
        <div class="tabs" role="group" aria-label="Status">
          <button v-for="[k, label] in tabs" :key="k" type="button" class="tab" :data-test="`tab-${k}`" :aria-pressed="filter === k" @click="filter = k">
            {{ label }}<span v-if="state === 'ready'" class="n num">{{ counts[k] }}</span>
          </button>
        </div>
        <div class="search" style="margin-left: auto">
          <UiIcon name="search" :size="15" /><label class="sr" for="csearch">Search campaigns</label>
          <input id="csearch" v-model="q" class="input" type="search" placeholder="Search by name or number" />
        </div>
      </div>
      <div v-if="picked.size" class="toolbar" style="background: var(--accent-weak)">
        <span>{{ plural(picked.size, 'campaign') }} selected</span>
        <button type="button" class="btn btn-sm btn-d" data-test="delete" @click="askDelete([...picked])"><UiIcon name="trash" :size="14" />Delete</button>
        <button type="button" class="btn btn-sm btn-g" @click="toggleAll(false)">Clear</button>
      </div>
      <UiSkeleton v-if="state === 'loading'" kind="table" :rows="5" />
      <UiEmptyState v-else-if="state === 'error'" tone="error" icon="serverOff" title="Campaigns could not be loaded" :body="error">
        <button type="button" class="btn btn-s" @click="load"><UiIcon name="refresh" />Try again</button>
      </UiEmptyState>
      <UiEmptyState v-else-if="!visible.length" icon="megaphone" title="No campaigns yet" body="Write a brief and Claude drafts the audience and the SMS and email copy.">
        <a class="btn btn-p" href="#/compose/new"><UiIcon name="plus" />New campaign</a>
        <a class="btn btn-s" href="#/templates">Start from a template</a>
      </UiEmptyState>
      <UiEmptyState v-else-if="!shown.length" icon="filter" title="No campaigns match" body="Try another status or search.">
        <button type="button" class="btn btn-s" @click="q = ''; filter = 'all'">Clear filters</button>
      </UiEmptyState>
      <table v-else class="tbl">
        <thead><tr>
          <th style="width: 36px"><input type="checkbox" data-test="select-all" aria-label="Select all drafts and finished campaigns"
            :checked="allPicked" :disabled="!choices.length" @change="toggleAll($event.target.checked)" /></th>
          <th>Name</th><th>Status</th><th>Channels</th><th>Progress</th><th>Created</th><th class="r"><span class="sr">Actions</span></th>
        </tr></thead>
        <TransitionGroup tag="tbody" name="row">
          <tr v-for="c in shown" :key="c.id" :class="{ sel: id === c.id }">
            <td class="hide-s"><input type="checkbox" :checked="picked.has(c.id)" :disabled="!deletable(c)"
              :aria-label="deletable(c) ? `Select ${c.name}` : `${c.name} is live and can't be deleted`" @change="toggle(c.id, $event.target.checked)" /></td>
            <td>
              <a class="cname" :href="`#/campaigns/${c.id}`">{{ c.name }}</a>
              <div class="cmeta"><span class="mono">No. {{ c.id }}</span><span class="only-m"><StatusBadge :status="c.status" /></span></div>
            </td>
            <td class="hide-s"><StatusBadge :status="c.status" /></td>
            <td class="hide-s"><span class="chans">
              <template v-if="c.channels?.includes('sms')"><UiIcon name="phone" :size="15" /><span class="sr">SMS</span></template>
              <template v-if="c.channels?.includes('email')"><UiIcon name="mail" :size="15" /><span class="sr">Email</span></template>
            </span></td>
            <td class="hide-s num">
              <template v-if="c.status === 'draft'"><span class="muted">—</span></template>
              <template v-else>{{ finishedCount(c.totals).toLocaleString('en-US') }} / {{ totalCount(c.totals).toLocaleString('en-US') }}
                <div class="minibar" aria-hidden="true"><span :style="{ width: pct(c.totals) + '%' }" /></div></template>
            </td>
            <td class="hide-s muted num" style="font-size: 13px; white-space: nowrap">{{ formatDay(c.created_at) }}</td>
            <td class="c-acts"><div class="row-acts">
              <a v-if="c.status === 'draft'" class="ibtn" :href="`#/compose/${c.id}`" title="Edit" :aria-label="`Edit: ${c.name}`"><UiIcon name="pencil" :size="15" /></a>
              <a v-else class="ibtn" :href="`#/send/${c.id}`" :title="c.status === 'done' ? 'Results' : 'Live view'" :aria-label="`Open: ${c.name}`"><UiIcon name="activity" :size="15" /></a>
              <button type="button" class="ibtn" title="Duplicate" :aria-label="`Duplicate: ${c.name}`" @click="duplicate(c)"><UiIcon name="copy" :size="15" /></button>
              <button type="button" class="ibtn danger" :disabled="!deletable(c)" :title="deletable(c) ? 'Delete' : 'Live campaigns can’t be deleted'"
                :aria-label="`Delete: ${c.name}`" @click="askDelete([c.id])"><UiIcon name="trash" :size="15" /></button>
            </div></td>
          </tr>
        </TransitionGroup>
      </table>
    </UiCard>

    <UiDrawer :open="!!id && !!detail" :title="openRow?.name ?? (detail ? nameOf(detail) : '')" @close="close">
      <template #kicker><div class="cmeta" style="margin: 0 0 6px"><StatusBadge v-if="detail" :status="detail.status" /><span class="mono">No. {{ id }}</span></div></template>
      <CampaignDetail v-if="detail" :c="detail" />
      <template v-if="detail" #foot>
        <a v-if="detail.status === 'draft'" class="btn btn-s" :href="`#/compose/${id}`"><UiIcon name="pencil" />Edit</a>
        <a v-else class="btn btn-s" :href="`#/send/${id}`"><UiIcon name="activity" />{{ detail.status === 'done' ? 'Results' : 'Live view' }}</a>
        <button type="button" class="btn btn-s" @click="duplicate(detail)"><UiIcon name="copy" />Duplicate</button>
        <button v-if="deletable(detail)" type="button" class="btn btn-g" style="margin-left: auto; color: var(--err)" @click="askDelete([id])"><UiIcon name="trash" />Delete</button>
      </template>
    </UiDrawer>

    <UiModal :open="!!confirm" :title="confirm?.title ?? ''" icon="trash" tone="danger" @close="confirm = null">
      <p>You can undo for a few seconds. Their messages and results are removed too.</p>
      <template #foot>
        <button type="button" class="btn btn-s" data-autofocus @click="confirm = null">Cancel</button>
        <button type="button" class="btn btn-d" data-test="confirm-delete" @click="remove(confirm.ids)">Delete</button>
      </template>
    </UiModal>
  </div>
</template>

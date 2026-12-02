<script setup>
// Audiences: saved segments. Each opens in the same rule chips the composer uses, with a live count.
import { computed, onMounted, ref } from 'vue'
import { api } from '../api.js'
import { useToast } from '../lib/toast.js'
import { workspace } from '../lib/workspace.js'
import UiCard from '../components/ui/UiCard.vue'
import UiIcon from '../components/ui/UiIcon.vue'
import UiModal from '../components/ui/UiModal.vue'
import UiSkeleton from '../components/ui/UiSkeleton.vue'
import UiEmptyState from '../components/ui/UiEmptyState.vue'
import AudienceBuilder from '../components/AudienceBuilder.vue'

const toast = useToast()
const state = ref('loading')
const error = ref('')
const list = ref([])
const sel = ref(null) // { id|null, name, rule, count }
const name = ref('')
const nameError = ref('')
const counting = ref(false)
const staged = ref(false) // chip edits not applied with "Update audience" yet
const confirmDel = ref(false)
const blank = () => ({ conditions: [], channels: ['sms', 'email'], unsupported: [] })
const fmt = (n) => (n ?? 0).toLocaleString('en-US')

async function load() {
  state.value = 'loading'
  try {
    list.value = await api.segments.list()
    workspace.segments = list.value.length
    state.value = 'ready'
  } catch (e) {
    error.value = e.message
    state.value = 'error'
  }
}
onMounted(load)

function open(s) {
  sel.value = s ? { id: s.id, rule: JSON.parse(JSON.stringify(s.rule)), count: s.count } : { id: null, rule: blank(), count: null }
  name.value = s?.name ?? ''
  nameError.value = ''
}

async function recount(rule) {
  counting.value = true
  const s = sel.value // the segment this count belongs to, even if another is opened meanwhile
  try {
    const count = await api.countRule(rule)
    s.rule = rule // only a rule the server accepted replaces the old one (#69)
    s.count = count
  } catch (e) {
    toast?.push({ text: 'This rule is not valid', body: e.message, tone: 'error' })
  } finally {
    counting.value = false
  }
}
const countText = computed(() => {
  const c = sel.value?.count
  return c ? `${fmt(c.total)} people · SMS ${fmt(c.sms)} · Email ${fmt(c.email)}` : 'Update the audience to count it'
})

async function save() {
  nameError.value = ''
  try {
    const s = sel.value.id
      ? await api.segments.update(sel.value.id, name.value.trim(), sel.value.rule)
      : await api.segments.create(name.value.trim(), sel.value.rule)
    toast?.push({ text: `Saved “${s.name}”`, tone: 'ok' })
    await load()
    open(list.value.find((x) => x.id === s.id) ?? s)
  } catch (e) {
    nameError.value = e.code === 'name_taken' ? 'That name is already used.' : e.message
  }
}

const useIt = () => (location.hash = `#/compose/new?segment=${sel.value.id}`)

async function remove() {
  confirmDel.value = false
  try {
    await api.segments.remove(sel.value.id)
    toast?.push({ text: 'Segment deleted', tone: 'ok' })
    sel.value = null
    await load()
  } catch (e) {
    toast?.push({ text: 'Could not delete', body: e.message, tone: 'error' })
  }
}
</script>

<template>
  <div>
    <div class="page-h">
      <div><h1>Audiences</h1><p>Saved segments. Apply one in the composer, or start a campaign from it.</p></div>
      <div class="acts"><button type="button" class="btn btn-p" data-test="new-segment" @click="open(null)"><UiIcon name="plus" />New segment</button></div>
    </div>
    <div class="split">
      <UiCard :pad="false">
        <UiSkeleton v-if="state === 'loading'" :rows="4" style="padding: 16px" />
        <UiEmptyState v-else-if="state === 'error'" tone="error" icon="serverOff" title="Segments could not be loaded" :body="error">
          <button type="button" class="btn btn-s" @click="load"><UiIcon name="refresh" />Try again</button>
        </UiEmptyState>
        <UiEmptyState v-else-if="!list.length" icon="users" title="No segments yet" body="Save an audience from the composer, or build one here." />
        <ul v-else class="list">
          <li v-for="s in list" :key="s.id">
            <button type="button" :data-test="`seg-${s.id}`" :aria-current="sel?.id === s.id" @click="open(s)">
              <span class="t">{{ s.name }}</span>
              <span class="m num">{{ fmt(s.count.total) }} people · SMS {{ fmt(s.count.sms) }} · Email {{ fmt(s.count.email) }}</span>
            </button>
          </li>
        </ul>
      </UiCard>

      <UiCard v-if="sel" :title="sel.id ? 'Edit segment' : 'New segment'" sub="Every condition must hold. Counts respect each person's consent.">
        <div class="stack">
          <div class="field" :class="{ err: !!nameError }">
            <label for="seg-name" class="field-l">Name</label>
            <input id="seg-name" v-model="name" class="input" maxlength="60" :aria-invalid="!!nameError" />
            <p v-if="nameError" class="field-e" data-test="seg-error">{{ nameError }}</p>
          </div>
          <AudienceBuilder :rule="sel.rule" :busy="counting" @apply="recount" @dirty="staged = $event" />
          <p class="seg-count num" data-test="seg-count" aria-live="polite">{{ countText }}</p>
          <p v-if="staged" class="field-h">Update the audience to save.</p>
        </div>
        <template #foot>
          <button type="button" class="btn btn-p" data-test="seg-save" :disabled="!name.trim() || staged" @click="save">Save segment</button>
          <button v-if="sel.id" type="button" class="btn btn-s" data-test="seg-use" @click="useIt">Use in a campaign</button>
          <button v-if="sel.id" type="button" class="btn btn-g" style="margin-left: auto; color: var(--err)" @click="confirmDel = true"><UiIcon name="trash" />Delete</button>
        </template>
      </UiCard>
      <UiCard v-else>
        <UiEmptyState icon="users" title="Pick a segment" body="Or create one from scratch." />
      </UiCard>
    </div>

    <UiModal :open="confirmDel" :title="`Delete “${name}”?`" icon="trash" tone="danger" @close="confirmDel = false">
      <p>Campaigns that already used it keep their audience.</p>
      <template #foot>
        <button type="button" class="btn btn-s" data-autofocus @click="confirmDel = false">Cancel</button>
        <button type="button" class="btn btn-d" @click="remove">Delete</button>
      </template>
    </UiModal>
  </div>
</template>

<style scoped>
.seg-count { margin: 0; padding: 10px 12px; border-radius: var(--r1); background: var(--sunken); font-weight: 600; }
</style>

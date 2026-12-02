<script setup>
// Templates: saved briefs. "Use" opens a new campaign with the brief filled in.
import { onMounted, ref, watch } from 'vue'
import { api } from '../api.js'
import { useToast } from '../lib/toast.js'
import { workspace } from '../lib/workspace.js'
import UiCard from '../components/ui/UiCard.vue'
import UiIcon from '../components/ui/UiIcon.vue'
import UiModal from '../components/ui/UiModal.vue'
import UiSkeleton from '../components/ui/UiSkeleton.vue'
import UiEmptyState from '../components/ui/UiEmptyState.vue'

const toast = useToast()
const state = ref('loading')
const error = ref('')
const list = ref([])
watch(() => list.value.length, (n) => (workspace.templates = n)) // the sidebar count
const form = ref(null) // { id|null, name, brief }
const errors = ref({})
const confirmDel = ref(null)

async function load() {
  state.value = 'loading'
  try {
    list.value = await api.templates.list()
    state.value = 'ready'
  } catch (e) {
    error.value = e.message
    state.value = 'error'
  }
}
onMounted(load)

const edit = (t) => {
  form.value = t ? { ...t } : { id: null, name: '', brief: '' }
  errors.value = {}
}
const use = (t) => (location.hash = `#/compose/new?template=${t.id}`)

async function save() {
  errors.value = {}
  const f = form.value
  try {
    const t = f.id ? await api.templates.update(f.id, f.name.trim(), f.brief.trim()) : await api.templates.create(f.name.trim(), f.brief.trim())
    toast?.push({ text: `Saved “${t.name}”`, tone: 'ok' })
    form.value = null
    list.value = f.id ? list.value.map((x) => (x.id === t.id ? t : x)) : [...list.value, t]
  } catch (e) {
    errors.value = Object.fromEntries((e.details ?? [{ path: 'brief', msg: e.message }]).map((d) => [d.path, d.msg]))
  }
}

async function remove(t) {
  confirmDel.value = null
  try {
    await api.templates.remove(t.id)
    list.value = list.value.filter((x) => x.id !== t.id)
    toast?.push({ text: 'Template deleted', tone: 'ok' })
  } catch (e) {
    toast?.push({ text: 'Could not delete', body: e.message, tone: 'error' })
  }
}
</script>

<template>
  <div>
    <div class="page-h">
      <div><h1>Templates</h1><p>Briefs you reuse. Pick one, adjust it, and Claude writes the rest.</p></div>
      <div class="acts"><button type="button" class="btn btn-p" data-test="new-template" @click="edit(null)"><UiIcon name="plus" />New template</button></div>
    </div>
    <UiCard :pad="false">
      <UiSkeleton v-if="state === 'loading'" :rows="4" style="padding: 16px" />
      <UiEmptyState v-else-if="state === 'error'" tone="error" icon="serverOff" title="Templates could not be loaded" :body="error">
        <button type="button" class="btn btn-s" @click="load"><UiIcon name="refresh" />Try again</button>
      </UiEmptyState>
      <UiEmptyState v-else-if="!list.length" icon="template" title="No templates yet" body="Save a brief you send often." />
      <div v-for="t in list" v-else :key="t.id" class="tpl">
        <div class="tpl-ic" aria-hidden="true"><UiIcon name="template" :size="18" /></div>
        <div style="min-width: 0"><h3>{{ t.name }}</h3><p>{{ t.brief }}</p></div>
        <div class="row-acts">
          <button type="button" class="btn btn-sm btn-s" :data-test="`use-${t.id}`" @click="use(t)">Use this template</button>
          <button type="button" class="ibtn" :aria-label="`Edit: ${t.name}`" @click="edit(t)"><UiIcon name="pencil" :size="15" /></button>
          <button type="button" class="ibtn danger" :aria-label="`Delete: ${t.name}`" @click="confirmDel = t"><UiIcon name="trash" :size="15" /></button>
        </div>
      </div>
    </UiCard>

    <UiModal :open="!!form" :title="form?.id ? 'Edit template' : 'New template'" icon="template" tone="accent" @close="form = null">
      <div v-if="form" class="stack">
        <div class="field" :class="{ err: !!errors.name }">
          <label for="tpl-name" class="field-l">Name</label>
          <input id="tpl-name" v-model="form.name" class="input" maxlength="60" data-autofocus />
          <p v-if="errors.name" class="field-e">{{ errors.name }}</p>
        </div>
        <div class="field" :class="{ err: !!errors.brief }">
          <label for="tpl-brief" class="field-l">Brief</label>
          <textarea id="tpl-brief" v-model="form.brief" class="input" rows="5" maxlength="2000" />
          <p v-if="errors.brief" class="field-e">{{ errors.brief }}</p>
          <p v-else class="field-h">{{ form.brief.length }}/2000</p>
        </div>
      </div>
      <template #foot>
        <button type="button" class="btn btn-s" @click="form = null">Cancel</button>
        <button type="button" class="btn btn-p" data-test="tpl-save" :disabled="!form?.name.trim() || !form?.brief.trim()" @click="save">Save template</button>
      </template>
    </UiModal>

    <UiModal :open="!!confirmDel" :title="`Delete “${confirmDel?.name}”?`" icon="trash" tone="danger" @close="confirmDel = null">
      <p>Campaigns started from it are not affected.</p>
      <template #foot>
        <button type="button" class="btn btn-s" data-autofocus @click="confirmDel = null">Cancel</button>
        <button type="button" class="btn btn-d" @click="remove(confirmDel)">Delete</button>
      </template>
    </UiModal>
  </div>
</template>

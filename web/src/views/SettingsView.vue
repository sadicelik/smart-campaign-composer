<script setup>
// Settings: the workspace name and who messages come from. Sending rules are read-only and
// come from the server's own constants, so this page cannot drift from what the code does.
import { computed, onMounted, ref } from 'vue'
import { api } from '../api.js'
import { useToast } from '../lib/toast.js'
import { workspace } from '../lib/workspace.js'
import UiCard from '../components/ui/UiCard.vue'
import UiIcon from '../components/ui/UiIcon.vue'
import UiSkeleton from '../components/ui/UiSkeleton.vue'
import UiEmptyState from '../components/ui/UiEmptyState.vue'

const toast = useToast()
const state = ref('loading')
const error = ref('')
const form = ref({})
const rules = ref({})
const errors = ref({})
const saving = ref(false)

async function load() {
  state.value = 'loading'
  try {
    const r = await api.settings.get()
    form.value = { ...r.settings }
    rules.value = r.rules
    state.value = 'ready'
  } catch (e) {
    error.value = e.message
    state.value = 'error'
  }
}
onMounted(load)

async function save() {
  saving.value = true
  errors.value = {}
  const { workspace_name, sms_sender, email_from_name, email_from_address } = form.value
  try {
    const r = await api.settings.put({ workspace_name, sms_sender, email_from_name, email_from_address })
    form.value = { ...r.settings }
    workspace.name = r.settings.workspace_name
    toast?.push({ text: 'Settings saved', body: 'New campaigns send as these. Approved ones keep what they had.', tone: 'ok' })
  } catch (e) {
    errors.value = Object.fromEntries((e.details ?? []).map((d) => [d.path, d.msg]))
    if (!e.details) toast?.push({ text: 'Could not save', body: e.message, tone: 'error' })
  } finally {
    saving.value = false
  }
}

const ruleRows = computed(() => {
  const r = rules.value
  return [
    ['Rate limit', `${r.rate_per_channel} messages per second per channel`],
    ['Retries', `${r.retry}, up to ${r.max_attempts} attempts`],
    ['Duplicates', `Never: ${r.dedup}`],
    ['Scheduling', r.schedule_window],
    ['Limits', `SMS ${r.sms_max} characters · subject ${r.subject_max} · body ${r.body_max}`],
  ]
})
</script>

<template>
  <div>
    <div class="page-h"><div><h1>Settings</h1><p>Workspace and sending preferences.</p></div></div>
    <UiSkeleton v-if="state === 'loading'" :rows="6" />
    <UiEmptyState v-else-if="state === 'error'" tone="error" icon="serverOff" title="Settings could not be loaded" :body="error">
      <button type="button" class="btn btn-s" @click="load"><UiIcon name="refresh" />Try again</button>
    </UiEmptyState>
    <div v-else class="settings">
      <UiCard title="Workspace and sender" sub="Messages carry these. A campaign keeps the values it had when you approved it.">
        <form class="stack" @submit.prevent="save">
          <div class="field" :class="{ err: !!errors.workspace_name }">
            <label for="set-ws" class="field-l">Workspace name</label>
            <input id="set-ws" v-model="form.workspace_name" class="input" maxlength="60" />
            <p v-if="errors.workspace_name" class="field-e" data-test="err-workspace_name">{{ errors.workspace_name }}</p>
          </div>
          <div class="field" :class="{ err: !!errors.sms_sender }">
            <label for="set-sms" class="field-l">SMS sender name</label>
            <input id="set-sms" v-model="form.sms_sender" class="input" maxlength="11" />
            <p v-if="errors.sms_sender" class="field-e" data-test="err-sms_sender">{{ errors.sms_sender }}</p>
            <p v-else class="field-h">3 to 11 letters, digits or spaces, starting with a letter.</p>
          </div>
          <div class="row2">
            <div class="field" :class="{ err: !!errors.email_from_name }">
              <label for="set-from-name" class="field-l">Email from name</label>
              <input id="set-from-name" v-model="form.email_from_name" class="input" maxlength="60" />
              <p v-if="errors.email_from_name" class="field-e" data-test="err-email_from_name">{{ errors.email_from_name }}</p>
            </div>
            <div class="field" :class="{ err: !!errors.email_from_address }">
              <label for="set-from" class="field-l">Email from address</label>
              <input id="set-from" v-model="form.email_from_address" class="input" type="email" />
              <p v-if="errors.email_from_address" class="field-e" data-test="err-email_from_address">{{ errors.email_from_address }}</p>
              <p v-else class="field-h">An example.com address: nothing reaches a real inbox.</p>
            </div>
          </div>
          <div><button type="button" class="btn btn-p" data-test="save-settings" :disabled="saving" @click="save">{{ saving ? 'Saving…' : 'Save' }}</button></div>
        </form>
      </UiCard>
      <UiCard title="Sending rules" sub="Fixed in the system; shown here so you know what happens.">
        <dl class="dl" data-test="rules">
          <template v-for="[k, v] in ruleRows" :key="k"><dt>{{ k }}</dt><dd>{{ v }}</dd></template>
        </dl>
      </UiCard>
    </div>
  </div>
</template>

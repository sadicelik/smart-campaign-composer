<script setup>
// Edits an audience rule as rows of conditions joined by AND. Edits stay local until
// "Update audience"; the server validates again and recounts.
import { computed, ref, watch } from 'vue'
import UiIcon from './ui/UiIcon.vue'
import { LANG_NAME } from '../lib/campaign.js'

const props = defineProps({ rule: Object, disabled: Boolean, busy: Boolean })
const emit = defineEmits(['apply', 'dirty'])

// The seeded cities (internal/store/seed.go), offered as toggles. A city Claude chose
// outside this list still shows, selected, so applying never drops it.
const CITIES = ['İstanbul', 'Ankara', 'İzmir', 'Bursa', 'Antalya', 'Adana', 'Konya', 'Gaziantep', 'Eskişehir', 'Trabzon', 'Muğla', 'Iğdır']
const EVENTS = { cart_add: 'added to cart', purchase: 'purchased', product_view: 'viewed a product' }
const EVENT_BASE = { cart_add: 'add to cart', purchase: 'purchase', product_view: 'view a product' } // after "did not", as internal/audience/describe.go
const MIN_AGE = 13, MAX_AGE = 120, MIN_DAYS = 1, MAX_DAYS = 365 // internal/audience/rule.go

const draft = ref(clone(props.rule))
// By content, not reference: every server reply is a new object, and unapplied edits must survive it (#65).
watch(() => JSON.stringify(props.rule), () => (draft.value = clone(props.rule)))
function clone(r) {
  return JSON.parse(JSON.stringify(r ?? { conditions: [], channels: [], unsupported: [] }))
}

const keyOf = (c) => (c.event ? 'Activity' : { city: 'City', age: 'Age', language: 'Language' }[c.field] ?? c.field)
const picked = (c) => (Array.isArray(c.value) ? c.value : c.value ? [c.value] : [])
const cityChoices = (c) => [...CITIES, ...picked(c).filter((x) => !CITIES.includes(x))]
// Toggles a city or language. One value is "eq", more are "in": both shapes the whitelist
// accepts. Languages keep the whitelist's order, so the same choice always compares equal.
function toggle(c, v, order) {
  const now = picked(c)
  let next = now.includes(v) ? now.filter((x) => x !== v) : [...now, v]
  if (order) next = order.filter((x) => next.includes(x))
  Object.assign(c, next.length === 1 ? { op: 'eq', value: next[0] } : { op: 'in', value: next })
}
// Switching between one age and a range keeps the number already typed.
function setAgeOp(c, op) {
  const first = Array.isArray(c.value) ? c.value[0] : c.value
  c.value = op === 'between' ? [first, Math.max(first, Array.isArray(c.value) ? c.value[1] : first)] : first
  c.op = op
}
const ageOK = (a) => Number.isInteger(a) && a >= MIN_AGE && a <= MAX_AGE

// The checks the server makes, said before the click.
function problem(c) {
  if (c.field === 'city' && !picked(c).length) return 'Pick at least one city.'
  if (c.field === 'language' && !picked(c).length) return 'Pick at least one language.'
  if (c.field === 'age') {
    const v = c.op === 'between' ? c.value : [c.value]
    if (!v.every(ageOK)) return `Ages run from ${MIN_AGE} to ${MAX_AGE}.`
    if (c.op === 'between' && v[0] > v[1]) return 'The first age must not be above the second.'
  }
  if (c.event && !(Number.isInteger(c.within_days) && c.within_days >= MIN_DAYS && c.within_days <= MAX_DAYS)) {
    return `Days run from ${MIN_DAYS} to ${MAX_DAYS}.`
  }
  return ''
}

// Names a condition for its remove button, so a screen reader hears which one goes.
function describe(c) {
  if (c.event) {
    const what = c.op === 'did_not' ? `did not ${EVENT_BASE[c.event] ?? c.event}` : (EVENTS[c.event] ?? c.event)
    return `${what} in the last ${c.within_days} days`
  }
  if (c.field === 'city') return `city ${c.op === 'in' ? 'is one of' : 'is'} ${picked(c).join(', ')}`
  if (c.field === 'age') return c.op === 'between' ? `age ${c.value[0]} to ${c.value[1]}` : `age ${c.op === 'gte' ? 'at least' : 'at most'} ${c.value}`
  if (c.field === 'language') return `language ${c.op === 'in' ? 'is one of' : 'is'} ${picked(c).map((l) => LANG_NAME[l] ?? l).join(', ')}`
  return `${c.field} ${c.op}`
}

// New conditions start at a sensible value, in the shapes internal/audience/rule.go accepts.
const ADD = {
  City: () => ({ field: 'city', op: 'in', value: [] }),
  Age: () => ({ field: 'age', op: 'between', value: [25, 40] }),
  Language: () => ({ field: 'language', op: 'eq', value: 'tr' }),
  Activity: () => ({ event: 'purchase', op: 'did', within_days: 30 }),
}
const has = (k) => k !== 'Activity' && draft.value.conditions.some((c) => keyOf(c) === k)
const add = (k) => draft.value.conditions.push(ADD[k]())

function toggleChannel(ch) {
  const s = new Set(draft.value.channels)
  s.has(ch) ? s.delete(ch) : s.add(ch)
  draft.value.channels = ['sms', 'email'].filter((c) => s.has(c))
}

const invalid = computed(() => draft.value.conditions.some((c) => problem(c)) || !draft.value.channels.length)
const reset = () => (draft.value = clone(props.rule))
const dirty = computed(() => JSON.stringify(draft.value) !== JSON.stringify(props.rule))
// Parents block Approve and saving a segment while edits here are staged.
watch(dirty, (d) => emit('dirty', d), { immediate: true })
</script>

<template>
  <div class="builder">
    <div class="conds">
      <div class="chan" role="group" aria-label="Send by">
        <div class="cond-k">Send by</div>
        <div class="cond-v">
          <button v-for="ch in ['sms', 'email']" :key="ch" type="button" class="tog" :data-test="`channel-${ch}`" :disabled="disabled"
            :aria-pressed="draft.channels.includes(ch)" @click="toggleChannel(ch)">
            <UiIcon :name="ch === 'sms' ? 'phone' : 'mail'" :size="13" />{{ ch === 'sms' ? 'SMS' : 'Email' }}</button>
          <p v-if="!draft.channels.length" class="cond-err" role="alert">Pick at least one channel.</p>
        </div>
      </div>
      <template v-for="(c, i) in draft.conditions" :key="i">
        <div v-if="i" class="and">AND</div>
        <div class="cond" role="group" :aria-label="keyOf(c)">
          <div class="cond-k">{{ keyOf(c) }}</div>
          <div class="cond-v">
            <template v-if="c.field === 'city'">
              <button v-for="city in cityChoices(c)" :key="city" type="button" class="tog" :disabled="disabled"
                :aria-pressed="picked(c).includes(city)" @click="toggle(c, city)">{{ city }}</button>
            </template>
            <template v-else-if="c.field === 'age'">
              <select class="select sm" aria-label="Age rule" :value="c.op" :disabled="disabled" @change="setAgeOp(c, $event.target.value)">
                <option value="gte">at least</option>
                <option value="lte">at most</option>
                <option value="between">between</option>
              </select>
              <template v-if="c.op === 'between'">
                <input v-model.number="c.value[0]" class="input sm n num" type="number" :min="MIN_AGE" :max="MAX_AGE" aria-label="Minimum age" :disabled="disabled" />
                <span class="muted">and</span>
                <input v-model.number="c.value[1]" class="input sm n num" type="number" :min="MIN_AGE" :max="MAX_AGE" aria-label="Maximum age" :disabled="disabled" />
              </template>
              <input v-else v-model.number="c.value" class="input sm n num" type="number" :min="MIN_AGE" :max="MAX_AGE" aria-label="Age" :disabled="disabled" />
            </template>
            <template v-else-if="c.field === 'language'">
              <button v-for="(name, l) in LANG_NAME" :key="l" type="button" class="tog" :disabled="disabled"
                :aria-pressed="picked(c).includes(l)" @click="toggle(c, l, Object.keys(LANG_NAME))">{{ name }}</button>
            </template>
            <template v-else-if="c.event">
              <select v-model="c.op" class="select sm" aria-label="Did or did not" :disabled="disabled">
                <option value="did">did</option>
                <option value="did_not">did not</option>
              </select>
              <select v-model="c.event" class="select sm" aria-label="Event" :disabled="disabled">
                <option v-for="(label, key) in EVENTS" :key="key" :value="key">{{ c.op === 'did_not' ? EVENT_BASE[key] : label }}</option>
              </select>
              <span class="grp"><span class="muted">in the last</span>
                <input v-model.number="c.within_days" class="input sm n num" type="number" :min="MIN_DAYS" :max="MAX_DAYS" aria-label="Days" :disabled="disabled" />
                <span class="muted">days</span></span>
            </template>
            <p v-if="problem(c)" class="cond-err" role="alert">{{ problem(c) }}</p>
          </div>
          <button v-if="!disabled" type="button" class="ibtn danger remove" :aria-label="'Remove condition: ' + describe(c)"
            :title="'Remove condition'" @click="draft.conditions.splice(i, 1)"><UiIcon name="x" :size="15" /></button>
        </div>
      </template>
      <p v-if="!draft.conditions.length" class="everyone muted">Everyone in the database, no conditions yet.</p>
    </div>
    <div v-if="!disabled" class="add-row">
      <span class="muted add-l">Add:</span>
      <button v-for="k in Object.keys(ADD)" :key="k" type="button" class="btn btn-s btn-sm" :disabled="has(k)" @click="add(k)">
        <UiIcon name="plus" :size="14" />{{ k }}</button>
    </div>
    <div v-if="!disabled && dirty" class="actions">
      <button type="button" class="btn btn-g btn-sm" :disabled="busy" @click="reset">Reset changes</button>
      <button type="button" class="btn btn-p btn-sm" :disabled="busy || invalid" @click="emit('apply', draft)">Update audience</button>
    </div>
  </div>
</template>

<style scoped>
.chan { display: grid; grid-template-columns: 110px minmax(0, 1fr) 32px; gap: var(--s3); align-items: start; padding-bottom: var(--s3); border-bottom: 1px solid var(--line); }
.cond-k { padding-top: 4px; }
@media (max-width: 600px) { .chan, .cond { grid-template-columns: minmax(0, 1fr) 32px; } .chan .cond-k, .cond .cond-k { grid-column: 1 / -1; padding-top: 0; } }
.tog { display: inline-flex; align-items: center; gap: 6px; }
.tog:disabled { cursor: not-allowed; opacity: .6; }
.grp { display: inline-flex; gap: var(--s2); align-items: center; white-space: nowrap; }
.everyone { margin: 0; padding: var(--s3) 0; font-size: 13.5px; }
.add-l { font-size: 13px; align-self: center; }
.actions { display: flex; gap: var(--s2); justify-content: flex-end; padding-top: var(--s3); margin-top: var(--s3); border-top: 1px solid var(--line); }
</style>

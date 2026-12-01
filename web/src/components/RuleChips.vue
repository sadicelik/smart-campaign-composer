<script setup>
// Editable view of the audience rule. Edits stay local until "Update audience";
// the server validates and recounts.
import { reactive, ref, watch } from 'vue'

const props = defineProps({ rule: Object, disabled: Boolean, busy: Boolean })
const emit = defineEmits(['apply', 'dirty'])

const draft = ref(clone(props.rule))
// Conditions read as sentences; the one being edited shows its controls. Kept outside the
// condition objects, because the server rejects unknown fields.
const editing = reactive(new WeakSet())
watch(() => props.rule, (r) => (draft.value = clone(r)))

function clone(r) {
  return JSON.parse(JSON.stringify(r ?? { conditions: [], channels: [], unsupported: [] }))
}

const eventNames = { cart_add: 'added to cart', purchase: 'purchased', product_view: 'viewed a product' }
const eventBase = { cart_add: 'add to cart', purchase: 'purchase', product_view: 'view a product' } // after "did not", as internal/audience/describe.go
const toggleChannel = (ch) => {
  const s = new Set(draft.value.channels)
  s.has(ch) ? s.delete(ch) : s.add(ch)
  draft.value.channels = ['sms', 'email'].filter((c) => s.has(c))
}
const cityList = (c) => (Array.isArray(c.value) ? c.value.join(', ') : c.value)
const setCity = (c, text) => {
  c.value = c.op === 'in' ? text.split(',').map((s) => s.trim()).filter(Boolean) : text
}
// Names a condition for its remove button, so a screen reader hears which one goes.
function describe(c) {
  if (c.event) {
    const what = c.op === 'did_not' ? `did not ${eventBase[c.event] ?? c.event}` : (eventNames[c.event] ?? c.event)
    return `${what} in the last ${c.within_days} days`
  }
  if (c.field === 'city') return `city ${c.op === 'in' ? 'is one of' : 'is'} ${cityList(c)}`
  if (c.field === 'age') return c.op === 'between' ? `age ${c.value[0]} to ${c.value[1]}` : `age ${c.op === 'gte' ? 'at least' : 'at most'} ${c.value}`
  if (c.field === 'language') return `language is ${c.value === 'tr' ? 'Turkish' : 'English'}`
  return `${c.field} ${c.op}`
}
// Conditions a marketer can add, in the shapes internal/audience/rule.go accepts.
// Fields start blank or at a sensible default; "Update audience" sends them to the server, which validates.
const addable = {
  city_eq: { label: 'city is…', make: () => ({ field: 'city', op: 'eq', value: '' }) },
  city_in: { label: 'city is one of…', make: () => ({ field: 'city', op: 'in', value: [] }) },
  age_gte: { label: 'age at least…', make: () => ({ field: 'age', op: 'gte', value: 18 }) },
  age_lte: { label: 'age at most…', make: () => ({ field: 'age', op: 'lte', value: 65 }) },
  age_between: { label: 'age between…', make: () => ({ field: 'age', op: 'between', value: [18, 65] }) },
  language: { label: 'language is…', make: () => ({ field: 'language', op: 'eq', value: 'tr' }) },
  event: { label: 'did or did not do something…', make: () => ({ event: 'cart_add', op: 'did', within_days: 30 }) },
}
function addCondition(e) {
  const kind = addable[e.target.value]
  e.target.value = ''
  if (!kind) return
  draft.value.conditions.push(kind.make())
  editing.add(draft.value.conditions.at(-1))
}
const reset = () => (draft.value = clone(props.rule))
const dirty = () => JSON.stringify(draft.value) !== JSON.stringify(props.rule)
// The composer blocks Approve while edits here are staged and not yet applied.
watch(dirty, (d) => emit('dirty', d), { immediate: true })
</script>

<template>
  <section class="rule" aria-label="Audience rule">
    <ul class="chips">
      <li v-for="(c, i) in draft.conditions" :key="i" class="chip" :class="{ open: editing.has(c) }">
        <template v-if="!editing.has(c)">
          <button v-if="!disabled" type="button" class="say" :aria-label="'Edit condition: ' + describe(c)" @click="editing.add(c)">{{ describe(c) }}</button>
          <span v-else class="say">{{ describe(c) }}</span>
        </template>
        <template v-else-if="c.event">
          <select v-model="c.op" :disabled="disabled" aria-label="Did or did not">
            <option value="did">did</option>
            <option value="did_not">did not</option>
          </select>
          <select v-model="c.event" :disabled="disabled" aria-label="Event">
            <option v-for="(label, key) in eventNames" :key="key" :value="key">{{ label }}</option>
          </select>
          <span>in the last</span>
          <input v-model.number="c.within_days" type="number" min="1" max="365" :disabled="disabled" aria-label="Days" class="num" />
          <span>days</span>
        </template>
        <template v-else-if="c.field === 'city'">
          <span>city {{ c.op === 'in' ? 'is one of' : 'is' }}</span>
          <input :value="cityList(c)" :disabled="disabled" aria-label="City" @input="setCity(c, $event.target.value)" />
        </template>
        <template v-else-if="c.field === 'age'">
          <span>age</span>
          <template v-if="c.op === 'between'">
            <input v-model.number="c.value[0]" type="number" class="num" :disabled="disabled" aria-label="Minimum age" />
            <span>to</span>
            <input v-model.number="c.value[1]" type="number" class="num" :disabled="disabled" aria-label="Maximum age" />
          </template>
          <template v-else>
            <span>{{ c.op === 'gte' ? 'at least' : 'at most' }}</span>
            <input v-model.number="c.value" type="number" class="num" :disabled="disabled" aria-label="Age" />
          </template>
        </template>
        <template v-else-if="c.field === 'language'">
          <span>language is</span>
          <select v-model="c.value" :disabled="disabled" aria-label="Language">
            <option value="tr">Turkish</option>
            <option value="en">English</option>
          </select>
        </template>
        <button v-if="editing.has(c) && !disabled" type="button" class="link done" @click="editing.delete(c)">Done</button>
        <button v-if="!disabled" type="button" class="remove" :aria-label="'Remove condition: ' + describe(c)"
          @click="draft.conditions.splice(i, 1)"><svg viewBox="0 0 16 16" width="14" height="14" aria-hidden="true"><path d="m4 4 8 8M12 4l-8 8" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" /></svg></button>
      </li>
      <li v-if="!draft.conditions.length" class="everyone">Everyone in the database</li>
    </ul>
    <select v-if="!disabled" class="add" aria-label="Add condition" data-test="add-condition" @change="addCondition">
      <option value="">+ Add condition</option>
      <option v-for="(k, key) in addable" :key="key" :value="key">{{ k.label }}</option>
    </select>
    <fieldset class="channels" :disabled="disabled">
      <legend>Send by</legend>
      <label><input type="checkbox" :checked="draft.channels.includes('sms')" @change="toggleChannel('sms')" /> SMS</label>
      <label><input type="checkbox" :checked="draft.channels.includes('email')" @change="toggleChannel('email')" /> Email</label>
    </fieldset>
    <div v-if="!disabled && dirty()" class="actions">
      <button type="button" class="secondary" :disabled="busy" @click="emit('apply', draft)">Update audience</button>
      <button type="button" class="link" :disabled="busy" @click="reset">Reset changes</button>
    </div>
  </section>
</template>

<style scoped>
.rule { display: grid; gap: 12px; }
.chips { list-style: none; margin: 0; padding: 0; display: grid; gap: 8px; }
.chips { display: flex; flex-wrap: wrap; }
/* A condition reads as a sentence on a pill; clicking it opens the controls in place. */
.chip { display: flex; align-items: center; gap: 2px; padding: 0 4px 0 14px; border-radius: 999px; background: var(--sunken); border: 1px solid var(--line); font-weight: 500; font-size: 13.5px; }
.chip.open { flex-basis: 100%; flex-wrap: wrap; gap: 6px; padding: 8px 8px 8px 14px; border-radius: 14px; background: var(--panel); box-shadow: inset 0 0 0 1.5px var(--ink); font-weight: 400; }
.say { border: 0; background: none; padding: 8px 0; font: inherit; color: var(--ink); cursor: pointer; text-align: left; border-radius: 0; }
button.say:hover { background: none; text-decoration: underline; text-underline-offset: 3px; }
.done { font-size: 14px; margin-left: auto; }
.chip.open .done + .remove { margin-left: 0; }
.chip input, .chip select { font: inherit; padding: 4px 8px; border: 1px solid var(--line); border-radius: 6px; background: var(--field); }
.chip input.num { width: 64px; }
.remove { margin-left: auto; flex: none; display: inline-grid; place-items: center; border: 0; background: none; line-height: 1; color: var(--muted); cursor: pointer; padding: 0; width: 36px; height: 36px; border-radius: 50%; }
.remove:hover:not(:disabled) { color: var(--error); background: var(--error-bg); }
.actions { display: flex; gap: 12px; align-items: center; }
.add { justify-self: start; font: 500 13.5px var(--body); padding: 8px 14px; border: 1.5px dashed var(--line); border-radius: 999px; background: transparent; color: var(--ink); cursor: pointer; }
.everyone { color: var(--muted); }
.channels { border: 0; padding: 0; margin: 0; display: flex; gap: 16px; align-items: center; }
.channels legend { float: left; margin-right: 8px; color: var(--muted); }
</style>

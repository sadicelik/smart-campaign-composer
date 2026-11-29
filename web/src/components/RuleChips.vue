<script setup>
// Editable view of the audience rule. Edits stay local until "Update audience";
// the server validates and recounts.
import { ref, watch } from 'vue'

const props = defineProps({ rule: Object, disabled: Boolean, busy: Boolean })
const emit = defineEmits(['apply'])

const draft = ref(clone(props.rule))
watch(() => props.rule, (r) => (draft.value = clone(r)))

function clone(r) {
  return JSON.parse(JSON.stringify(r ?? { conditions: [], channels: [], unsupported: [] }))
}

const eventNames = { cart_add: 'added to cart', purchase: 'purchased', product_view: 'viewed a product' }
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
  if (c.event) return `${c.op === 'did_not' ? 'did not' : 'did'} ${eventNames[c.event] ?? c.event} in the last ${c.within_days} days`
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
  if (kind) draft.value.conditions.push(kind.make())
}
const reset = () => (draft.value = clone(props.rule))
const dirty = () => JSON.stringify(draft.value) !== JSON.stringify(props.rule)
</script>

<template>
  <section class="rule" aria-label="Audience rule">
    <ul class="chips">
      <li v-for="(c, i) in draft.conditions" :key="i" class="chip">
        <template v-if="c.event">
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
        <button v-if="!disabled" type="button" class="remove" :aria-label="'Remove condition: ' + describe(c)"
          @click="draft.conditions.splice(i, 1)">×</button>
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
.chip {
  display: flex; flex-wrap: wrap; align-items: center; gap: 6px; padding: 6px 8px 6px 10px;
  border: 1px solid var(--line); border-radius: 4px; background: var(--panel);
}
.chip input, .chip select { font: inherit; padding: 2px 6px; border: 1px solid var(--line); border-radius: 4px; background: var(--paper); }
.chip input.num { width: 64px; }
.remove { margin-left: auto; border: 0; background: none; font-size: 18px; line-height: 1; color: var(--muted); cursor: pointer; padding: 2px 6px; min-width: 28px; min-height: 28px; }
.remove:hover { color: var(--error); }
.actions { display: flex; gap: 12px; align-items: center; }
.add { justify-self: start; font: inherit; padding: 4px 8px; border: 1px solid var(--line); border-radius: 4px; background: var(--panel); color: var(--ink); cursor: pointer; }
.everyone { color: var(--muted); }
.channels { border: 0; padding: 0; margin: 0; display: flex; gap: 16px; align-items: center; }
.channels legend { float: left; margin-right: 8px; color: var(--muted); }
</style>

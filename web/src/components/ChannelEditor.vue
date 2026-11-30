<script setup>
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch, watchEffect } from 'vue'
import { MAX, encoding, expandedLength, localErrors } from '../lib/sms.js'

const props = defineProps({
  id: String,
  label: String,
  kind: String, // 'sms' | 'subject' | 'body'
  modelValue: { type: String, default: '' },
  longest: { type: Object, default: () => ({}) },
  serverErrors: { type: Array, default: () => [] },
  streaming: Boolean,
  locked: Boolean, // read-only copy of A in an A/B variant
  compare: { type: String, default: undefined }, // A's version of this element, shown while editing B
})
const emit = defineEmits(['update:modelValue', 'validity'])

const max = computed(() => MAX[props.kind])
const length = computed(() => expandedLength(props.modelValue, props.longest))
const enc = computed(() => (props.kind === 'sms' ? encoding(props.modelValue) : null))
const errors = computed(() => {
  const local = props.streaming ? [] : localErrors(props.modelValue, max.value, props.longest)
  // The server repeats the same checks in its own words; show the instant local
  // messages when there are any, and the server's only for what it alone checks (links, markup).
  return local.length ? local : props.serverErrors
})
const invalid = computed(() => errors.value.length > 0)
watchEffect(() => emit('validity', !invalid.value))

// Fill of the limit ruler under the field, capped at 100%.
const fill = computed(() => Math.min(100, (length.value / max.value) * 100))
// Where a UCS-2 SMS spills into its next billed part (70 for one part, then 67 per part), as % of the limit.
const ticks = computed(() => (enc.value?.enc === 'UCS-2' ? [70, 134].filter((t) => t < max.value).map((t) => (t / max.value) * 100) : []))
const multi = computed(() => (enc.value?.segments ?? 1) > 1)

// A subject is one line of text that may wrap on a phone; the field grows to fit it instead of clipping (#48).
const box = ref(null)
const fit = () => {
  const el = box.value
  if (props.kind !== 'subject' || !el) return
  el.style.height = 'auto'
  el.style.height = el.scrollHeight + 'px'
}
watch(() => props.modelValue, () => nextTick(fit))
let observer
onMounted(() => {
  fit()
  if (props.kind === 'subject' && typeof ResizeObserver !== 'undefined') {
    observer = new ResizeObserver(fit) // re-fit when the width changes (rotation, column reflow)
    observer.observe(box.value)
  }
})
onBeforeUnmount(() => observer?.disconnect())
</script>

<template>
  <div class="editor" :class="[kind, { invalid, locked }]">
    <div class="head">
      <label :for="id">{{ label }}<span v-if="locked" class="same"> · same as A</span></label>
      <span data-test="counter" class="counter" :class="{ over: length > max }" :title="enc ? `${enc.enc} encoding` : undefined">
        {{ length }}/{{ max }}<template v-if="enc"> · {{ enc.segments }} SMS part{{ enc.segments === 1 ? '' : 's' }}<template v-if="enc.enc === 'UCS-2' && enc.segments > 1"> of 67</template></template>
      </span>
    </div>
    <p v-if="compare !== undefined" class="compare" data-test="compare"><span>A:</span> {{ compare }}</p>
    <textarea
      :id="id"
      ref="box"
      :class="{ fit: kind === 'subject' }"
      :value="modelValue"
      :rows="kind === 'body' ? 7 : kind === 'sms' ? 3 : 1"
      :readonly="streaming || locked"
      :aria-invalid="invalid ? 'true' : 'false'"
      :aria-describedby="invalid ? id + '-err' : undefined"
      @input="emit('update:modelValue', $event.target.value)"
    />
    <div v-if="kind !== 'body'" class="ruler" aria-hidden="true">
      <span class="fill" :style="{ width: fill + '%' }" :class="{ over: length > max, multi }" data-test="ruler-fill" />
      <i v-for="t in ticks" :key="t" class="tick" :style="{ left: t + '%' }" data-test="ruler-tick" />
    </div>
    <p v-if="enc && enc.enc === 'UCS-2' && enc.segments > 1" class="hint" data-test="parts-hint">
      Letters such as ş, ğ and ı switch the SMS to the longer encoding: 67 characters per part once split, so it is sent as {{ enc.segments }} parts.
    </p>
    <ul v-if="invalid" :id="id + '-err'" class="errors">
      <li v-for="e in errors" :key="e">{{ e }}</li>
    </ul>
  </div>
</template>

<style scoped>
.editor { display: grid; gap: 6px; }
.compare { margin: 0; color: var(--muted); font-size: 14px; white-space: pre-wrap; }
.compare span { font-weight: 600; }
.locked textarea { opacity: 0.6; cursor: not-allowed; }
.same { font-weight: normal; color: var(--muted); }
.head { display: flex; justify-content: space-between; align-items: baseline; gap: 12px; }
label { font: 700 15px var(--head); }
.counter { color: var(--muted); font: 500 13px var(--mono); font-variant-numeric: tabular-nums; }
.counter.over { color: var(--error); font-weight: 600; }
textarea {
  width: 100%; resize: vertical; font: inherit; line-height: 1.5; padding: 12px 14px;
  border: 1px solid var(--line); border-radius: 6px; background: var(--field); color: var(--ink);
}
textarea[readonly] { color: var(--muted); }
textarea.fit { resize: none; overflow: hidden; }
.invalid textarea { border-color: var(--error); }
textarea:focus { border-color: var(--ink); outline: none; }
.ruler { position: relative; height: 6px; background: var(--cream-2); border-radius: 999px; overflow: hidden; }
.ruler .fill { display: block; height: 100%; background: var(--ink); transition: width 0.15s; } /* neutral ink: aqua is kept for finished fills */
.ruler .fill.multi { background: var(--warn); } /* past one billed part: the SMS costs more */
.ruler .fill.over { background: var(--error); }
.ruler .tick { position: absolute; top: 0; bottom: 0; width: 2px; margin-left: -1px; background: var(--panel); }
.hint { margin: 0; color: var(--muted); font-size: 13px; }
.errors { margin: 0; padding-left: 18px; color: var(--error); font-size: 13px; }
@media (prefers-reduced-motion: reduce) { .ruler .fill { transition: none; } }
</style>

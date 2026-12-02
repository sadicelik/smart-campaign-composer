<script setup>
import { computed } from 'vue'
import { ELEMENT_NAME } from '../lib/sms.js'

const props = defineProps({ ab: { type: Object, required: true } }) // one channel's comparison
const rows = computed(() =>
  ['a', 'b'].map((k) => {
    const v = props.ab.variants[k] ?? { sent: 0, clicked: 0 }
    return { k, label: k === 'a' ? 'A · control' : 'B · variant', ...v, ctr: v.sent ? ((v.clicked / v.sent) * 100).toFixed(1) + '%' : '–' }
  }),
)
const lift = computed(() => `${props.ab.lift >= 0 ? '+' : ''}${Math.round(props.ab.lift * 100)}%`)
</script>

<template>
  <section data-test="ab" :aria-labelledby="`ab-h-${ab.channel}`">
    <h2 :id="`ab-h-${ab.channel}`">{{ ab.channel === 'sms' ? 'SMS' : 'Email' }}: {{ ELEMENT_NAME[ab.varies] }}</h2>
    <table>
      <thead><tr><th>Variant</th><th>Sent ({{ ab.channel.toUpperCase() }})</th><th>Clicks</th><th>CTR</th></tr></thead>
      <tbody>
        <tr v-for="r in rows" :key="r.k">
          <td>{{ r.label }}</td><td>{{ r.sent.toLocaleString('en-US') }}</td><td>{{ r.clicked.toLocaleString('en-US') }}</td><td>{{ r.ctr }}</td>
        </tr>
      </tbody>
    </table>
    <p class="verdict" aria-live="polite">
      <strong>{{ ab.verdict }}</strong> <span class="stats">B vs A {{ lift }} · p = {{ ab.p_value.toFixed(3) }}</span>
    </p>
    <p class="muted">Clicks are simulated by the mock provider. A winner needs p &lt; 0.05 and at least 100 sent per variant.</p>
  </section>
</template>

<style scoped>
table { width: 100%; border-collapse: collapse; font-variant-numeric: tabular-nums; font-size: 13.5px; }
th { color: var(--text-3); font-weight: 500; font-size: 12.5px; }
th, td { text-align: left; padding: 7px 8px; border-bottom: 1px solid var(--line); }
.verdict { margin: 12px 0 6px; display: flex; flex-wrap: wrap; gap: 4px 10px; align-items: baseline; font-size: 15px; font-weight: 600; background: var(--accent-weak); color: var(--accent-ink); padding: 10px 12px; border-radius: var(--r1); }
.verdict .stats { color: var(--text-2); font-size: 13px; font-weight: 400; }
.muted { color: var(--text-3); font-size: 12.5px; }
h2 { margin: 0 0 8px; font-size: 15px; font-weight: 600; }
</style>

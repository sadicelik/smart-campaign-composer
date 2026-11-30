<script setup>
import { computed } from 'vue'
import { ELEMENT_NAME } from '../lib/sms.js'

const props = defineProps({ ab: { type: Object, required: true } })
const rows = computed(() =>
  ['a', 'b'].map((k) => {
    const v = props.ab.variants[k] ?? { sent: 0, clicked: 0 }
    return { k, label: k === 'a' ? 'A · control' : 'B · variant', ...v, ctr: v.sent ? ((v.clicked / v.sent) * 100).toFixed(1) + '%' : '–' }
  }),
)
const lift = computed(() => `${props.ab.lift >= 0 ? '+' : ''}${Math.round(props.ab.lift * 100)}%`)
</script>

<template>
  <section data-test="ab" aria-labelledby="ab-h">
    <h2 id="ab-h">A/B test: {{ ELEMENT_NAME[ab.varies] }}</h2>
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
table { width: 100%; max-width: 560px; border-collapse: collapse; font-variant-numeric: tabular-nums; }
th, td { text-align: left; padding: 4px 8px; border-bottom: 1px solid var(--line); }
.verdict { margin: 12px 0 4px; font: 700 22px var(--head); }
.verdict .stats { color: var(--muted); font-size: 14px; margin-left: 8px; font-variant-numeric: tabular-nums; }
h2 { margin: 0 0 8px; }
</style>

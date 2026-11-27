<script setup>
import { computed } from 'vue'

const props = defineProps({ ab: { type: Object, required: true } })
const elementName = { sms_body: 'SMS text', email_subject: 'email subject', email_body: 'email body' }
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
    <h2 id="ab-h">A/B test: {{ elementName[ab.varies] }}</h2>
    <table>
      <thead><tr><th>Variant</th><th>Sent ({{ ab.channel.toUpperCase() }})</th><th>Clicks</th><th>CTR</th></tr></thead>
      <tbody>
        <tr v-for="r in rows" :key="r.k">
          <td>{{ r.label }}</td><td>{{ r.sent.toLocaleString('tr-TR') }}</td><td>{{ r.clicked.toLocaleString('tr-TR') }}</td><td>{{ r.ctr }}</td>
        </tr>
      </tbody>
    </table>
    <p class="verdict" aria-live="polite">
      <strong>{{ ab.verdict }}</strong> · B vs A {{ lift }} · p = {{ ab.p_value.toFixed(3) }}
    </p>
    <p class="muted">Clicks are simulated by the mock provider. A winner needs p &lt; 0.05 and at least 100 sent per variant.</p>
  </section>
</template>

<style scoped>
table { width: 100%; border-collapse: collapse; }
th, td { text-align: left; padding: 4px 8px; border-bottom: 1px solid var(--line, #ddd); }
.verdict { margin: 8px 0 0; }
</style>

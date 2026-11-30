<script setup>
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { api, stream } from '../api.js'
import ThroughputChart from '../components/ThroughputChart.vue'
import ABPanel from '../components/ABPanel.vue'
import { formatIstanbul } from '../lib/time.js'
import { STATE_TEXT } from '../lib/labels.js'
import StatusPill from '../components/StatusPill.vue'

const props = defineProps({ id: Number })
const campaign = ref(null)
const status = ref(null)
const rates = ref([])
const closers = []

onMounted(async () => {
  campaign.value = await api.get(props.id).catch(() => null)
  closers.push(stream(`/campaigns/${props.id}/events`, { status: (s) => (status.value = s) }))
  closers.push(stream('/stats/stream', { rate: (r) => (rates.value = [...rates.value.slice(-59), r]) }))
})
onBeforeUnmount(() => closers.forEach((c) => c()))

const order = ['queued', 'sending', 'retrying', 'sent', 'failed', 'skipped']
const labels = { queued: 'waiting', sending: 'sending', retrying: 'retrying', sent: 'sent', failed: 'failed', skipped: 'skipped (no consent)' }
// SMS before email, as everywhere else in the app (#47).
const channels = computed(() =>
  Object.entries(status.value?.per_channel ?? {}).sort(([a], [b]) => (a === 'sms' ? -1 : b === 'sms' ? 1 : 0)).map(([name, counts]) => {
    const total = Object.values(counts).reduce((a, b) => a + b, 0)
    return { name, counts, total, pct: total ? Math.round(((counts.sent + counts.failed + (counts.skipped ?? 0)) / total) * 100) : 0 }
  }),
)
const n = (x) => (x ?? 0).toLocaleString('en-US')
// Only the counts that happened; "sent" is already the big number.
const rows = (c) => order.filter((k) => k !== 'sent' && (c.counts[k] ?? 0) > 0)
// The brief is the campaign's name: its first line, cut at a word.
const title = computed(() => {
  const line = (campaign.value?.brief ?? '').split('\n')[0].trim()
  if (!line) return `Campaign ${props.id}`
  return line.length > 80 ? line.slice(0, 80).replace(/\s+\S*$/, '') + '…' : line
})
const live = computed(() => ['approved', 'sending'].includes(status.value?.campaign_status))
const finished = computed(() => status.value?.campaign_status === 'done')
const sum = (k) => channels.value.reduce((a, c) => a + (c.counts[k] ?? 0), 0)
const langName = { tr: 'Turkish', en: 'English' }
const copies = computed(() => Object.entries(campaign.value?.content ?? {}))
const cancelling = ref(false)
const problem = ref('')

async function cancelSchedule() {
  cancelling.value = true
  problem.value = ''
  try {
    const c = await api.get(props.id) // fresh version
    await api.cancel(props.id, c.version)
    location.hash = `#/compose/${props.id}`
  } catch (e) {
    problem.value = e.code === 'already_sending' ? 'Sending has already started, so it can no longer be cancelled.' : e.message
  } finally {
    cancelling.value = false
  }
}
</script>

<template>
  <div class="dash">
    <header class="head">
      <a href="#/campaigns" class="back">← All campaigns</a>
      <div class="title">
        <h1>{{ title }}</h1>
        <StatusPill v-if="status" :status="status.campaign_status" decorative data-test="status-pill" />
      </div>
      <p class="meta">Campaign {{ id }}</p>
    <div v-if="status?.campaign_status === 'scheduled'" class="scheduled">
      <p class="state" aria-live="polite">Scheduled for {{ formatIstanbul(status.send_at) }} (Istanbul)</p>
      <button type="button" class="secondary" :disabled="cancelling" @click="cancelSchedule">Cancel schedule</button>
      <p v-if="problem" class="error" role="alert">{{ problem }}</p>
    </div>
    <!-- The pill shows the status; this live line announces changes to screen readers. -->
    <p v-else-if="status" class="state sr-only" aria-live="polite">{{ STATE_TEXT[status.campaign_status] ?? status.campaign_status }}</p>
    <p v-else class="muted">Connecting…</p>
    </header>

    <section class="channels">
      <article v-for="c in channels" :key="c.name" :data-test="`channel-${c.name}`" class="card channel">
        <div class="card-head"><h2>{{ c.name === 'sms' ? 'SMS' : 'Email' }}</h2></div>
        <p class="big">{{ n(c.counts.sent) }} <span>of {{ n(c.total) }} sent</span></p>
        <div class="bar" role="progressbar" :aria-valuenow="c.pct" aria-valuemin="0" aria-valuemax="100"
          :aria-label="`${c.name === 'sms' ? 'SMS' : 'Email'} progress`">
          <span class="sent" :style="{ width: (c.counts.sent / c.total) * 100 + '%' }" />
          <span class="failed" :style="{ width: (c.counts.failed / c.total) * 100 + '%' }" />
        </div>
        <p class="pct">{{ c.pct }}% finished</p>
        <dl v-if="rows(c).length">
          <template v-for="k in rows(c)" :key="k">
            <dt>{{ labels[k] }}</dt>
            <dd :class="k">{{ n(c.counts[k]) }}</dd>
          </template>
        </dl>
      </article>
    </section>

    <p v-if="finished" class="receipt" data-test="receipt">
      Finished: <strong>{{ n(sum('sent')) }} sent</strong> · {{ n(sum('failed')) }} failed<template v-if="sum('skipped')"> · {{ n(sum('skipped')) }} skipped (no consent)</template>
    </p>

    <ABPanel v-if="status?.ab" class="pane" :ab="status.ab" />
    <section v-if="live" class="pane" aria-label="Throughput">
      <ThroughputChart :points="rates" />
    </section>

    <section v-if="campaign?.content" class="pane sent" data-test="what-sent" aria-labelledby="sent-h">
      <h2 id="sent-h">What was sent</h2>
      <dl class="copy">
        <dt>Who</dt>
        <dd>{{ campaign.description?.length ? campaign.description.join(' · ') : 'Everyone in the database' }}</dd>
        <template v-for="[l, c] in copies" :key="l">
          <template v-if="c.sms?.body"><dt>SMS · {{ langName[l] ?? l }}</dt><dd>{{ c.sms.body }}</dd></template>
          <template v-if="c.email?.subject"><dt>Email subject · {{ langName[l] ?? l }}</dt><dd>{{ c.email.subject }}</dd></template>
        </template>
      </dl>
    </section>

    <section class="pane failures" data-test="failures">
      <h2>Recent problems</h2>
      <p v-if="!status?.recent_failures.length" class="muted">No delivery problems so far.</p>
      <table v-else>
        <thead><tr><th>Channel</th><th>User</th><th>Reason</th><th>Attempts</th><th>Next</th></tr></thead>
        <tbody>
          <tr v-for="(f, i) in status.recent_failures" :key="i">
            <td>{{ f.channel }}</td>
            <td>{{ f.user_id }}</td>
            <td>{{ f.reason }}</td>
            <td>{{ f.attempts }}/5<span v-if="f.throttles"> · {{ f.throttles }} throttled</span></td>
            <td>{{ f.status === 'failed' ? 'gave up' : f.next_attempt_at ? new Date(f.next_attempt_at).toLocaleTimeString() : 'soon' }}</td>
          </tr>
        </tbody>
      </table>
    </section>
  </div>
</template>

<style scoped>
.dash { max-width: 1080px; margin: 0 auto; padding: 24px; display: grid; gap: 18px; }
.head { display: grid; gap: 8px; }
.head p { margin: 0; }
.back { color: var(--ink); text-decoration: none; justify-self: start; }
.back:hover { color: var(--ink); text-decoration: underline; }
.title { display: flex; align-items: center; gap: 12px; flex-wrap: wrap; }
.meta { color: var(--muted); font-size: 14px; }
.receipt { margin: 0; font-size: 20px; font-variant-numeric: tabular-nums; }
.receipt strong { color: var(--ok); }
.copy { display: grid; grid-template-columns: max-content 1fr; gap: 6px 16px; margin: 0; }
.copy dt { color: var(--muted); }
.copy dd { margin: 0; white-space: pre-wrap; overflow-wrap: anywhere; }
@media (max-width: 640px) { .copy { grid-template-columns: 1fr; } .copy dd { margin-bottom: 6px; } .dash { padding: 16px; } }
.failures { display: grid; gap: 10px; }
.state { font-weight: 600; }
.channels { display: grid; grid-template-columns: repeat(auto-fit, minmax(300px, 1fr)); gap: 18px; }
.channel { display: grid; gap: 8px; }
.big { margin: 0; font-size: 28px; font-weight: 600; font-variant-numeric: tabular-nums; }
.big span { font-size: 16px; font-weight: 400; color: var(--muted); }
.bar { display: flex; height: 10px; background: var(--line); border-radius: 5px; overflow: hidden; }
.bar .sent { background: var(--ok); }
.bar .failed { background: var(--error); }
.pct { margin: 0; color: var(--muted); font-size: 14px; }
dl { display: grid; grid-template-columns: auto 1fr; gap: 2px 16px; margin: 0; font-size: 14px; }
dt { color: var(--muted); }
dd { margin: 0; font-variant-numeric: tabular-nums; }
dd.retrying { color: var(--warn); }
dd.failed { color: var(--error); }
table { width: 100%; border-collapse: collapse; font-size: 14px; background: var(--panel); }
th, td { text-align: left; padding: 6px 10px; border-bottom: 1px solid var(--line); }
th { color: var(--muted); font-weight: 600; }
.muted { color: var(--muted); }
</style>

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
const channels = computed(() =>
  Object.entries(status.value?.per_channel ?? {}).map(([name, counts]) => {
    const total = Object.values(counts).reduce((a, b) => a + b, 0)
    return { name, counts, total, pct: total ? Math.round(((counts.sent + counts.failed + (counts.skipped ?? 0)) / total) * 100) : 0 }
  }),
)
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
    <header class="card head">
      <a href="#/campaigns" class="back">← All campaigns</a>
      <div class="title">
        <h2>Campaign {{ id }}</h2>
        <StatusPill v-if="status" :status="status.campaign_status" decorative data-test="status-pill" />
      </div>
      <p v-if="campaign" class="brief">{{ campaign.brief }}</p>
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
        <div class="card-head"><h3>{{ c.name === 'sms' ? 'SMS' : 'Email' }}</h3></div>
        <p class="big">{{ c.counts.sent.toLocaleString('tr-TR') }} <span>of {{ c.total.toLocaleString('tr-TR') }} sent</span></p>
        <div class="bar" role="progressbar" :aria-valuenow="c.pct" aria-valuemin="0" aria-valuemax="100"
          :aria-label="`${c.name} progress`">
          <span class="sent" :style="{ width: (c.counts.sent / c.total) * 100 + '%' }" />
          <span class="failed" :style="{ width: (c.counts.failed / c.total) * 100 + '%' }" />
        </div>
        <p class="pct">{{ c.pct }}% finished</p>
        <dl>
          <template v-for="k in order" :key="k">
            <dt>{{ labels[k] }}</dt>
            <dd :class="k">{{ (c.counts[k] ?? 0).toLocaleString('tr-TR') }}</dd>
          </template>
        </dl>
      </article>
    </section>

    <ABPanel v-if="status?.ab" class="card" :ab="status.ab" />
    <section class="card" aria-label="Throughput">
      <ThroughputChart :points="rates" />
    </section>

    <section class="card failures" data-test="failures">
      <div class="card-head"><h3>Recent problems</h3></div>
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
.back { color: var(--muted); font-size: 14px; text-decoration: none; justify-self: start; }
.back:hover { color: var(--ink); text-decoration: underline; }
.title { display: flex; align-items: center; gap: 12px; flex-wrap: wrap; }
h2 { margin: 0; font-size: 28px; }
.failures { display: grid; gap: 10px; }
.brief { color: var(--muted); max-width: 72ch; }
.state { font-weight: 600; }
.channels { display: grid; grid-template-columns: repeat(auto-fit, minmax(300px, 1fr)); gap: 18px; }
.channel { display: grid; gap: 8px; }
h3 { margin: 0; font-size: 16px; }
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

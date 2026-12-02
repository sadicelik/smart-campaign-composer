<script setup>
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { api, stream } from '../api.js'
import ThroughputChart from '../components/ThroughputChart.vue'
import ABPanel from '../components/ABPanel.vue'
import { formatIstanbul } from '../lib/time.js'
import { LANG_NAME as langName, nameOf } from '../lib/campaign.js'
import { STATE_TEXT } from '../lib/labels.js'
import StatusBadge from '../components/ui/StatusBadge.vue'
import UiCard from '../components/ui/UiCard.vue'
import UiIcon from '../components/ui/UiIcon.vue'
import { useToast } from '../lib/toast.js'

const props = defineProps({ id: Number })
const toast = useToast()
const campaign = ref(null)
const status = ref(null)
const rates = ref([])
const closers = []

const missing = ref('')
onMounted(async () => {
  // Streams open before the await, so leaving the page early still closes them (#63).
  closers.push(stream(`/campaigns/${props.id}/events`, { status: (s) => (status.value = s) }))
  closers.push(stream('/stats/stream', { rate: (r) => (rates.value = [...rates.value.slice(-59), r]) }))
  campaign.value = await api.get(props.id).catch((e) => {
    if (e.status === 404) missing.value = `Campaign ${props.id} doesn't exist. It may have been deleted.`
    return null
  })
  // Its /events answers 404 too, and EventSource gives up silently: close them and say so (#67).
  if (missing.value) closers.forEach((c) => c())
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
// The campaign's name (older campaigns: the brief's first line), cut at a word.
const title = computed(() => {
  if (!campaign.value) return `Campaign ${props.id}`
  const line = nameOf(campaign.value)
  return line.length > 80 ? line.slice(0, 80).replace(/\s+\S*$/, '') + '…' : line
})
// Columns for the counts that happened on any channel; a column of zeros is left out.
const extraCols = computed(() => order.filter((k) => k !== 'sent' && channels.value.some((c) => (c.counts[k] ?? 0) > 0)))
const live = computed(() => ['approved', 'sending'].includes(status.value?.campaign_status))
const finished = computed(() => status.value?.campaign_status === 'done')
const sum = (k) => channels.value.reduce((a, c) => a + (c.counts[k] ?? 0), 0)
const copies = computed(() => Object.entries(campaign.value?.content ?? {}))
const sender = computed(() => {
  const x = campaign.value?.sender
  return x ? `From: ${x.sms_sender} · ${x.email_from_name} <${x.email_from_address}>` : ''
})
// Announce the end of a send once, when the status turns done while the page is open.
watch(() => status.value?.campaign_status, (now, before) => {
  if (now === 'done' && before && before !== 'done') {
    toast?.push({ text: `Send finished: ${n(sum('sent'))} sent · ${n(sum('failed'))} failed`, tone: 'ok', ms: 8000 })
  }
})
const timeAt = (iso) => new Date(iso).toLocaleTimeString('en-GB', { timeZone: 'Europe/Istanbul', hour: '2-digit', minute: '2-digit', second: '2-digit' })
const kpis = computed(() => [
  ['Sent', sum('sent')],
  ['Waiting', sum('queued') + sum('sending')],
  ['Retrying', sum('retrying')],
  ['Failed', sum('failed')],
  ['Skipped (no consent)', sum('skipped')],
])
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
  <div>
    <div class="page-h">
      <div style="min-width: 0">
        <a href="#/campaigns" class="back"><UiIcon name="arrowL" :size="14" />All campaigns</a>
        <div class="title">
          <h1>{{ title }}</h1>
          <StatusBadge v-if="status" :status="status.campaign_status" decorative data-test="status-pill" />
        </div>
        <p class="mono muted">No. {{ id }}<template v-if="campaign?.approved_at"> · approved {{ formatIstanbul(campaign.approved_at) }} (Istanbul)</template></p>
        <p v-if="sender" class="muted" data-test="sender">{{ sender }}</p>
      </div>
      <div v-if="status?.campaign_status === 'scheduled'" class="acts">
        <button type="button" class="btn btn-s" :disabled="cancelling" @click="cancelSchedule"><UiIcon name="ban" />Cancel schedule</button>
      </div>
    </div>

    <div v-if="status?.campaign_status === 'scheduled'" class="notice-line">
      <p class="state" aria-live="polite"><UiIcon name="calendar" :size="15" /> Scheduled for {{ formatIstanbul(status.send_at) }} (Istanbul)</p>
      <p v-if="problem" class="field-e" role="alert">{{ problem }}</p>
    </div>
    <!-- The badge shows the status; this live line announces changes to screen readers. -->
    <p v-else-if="status" class="state sr" aria-live="polite">{{ STATE_TEXT[status.campaign_status] ?? status.campaign_status }}</p>
    <p v-else-if="missing" class="field-e" role="alert">{{ missing }} <a href="#/campaigns">See all campaigns</a></p>
    <p v-else class="muted">Connecting…</p>

    <dl v-if="status" class="kpis">
      <div v-for="[label, v] in kpis" :key="label"><dt>{{ label }}</dt><dd class="num">{{ n(v) }}</dd></div>
    </dl>

    <p v-if="finished" class="receipt" data-test="receipt">
      <UiIcon name="check" :size="16" />
      <span>Finished: <strong>{{ n(sum('sent')) }} sent</strong> · {{ n(sum('failed')) }} failed<template v-if="sum('skipped')"> · {{ n(sum('skipped')) }} skipped (no consent)</template></span>
    </p>

    <div class="live-grid">
      <div class="stack">
        <UiCard title="Delivery by channel" sub="Capped at 100 messages per second per channel">
          <div v-for="c in channels" :key="c.name" :data-test="`channel-${c.name}`" class="channel chline">
            <span><b>{{ c.name === 'sms' ? 'SMS' : 'Email' }}</b><small class="num">{{ n(c.counts.sent) }} of {{ n(c.total) }} sent</small></span>
            <div class="bar" role="progressbar" :aria-valuenow="c.pct" aria-valuemin="0" aria-valuemax="100"
              :aria-label="`${c.name === 'sms' ? 'SMS' : 'Email'} progress`">
              <span class="sent" :style="{ width: (c.counts.sent / c.total) * 100 + '%' }" />
              <span class="failed" :style="{ width: (c.counts.failed / c.total) * 100 + '%' }" />
            </div>
            <span class="num pct">{{ c.pct }}% finished</span>
            <span v-if="rows(c).length" class="extras">{{ rows(c).map((k) => `${n(c.counts[k])} ${labels[k]}`).join(' · ') }}</span>
          </div>
        </UiCard>
        <UiCard v-if="status?.ab?.length" title="A/B test" sub="A and B compared on each channel B changed."><div class="ab-list"><ABPanel v-for="r in status.ab" :key="r.channel" :ab="r" /></div></UiCard>
        <UiCard v-if="live" title="Throughput" aria-label="Throughput"><ThroughputChart :points="rates" /></UiCard>
      </div>
      <div class="stack">
        <UiCard v-if="campaign?.content" title="What was sent" data-test="what-sent">
          <dl class="dl">
            <dt>Who</dt>
            <dd>{{ campaign.description?.length ? campaign.description.join(' · ') : 'Everyone in the database' }}</dd>
            <template v-for="[l, c] in copies" :key="l">
              <template v-if="c.sms?.body"><dt>SMS · {{ langName[l] ?? l }}</dt><dd>{{ c.sms.body }}</dd></template>
              <template v-if="c.email?.subject"><dt>Subject · {{ langName[l] ?? l }}</dt><dd>{{ c.email.subject }}</dd></template>
            </template>
          </dl>
        </UiCard>
        <UiCard title="Recent problems" data-test="failures">
          <p v-if="!status?.recent_failures.length" class="muted">{{ finished ? 'No delivery problems.' : 'No delivery problems so far.' }}</p>
          <table v-else class="people">
            <thead><tr><th>Channel</th><th>User</th><th>Reason</th><th>Attempts</th><th>Next</th></tr></thead>
            <tbody>
              <tr v-for="(f, i) in status.recent_failures" :key="i">
                <td>{{ f.channel === 'sms' ? 'SMS' : 'Email' }}</td>
                <td class="num">{{ f.user_id }}</td>
                <td>{{ f.reason }}</td>
                <td class="num">{{ f.attempts }}/5<span v-if="f.throttles"> · {{ f.throttles }} throttled</span></td>
                <td>{{ f.status === 'failed' ? 'gave up' : f.next_attempt_at ? timeAt(f.next_attempt_at) : 'soon' }}</td>
              </tr>
            </tbody>
          </table>
        </UiCard>
      </div>
    </div>
  </div>
</template>

<style scoped>
.ab-list { display: flex; flex-direction: column; gap: var(--s5); }
.back { display: inline-flex; align-items: center; gap: 6px; color: var(--text-3); text-decoration: none; font-size: 13px; font-weight: 500; margin-bottom: 6px; }
.back:hover { color: var(--text); }
.title { display: flex; align-items: center; gap: 10px; flex-wrap: wrap; }
.title h1 { font-size: 22px; font-weight: 600; letter-spacing: -0.015em; }
.notice-line { margin: 0 0 var(--s4); padding: 10px 12px; border-radius: var(--r1); background: var(--warn-bg); color: var(--warn); }
.notice-line p { margin: 0; display: flex; gap: 6px; align-items: center; }
.receipt { display: flex; gap: 8px; align-items: center; margin: 0 0 var(--s4); padding: 10px 14px; border-radius: var(--r1); background: var(--ok-bg); color: var(--ok); font-size: 14px; }
.receipt strong { font-weight: 600; }
.stack { display: flex; flex-direction: column; gap: var(--s4); min-width: 0; }
.chline { grid-template-columns: 110px minmax(0, 1fr) auto; }
.chline b { display: block; }
.extras { grid-column: 2 / -1; font-size: 12.5px; color: var(--text-3); margin-top: -4px; }
.bar { display: flex; height: 8px; background: var(--sunken); border-radius: 4px; overflow: hidden; }
.bar .sent { background: var(--accent); }
.bar .failed { background: var(--err); }
.pct { font-size: 12.5px; color: var(--text-3); white-space: nowrap; }
</style>

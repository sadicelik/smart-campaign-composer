<script setup>
import { computed, onBeforeUnmount, onMounted, reactive, ref, toRaw, watch } from 'vue'
import { api, stream } from '../api.js'
import { ELEMENT_NAME, encoding, partialPair, render } from '../lib/sms.js'
import { formatIstanbul, istanbulToISO } from '../lib/time.js'
import RuleChips from '../components/RuleChips.vue'
import ChannelEditor from '../components/ChannelEditor.vue'
import StepBar from '../components/StepBar.vue'
import PreviewStage from '../components/PreviewStage.vue'

const props = defineProps({ id: Number }) // set when reopening a saved draft

const sample =
  "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun."

const brief = ref('')
const campaign = ref(null) // server view: rule, counts, description, languages, longest, content, errors, version
const stage = ref('idle') // idle | reading | writing | ready
const problem = ref('') // last error, shown near the action that caused it
// On phones the stage sits below every editor; these links jump between the two (#50).
const writeEl = ref(null)
const seeEl = ref(null)
const jump = (el) => {
  const still = window.matchMedia?.('(prefers-reduced-motion: reduce)').matches
  el.scrollIntoView({ behavior: still ? 'auto' : 'smooth', block: 'start' })
  el.focus({ preventScroll: true })
}
const unsupported = ref([])
const draft = ref({}) // content shown in the editors (streaming or editable)
const draftB = ref(null) // A/B variant {varies, content}, or null for A only
const side = ref('a') // which variant the editors show
const attempt = ref(1)
const lang = ref('tr')
const local = reactive({}) // editor id -> valid (client-side check)
const saving = ref(false)
const dirty = ref(false) // edits on screen that the server has not stored yet
const approving = ref(false)
const ruleBusy = ref(false)
const regenerate = ref(false)
const preview = reactive({ first_name: 'Ayşe', city: 'İstanbul' })
const mode = ref('now') // 'now' | 'schedule'
const sendAtLocal = ref('') // datetime-local value, Istanbul time

// The server enforces the same window; this only explains it before the click.
const sendAt = computed(() => (mode.value === 'schedule' && sendAtLocal.value ? istanbulToISO(sendAtLocal.value) : null))
const scheduleOK = computed(() => {
  if (mode.value === 'now') return true
  if (!sendAt.value) return false
  const ahead = new Date(sendAt.value) - Date.now()
  return ahead >= 60e3 && ahead <= 30 * 24 * 3600e3
})

onMounted(async () => {
  if (!props.id) return
  try {
    campaign.value = await api.get(props.id)
    brief.value = campaign.value.brief
    draft.value = structuredClone(toRaw(campaign.value.content) ?? {}) // structuredClone rejects reactive proxies
    draftB.value = campaign.value.content_b ? structuredClone(toRaw(campaign.value.content_b)) : null
    lang.value = campaign.value.languages.includes('tr') ? 'tr' : (campaign.value.languages[0] ?? 'tr')
    stage.value = campaign.value.content ? 'ready' : 'idle'
    edited.value = !!campaign.value.content
  } catch (e) {
    notFound.value = e.status === 404
    problem.value = notFound.value ? `Campaign ${props.id} doesn't exist. It may have been deleted.` : e.message
  }
})
const notFound = ref(false)
let closeStream = () => {}
onBeforeUnmount(() => closeStream())

const languages = computed(() => campaign.value?.languages ?? [])
const channels = computed(() => campaign.value?.rule.channels ?? [])
const total = computed(() => (campaign.value ? campaign.value.counts.sms + campaign.value.counts.email : 0))
const serverErrors = (path) => (campaign.value?.errors ?? []).filter((e) => e.path === path).map((e) => e.msg)
const langName = { tr: 'Turkish', en: 'English' }
const FIELD_NAME = { 'sms.body': 'SMS', 'email.subject': 'email subject', 'email.body': 'email body' }
// Validator paths ("b.content.tr.sms.body", "conditions[0].value") in the marketer's words.
function fieldName(path) {
  const copy = /^(?:(a|b)\.)?(?:content\.)?([a-z]{2})\.(sms\.body|email\.subject|email\.body)$/.exec(path)
  if (copy) return `${langName[copy[2]] ?? copy[2]} ${FIELD_NAME[copy[3]]}${copy[1] === 'b' ? ' (B)' : ''}`
  if (path === 'b.varies') return 'A/B variant'
  const cond = /^conditions\[(\d+)\]/.exec(path)
  if (cond) return `Audience condition ${Number(cond[1]) + 1}`
  if (path.startsWith('channels')) return 'Channels'
  return path
}
const describeErrors = (details) => details.map((x) => `${fieldName(x.path)}: ${x.msg}`).join('; ')
const elementOf = (ch, f) => (ch === 'sms' ? 'sms_body' : `email_${f}`)
// In B only the element under test is editable; the rest mirrors A, so the test changes one thing.
const locked = (ch, f) => side.value === 'b' && elementOf(ch, f) !== draftB.value?.varies
// While editing B, the element under test shows A's version above it, so the difference is visible.
const compareA = (l, ch, f) =>
  side.value === 'b' && elementOf(ch, f) === draftB.value?.varies ? (draft.value?.[l]?.[ch]?.[f] ?? '') : undefined
const panelIds = computed(() => languages.value.map((l) => `panel-${l}`).join(' '))
// Arrow keys, Home and End move between tabs and select them (WAI-ARIA tabs pattern).
function tabKeys(e) {
  const tabs = [...e.currentTarget.querySelectorAll('[role=tab]')]
  const i = tabs.indexOf(e.target.closest('[role=tab]'))
  if (i < 0) return
  const next = { ArrowRight: i + 1, ArrowLeft: i - 1, Home: 0, End: tabs.length - 1 }[e.key]
  if (next === undefined) return
  e.preventDefault()
  const t = tabs[(next + tabs.length) % tabs.length]
  t.focus()
  t.click()
}
const pre = computed(() => (side.value === 'b' ? 'b-' : ''))
const errPath = (l, ch, f) => (side.value === 'b' ? 'b.content.' : '') + `${l}.${ch}.${f}`
const bVariesErrors = computed(() => serverErrors('b.varies'))
// Only editors on screen count: a hidden channel's stale check must not block approval.
const visibleIds = computed(() =>
  languages.value.flatMap((l) => [
    ...(channels.value.includes('sms') ? [`${l}-sms`] : []),
    ...(channels.value.includes('email') ? [`${l}-subject`, `${l}-body`] : []),
  ]),
)
// Drafts are done when nothing about the copy blocks approval: ready, saved, valid on server and client.
const draftsReady = computed(
  () => stage.value === 'ready' && !saving.value && !dirty.value &&
    !(campaign.value?.errors ?? []).length && visibleIds.value.every((id) => local[id] !== false),
)
const canApprove = computed(() => draftsReady.value && total.value > 0 && scheduleOK.value)
// One bar per selected channel, each against everyone matched: a person can opt in to both, so they don't add up.
const consentRows = computed(() => {
  const c = campaign.value?.counts
  if (!c) return []
  return channels.value.map((ch) => ({
    ch, label: ch === 'sms' ? 'SMS' : 'Email', count: c[ch],
    pct: c.total ? Math.round((c[ch] / c.total) * 100) : 0,
  }))
})
const stepsDone = computed(() => ({
  brief: !!campaign.value,
  audience: !!campaign.value && total.value > 0 && !campaign.value.rule.unsupported?.length,
  drafts: draftsReady.value,
}))

function dropB() {
  edited.value = true
  draftB.value = null
  side.value = 'a'
  editSeq++
  dirty.value = true
  queueSave()
}

// Drafts the marketer changed since they were written. Regenerating would throw that work away,
// so it asks first: the first click arms "Replace edited drafts", the second regenerates.
const edited = ref(false)
const replaceArmed = ref(null) // 'brief' | 'write' | null
let replaceTimer
function disarmReplace() {
  replaceArmed.value = null
  clearTimeout(replaceTimer)
}
function guarded(which, run) {
  if (edited.value && replaceArmed.value !== which) {
    replaceArmed.value = which
    clearTimeout(replaceTimer)
    replaceTimer = setTimeout(disarmReplace, 8000)
    return
  }
  disarmReplace()
  run()
}
onBeforeUnmount(() => clearTimeout(replaceTimer))

async function generate() {
  closeStream()
  problem.value = ''
  unsupported.value = []
  regenerate.value = false
  stage.value = 'reading'
  try {
    // Once a campaign exists (new or reopened), an edited brief updates it instead of making another.
    campaign.value = campaign.value
      ? await api.putBrief(campaign.value.id, brief.value, campaign.value.version)
      : await api.create(brief.value)
    write()
  } catch (e) {
    stage.value = campaign.value?.content ? 'ready' : 'idle'
    if (e.code === 'unsupported') unsupported.value = e.details
    else problem.value = e.message
  }
}

function write() {
  stage.value = 'writing'
  regenerate.value = false
  problem.value = ''
  draft.value = {}
  draftB.value = null
  side.value = 'a'
  attempt.value = 1
  lang.value = languages.value.includes('tr') ? 'tr' : (languages.value[0] ?? 'tr')
  let buf = ''
  closeStream = stream(`/campaigns/${campaign.value.id}/generate`, {
    delta: (d) => {
      if (d.attempt !== attempt.value) {
        attempt.value = d.attempt // a repair round started: restart the preview
        buf = ''
      }
      buf += d.text
      const p = partialPair(buf)
      draft.value = p.a
      draftB.value = p.b
    },
    done: async (d) => {
      closeStream()
      draft.value = d.content
      edited.value = false
      draftB.value = d.content_b ?? null
      campaign.value = await api.get(campaign.value.id)
      stage.value = 'ready'
    },
    error: (d) => {
      closeStream()
      // Put the saved copy back; a half-streamed pair must not be edited or saved over it.
      draft.value = structuredClone(toRaw(campaign.value?.content) ?? {})
      draftB.value = campaign.value?.content_b ? structuredClone(toRaw(campaign.value.content_b)) : null
      stage.value = campaign.value?.content ? 'ready' : 'idle'
      problem.value = d?.message ?? 'Lost the connection while writing drafts. Try again.'
      if (d?.details) problem.value += ' ' + describeErrors(d.details)
    },
  })
}

async function applyRule(rule) {
  ruleBusy.value = true
  problem.value = ''
  try {
    campaign.value = await api.putRule(campaign.value.id, rule, campaign.value.version)
    regenerate.value = campaign.value.regenerate_suggested
  } catch (e) {
    problem.value = e.details ? describeErrors(e.details) : e.message
  } finally {
    ruleBusy.value = false
  }
}

// Saves run one at a time, each with the version the previous one returned,
// so a slow save never makes the next one look like a conflicting edit.
let saveTimer
let editSeq = 0
let pending = 0
let saveChain = Promise.resolve()

function edit(l, channel, field, value) {
  cancelConfirm()
  disarmReplace()
  edited.value = true
  if (side.value === 'b') draftB.value.content[l][channel][field] = value
  else {
    draft.value[l][channel][field] = value
    if (draftB.value && elementOf(channel, field) !== draftB.value.varies) draftB.value.content[l][channel][field] = value
  }
  editSeq++
  dirty.value = true
  clearTimeout(saveTimer)
  saveTimer = setTimeout(queueSave, 500)
}

function queueSave() {
  pending++
  saving.value = true
  saveChain = saveChain.then(save)
}

async function save() {
  const seq = editSeq
  try {
    campaign.value = await api.putContent(campaign.value.id, draft.value, draftB.value, campaign.value.version)
    if (seq === editSeq) dirty.value = false
    problem.value = ''
  } catch (e) {
    problem.value =
      e.status === 409
        ? 'This campaign was changed in another tab or already approved. Reload the page.'
        : `Your latest edits are not saved (${e.message}). Approve stays off until they are.`
  } finally {
    saving.value = --pending > 0
  }
}

const n = (x) => x.toLocaleString('en-US')
const messages = (x) => `${n(x)} message${x === 1 ? '' : 's'}`
const approveLabel = computed(() => {
  if (mode.value === 'schedule') return `Schedule ${messages(total.value)}${sendAt.value ? ' for ' + formatIstanbul(sendAt.value) : ''}`
  return draftB.value ? `Send A/B test: ${messages(total.value)}` : `Approve and send ${messages(total.value)}`
})
const confirmLabel = computed(() =>
  mode.value === 'schedule' ? `Confirm: s${approveLabel.value.slice(1)}` : `Confirm: send ${messages(total.value)}`,
)
// One line with everything the approve commits to: channels, variant, languages, time.
// Billed SMS parts per message, estimated with the longest real name and city filled in.
// shortcut: assumes every recipient gets the longest copy; per-language recipient counts would make it exact.
function partsOf(body) {
  if (!body) return 0
  const fill = { first_name: 'a'.repeat(campaign.value?.longest?.first_name ?? 0), city: 'a'.repeat(campaign.value?.longest?.city ?? 0) }
  return encoding(render(body, fill)).segments
}
const smsPartsEach = computed(() =>
  languages.value.flatMap((l) => [draft.value?.[l]?.sms?.body, draftB.value?.content?.[l]?.sms?.body]).filter(Boolean).map(partsOf),
)
// Billed parts for the slip and the recap: "~110 parts" when every draft splits the same, "up to" otherwise.
const smsParts = computed(() => {
  const most = Math.max(0, ...smsPartsEach.value)
  if (most <= 1) return ''
  return `${smsPartsEach.value.every((p) => p === most) ? '~' : 'up to '}${n(campaign.value.counts.sms * most)} parts`
})
const consignment = computed(() => String(campaign.value?.id ?? 0).padStart(4, '0'))
const today = new Date().toLocaleDateString('en-GB', { day: '2-digit', month: 'short', year: 'numeric', timeZone: 'Europe/Istanbul' }).toUpperCase()
const recap = computed(() => {
  const c = campaign.value.counts
  const sms = smsParts.value ? `${n(c.sms)} SMS (${smsParts.value})` : `${n(c.sms)} SMS`
  const parts = [
    [channels.value.includes('sms') && sms, channels.value.includes('email') && `${n(c.email)} email`].filter(Boolean).join(' + '),
  ]
  if (draftB.value?.varies) parts.push(`A/B on ${ELEMENT_NAME[draftB.value.varies]}`)
  if (languages.value.length) parts.push(languages.value.map((l) => langName[l] ?? l).join(', '))
  parts.push(mode.value === 'now' ? 'sent now' : sendAt.value ? `sent ${formatIstanbul(sendAt.value)} (Istanbul)` : 'time not set')
  return parts.join(' · ')
})

// Approving is a deliberate two-step: the first click arms it, the second sends.
// Back, Esc, any edit, a changed send time, or 8 s of waiting disarms it.
const confirming = ref(false)
const timedOut = ref(false)
let confirmTimer
let armedAt = 0
function cancelConfirm() {
  confirming.value = false
  clearTimeout(confirmTimer)
}
function onApprove() {
  if (!confirming.value) {
    confirming.value = true
    timedOut.value = false
    armedAt = Date.now()
    clearTimeout(confirmTimer)
    confirmTimer = setTimeout(() => {
      cancelConfirm()
      timedOut.value = true
    }, 8000)
    return
  }
  if (Date.now() - armedAt < 400) return // a double-click must not arm and confirm in one gesture
  cancelConfirm()
  approve()
}
watch([canApprove, mode, sendAtLocal, draftB], () => {
  cancelConfirm()
  timedOut.value = false
})
onBeforeUnmount(() => clearTimeout(confirmTimer))

async function approve() {
  approving.value = true
  problem.value = ''
  try {
    await api.approve(campaign.value.id, campaign.value.version, sendAt.value)
    location.hash = `#/campaigns/${campaign.value.id}`
  } catch (e) {
    problem.value = e.message
  } finally {
    approving.value = false
  }
}

// The first line of the SMS on screen, for the confirm step: what people read first.
const smsFirst = computed(() => {
  const t = render(field(lang.value, 'sms', 'body'), preview).split('\n')[0]
  return t.length > 90 ? t.slice(0, 89) + '…' : t
})

// The stage shows the language and A/B side on screen, filled in for the sample person.
const shown = (ch, f) => render(field(lang.value, ch, f), preview)
const stageParts = computed(() => partsOf(field(lang.value, 'sms', 'body')))
const field = (l, ch, f) => (side.value === 'b' ? draftB.value?.content : draft.value)?.[l]?.[ch]?.[f] ?? ''
</script>

<template>
  <div class="workspace" :class="{ fresh: !campaign }">
    <StepBar class="stepbar" :done="stepsDone" />
    <div class="setup">
    <section class="pane brief-card" aria-labelledby="brief-h">
      <h1 id="brief-h">What do you want to send?</h1>
      <label for="brief" class="sr-only">Campaign brief</label>
      <textarea id="brief" v-model="brief" rows="6" maxlength="2000"
        placeholder="Describe the audience, the offer and the tone, in Turkish or English." />
      <div class="row">
        <button type="button" :class="campaign ? 'secondary' : 'go'" :disabled="!brief.trim() || stage === 'reading' || stage === 'writing'" @click="guarded('brief', generate)">
          {{ stage === 'reading' ? 'Reading the brief…' : replaceArmed === 'brief' ? 'Replace edited drafts' : campaign ? 'Update from brief' : 'Create campaign' }}
        </button>
      </div>
      <p v-if="problem && !campaign" class="notice error" role="alert">
        {{ problem }} <a v-if="notFound" href="#/campaigns">See all campaigns</a>
      </p>
      <div v-if="!brief && !campaign" class="sample" data-test="sample">
        <p>“{{ sample }}”</p>
        <button type="button" class="secondary" @click="brief = sample">Use this brief</button>
      </div>
      <p v-if="replaceArmed" class="replace-note" role="status">
        This writes new drafts and your edits are lost. Click again to replace them, or keep editing.
      </p>

      <div v-if="unsupported.length" class="notice error" role="alert">
        <p><strong>Claude couldn't turn this into an audience:</strong> {{ unsupported.join('; ') }}</p>
        <p>The audience can use city, age, language and cart, purchase or product-view activity. Rewrite that part and try again.</p>
      </div>

    </section>

      <section v-if="campaign" class="pane audience-card" aria-labelledby="audience-h">
        <h2 id="audience-h">Audience</h2>
        <div class="reach" aria-live="polite">
        <p class="count">
          <strong>{{ n(campaign.counts.total) }}</strong> {{ campaign.counts.total === 1 ? 'person matches' : 'people match' }}
        </p>
        <p v-if="!campaign.counts.total" class="notice" data-test="nobody">
          Nobody matches every condition. Remove a condition or widen one (a longer time window, a wider age range, another city).
        </p>
        <ul class="consent" aria-label="Opted in per channel">
          <li v-for="c in consentRows" :key="c.ch" :data-test="`consent-${c.ch}`">
            <span class="label">{{ c.label }}</span>
            <span class="track" aria-hidden="true"><span class="fill" :class="c.ch" :style="{ width: c.pct + '%' }" /></span>
            <span class="num">{{ n(c.count) }} of {{ n(campaign.counts.total) }}</span>
          </li>
        </ul>
        </div>
        <RuleChips :rule="campaign.rule" :busy="ruleBusy" :disabled="stage === 'writing'" @apply="applyRule" />
        <div v-if="regenerate" class="notice">
          <p>The audience now has different languages than the drafts.</p>
          <button type="button" class="secondary" @click="guarded('write', write)">{{ replaceArmed === 'write' ? 'Replace edited drafts' : 'Write drafts again' }}</button>
        </div>
      </section>
    </div>

    <section ref="writeEl" class="card write" aria-labelledby="drafts-h" tabindex="-1">
      <div class="card-head">
        <h2 id="drafts-h">Drafts</h2>
        <button v-if="campaign" type="button" class="link phone-only" data-test="jump-preview" @click="jump(seeEl)">See the preview</button>
      </div>
      <div v-if="!campaign" class="guide" data-test="guide">
        <p>Claude reads the brief and proposes two things. You check both, edit what you like, and approve.</p>
        <dl>
          <dt>Who gets it</dt>
          <dd>City, age, language, and whether someone added to cart, purchased or viewed a product in the last days. Consent is checked in code, never by Claude.</dd>
          <dt>What they read</dt>
          <dd>An SMS (up to 160 characters) and an email, in Turkish and English when the audience speaks both. Optionally an A/B test on one element.</dd>
        </dl>
        <p class="muted">Nothing is sent until you approve.</p>
      </div>
      <div v-else-if="stage === 'idle' && !campaign.content" class="notice">
        <p>No drafts yet. Write them now; if Claude fails again, shorten the brief or change the audience.</p>
        <button type="button" class="secondary" @click="write">Write drafts</button>
      </div>
      <template v-else>
        <div v-if="draftB" class="tabrow">
          <div class="tabs ab" role="tablist" aria-label="A/B variant" @keydown="tabKeys">
            <button id="tab-a" role="tab" type="button" :aria-selected="side === 'a'" :aria-controls="panelIds" :tabindex="side === 'a' ? 0 : -1"
              :class="{ active: side === 'a' }" @click="side = 'a'">A · control</button>
            <button id="tab-b" role="tab" type="button" :aria-selected="side === 'b'" :aria-controls="panelIds" :tabindex="side === 'b' ? 0 : -1"
              :class="{ active: side === 'b' }" @click="side = 'b'">
              B · tests {{ ELEMENT_NAME[draftB.varies] ?? '…' }}</button>
          </div>
          <button v-if="stage === 'ready'" type="button" class="link" @click="dropB">Send A only</button>
        </div>
        <p v-if="draftB && stage === 'ready'" class="muted ab-note">
          Half the audience gets A, half gets B. Only the {{ ELEMENT_NAME[draftB.varies] }} differs; the dashboard compares click-through rates.
        </p>
        <p v-if="side === 'b' && bVariesErrors.length" class="error" role="alert">{{ bVariesErrors.join(' ') }}</p>
        <div class="tabs" role="tablist" aria-label="Language" @keydown="tabKeys">
          <button v-for="l in languages" :id="`tab-lang-${l}`" :key="l" role="tab" type="button" :aria-selected="lang === l"
            :aria-controls="`panel-${l}`" :tabindex="lang === l ? 0 : -1" :class="{ active: lang === l }" @click="lang = l">{{ langName[l] }}</button>
          <span v-if="stage === 'writing'" class="writing" aria-live="polite">
            Claude is writing{{ attempt > 1 ? ` (fixing round ${attempt - 1})` : '' }}…
          </span>
        </div>
        <template v-for="l in languages" :key="l">
          <div v-show="lang === l" :id="`panel-${l}`" class="drafts" role="tabpanel" :aria-labelledby="`tab-lang-${l}`">
            <ChannelEditor v-if="channels.includes('sms')" :id="`${pre}${l}-sms`" label="SMS" kind="sms"
              :model-value="field(l, 'sms', 'body')" :longest="campaign.longest" :streaming="stage !== 'ready'"
              :locked="locked('sms', 'body')" :compare="compareA(l, 'sms', 'body')" :server-errors="serverErrors(errPath(l, 'sms', 'body'))"
              @update:model-value="edit(l, 'sms', 'body', $event)" @validity="local[`${pre}${l}-sms`] = $event" />
            <template v-if="channels.includes('email')">
              <ChannelEditor :id="`${pre}${l}-subject`" label="Email subject" kind="subject"
                :model-value="field(l, 'email', 'subject')" :longest="campaign.longest" :streaming="stage !== 'ready'"
                :locked="locked('email', 'subject')" :compare="compareA(l, 'email', 'subject')" :server-errors="serverErrors(errPath(l, 'email', 'subject'))"
                @update:model-value="edit(l, 'email', 'subject', $event)" @validity="local[`${pre}${l}-subject`] = $event" />
              <ChannelEditor :id="`${pre}${l}-body`" label="Email body" kind="body"
                :model-value="field(l, 'email', 'body')" :longest="campaign.longest" :streaming="stage !== 'ready'"
                :locked="locked('email', 'body')" :compare="compareA(l, 'email', 'body')" :server-errors="serverErrors(errPath(l, 'email', 'body'))"
                @update:model-value="edit(l, 'email', 'body', $event)" @validity="local[`${pre}${l}-body`] = $event" />
            </template>
          </div>
        </template>
      </template>
    </section>

    <div v-if="campaign" ref="seeEl" class="see" tabindex="-1" aria-label="Preview">
      <button v-if="campaign" type="button" class="link phone-only back" data-test="jump-drafts" @click="jump(writeEl)">Back to drafts</button>
      <PreviewStage :sms="shown('sms', 'body')" :subject="shown('email', 'subject')" :body="shown('email', 'body')"
        :channels="channels" :parts="stageParts" :person="preview" :placeholder="!campaign || stage === 'reading' || (stage === 'idle' && !campaign.content)"
        @update:person="Object.assign(preview, $event)" />
    </div>

    <!-- The send slip: what this consignment commits to. Approving franks it with the postmark. -->
    <footer v-if="campaign" class="slip" :class="{ armed: confirming }" data-test="slip" @keydown.esc="cancelConfirm">
      <div class="body">
        <p class="sr-only" data-test="recap">{{ messages(total) }}: {{ recap }}</p>
        <dl class="cols" aria-hidden="true">
          <div class="aux"><dt class="label">Consignment</dt><dd class="code">No. {{ consignment }}</dd></div>
          <div><dt class="label">To</dt><dd><span class="figure">{{ n(campaign.counts.total) }}</span> {{ campaign.counts.total === 1 ? 'person' : 'people' }}</dd></div>
          <div v-if="channels.includes('sms')"><dt class="label">SMS</dt><dd><span class="figure">{{ n(campaign.counts.sms) }}</span> {{ smsParts }}</dd></div>
          <div v-if="channels.includes('email')"><dt class="label">Email</dt><dd><span class="figure">{{ n(campaign.counts.email) }}</span></dd></div>
          <div v-if="draftB?.varies"><dt class="label">A/B test</dt><dd>{{ ELEMENT_NAME[draftB.varies] }}</dd></div>
          <div class="aux" v-if="languages.length"><dt class="label">Languages</dt><dd class="code">{{ languages.map((l) => l.toUpperCase()).join(' · ') }}</dd></div>
          <div class="aux"><dt class="label">Send</dt><dd>{{ mode === 'now' ? 'now' : sendAt ? formatIstanbul(sendAt) : 'time not set' }}</dd></div>
        </dl>
        <p v-if="confirming" class="who" data-test="confirm-who">
          To {{ n(campaign.counts.total) }} {{ campaign.counts.total === 1 ? 'person' : 'people' }}: {{ campaign.description?.length ? campaign.description.join(' · ') : 'everyone' }}<template v-if="smsFirst">. SMS: “{{ smsFirst }}”</template>
        </p>
        <p v-if="problem" class="error" role="alert">{{ problem }}</p>
        <div v-else class="status" aria-live="polite">
          <p v-if="stage === 'reading' || stage === 'writing'" class="muted">Drafts are still being written.</p>
          <p v-else-if="mode === 'schedule' && !sendAtLocal" class="muted">Pick a send time.</p>
          <p v-else-if="mode === 'schedule' && !scheduleOK" class="error">Pick a time between 1 minute and 30 days from now.</p>
          <p v-else-if="saving" class="muted">Saving…</p>
          <p v-else-if="stage === 'ready' && total === 0" class="muted">Nobody to send to. Widen the audience to approve.</p>
          <p v-else-if="stage === 'ready' && !canApprove" class="muted">Fix the highlighted fields to approve.</p>
          <p v-else-if="confirming" class="confirm-note">Check the slip, then confirm. Back or Esc cancels.</p>
          <p v-else-if="timedOut" class="muted">Confirm timed out. Nothing was sent; click again to send.</p>
          <p v-else class="muted calm">Nothing is sent until you approve. Consent is checked again at send time.</p>
        </div>
      </div>
      <div class="stub">
        <fieldset class="when">
          <legend class="sr-only">When to send</legend>
          <input id="when-now" v-model="mode" type="radio" name="when" value="now" />
          <label for="when-now">Send now</label>
          <input id="when-schedule" v-model="mode" type="radio" name="when" value="schedule" />
          <label for="when-schedule">Schedule</label>
          <label v-if="mode === 'schedule'" class="at">Send at (Istanbul time)
            <input id="send-at" v-model="sendAtLocal" type="datetime-local" />
          </label>
        </fieldset>
        <div class="acts">
          <button v-if="dirty && !saving" type="button" class="secondary" @click="queueSave">Save edits</button>
          <button v-if="confirming" type="button" class="secondary" @click="cancelConfirm">Back</button>
          <button type="button" class="go" :class="{ confirming }" :disabled="!canApprove || approving" @click="onApprove">
            {{ confirming ? confirmLabel : approveLabel }}
          </button>
        </div>
        <div v-if="confirming" class="postmark" aria-hidden="true" data-test="postmark">
          <span>İstanbul</span><b>{{ today }}</b><span>No. {{ consignment }}</span>
        </div>
      </div>
    </footer>
  </div>
</template>

<style scoped>
.workspace {
  display: grid; grid-template-columns: minmax(320px, 1fr) minmax(380px, 1.2fr) minmax(300px, 0.9fr);
  grid-template-areas: 'steps steps steps' 'setup write see' 'approve approve approve';
  gap: 32px; padding: 24px 32px; max-width: 1440px; margin: 0 auto; align-items: start;
}
.workspace.fresh { grid-template-columns: minmax(320px, 1fr) minmax(380px, 1.2fr); grid-template-areas: 'steps steps' 'setup write'; }
.stepbar { grid-area: steps; }
.setup { grid-area: setup; display: grid; gap: 24px; align-content: start; }
.write { display: grid; gap: 14px; align-content: start; }
.write { grid-area: write; }
.see { grid-area: see; position: sticky; top: 16px; }
/* The stage must end above the sticky approve bar (~104px with its 12px offset), or the email's last lines hide under it. */
.see { max-height: calc(100dvh - 16px - 140px); overflow-y: auto; border-radius: var(--radius-card); }
.reach { display: grid; gap: 10px; }
.consent { list-style: none; margin: 0; padding: 0; display: grid; gap: 6px; font-size: 14px; }
.consent li { display: grid; grid-template-columns: 4.5em 1fr auto; align-items: center; gap: 10px; }
.consent .label { color: var(--muted); font: 500 12px var(--mono); text-transform: uppercase; letter-spacing: 0.04em; }
.consent .track { height: 8px; border-radius: 999px; background: var(--cream-2); overflow: hidden; }
.consent .fill { display: block; height: 100%; }
.consent .fill.sms { background: var(--ink); }
.consent .fill.email { background: var(--aqua); }
.consent .num { font: 500 13px var(--mono); font-variant-numeric: tabular-nums; }
#brief { width: 100%; background: var(--field); color: var(--ink); font: inherit; padding: 14px 16px; border: 1px solid var(--line); border-radius: 6px; line-height: 1.5; resize: vertical; }
#brief:focus { border-color: var(--ink); outline: none; }
.row { display: flex; gap: 12px; align-items: center; flex-wrap: wrap; }
.count { margin: 0; }
.count { font: 600 17px var(--head); }
.count strong { font: 800 80px/0.9 var(--head); letter-spacing: -0.04em; margin-right: 8px; font-variant-numeric: tabular-nums; } /* the key fact of this step, at poster scale */
.count span { color: var(--muted); margin-left: 6px; }
.notice { padding: 14px 16px; border-radius: 14px; background: var(--warn-bg); display: grid; gap: 8px; }
.notice p { margin: 0; }
.notice.error { background: var(--error-bg); color: var(--error); }
.tabrow { display: flex; flex-wrap: wrap; align-items: center; gap: 0 12px; border-bottom: 1px solid var(--line); }
.tabrow .tabs { border-bottom: 0; }
.tabrow .link { margin-left: auto; font-size: 14px; white-space: nowrap; padding: 8px 0; } /* wraps below the tabs on narrow screens (#49) */
.tabs { display: flex; gap: 4px; align-items: center; border-bottom: 1px solid var(--line); }
.tabs button { white-space: nowrap; border: 0; border-radius: 0; background: none; padding: 10px 14px; font: 600 15px var(--body); color: var(--muted); cursor: pointer; border-bottom: 2px solid transparent; }
.tabs button:hover:not(.active) { background: none; color: var(--ink); }
.tabs button.active { color: var(--ink); border-bottom-color: var(--ink); font-weight: 600; }
.writing { margin-left: auto; color: var(--ok); font: 500 13px var(--mono); }
.drafts { display: grid; gap: 18px; }
.empty { color: var(--muted); }
.who { color: var(--ink); font-size: 14px; overflow-wrap: anywhere; }
.sample { display: grid; gap: 12px; justify-items: start; padding: 18px 20px; border-radius: 14px; background: var(--panel); }
.sample p { margin: 0; }
.guide { display: grid; gap: 12px; max-width: 60ch; }
.guide p, .guide dl { margin: 0; }
.guide dl { display: grid; gap: 4px 0; }
.guide dt { font-weight: 600; margin-top: 8px; }
.guide dd { margin: 0; color: var(--muted); }
.notice a { color: inherit; }
.confirm-note { color: var(--ink); }
.replace-note { margin: 0; padding: 10px 14px; border-radius: 14px; background: var(--warn-bg); color: var(--warn); font-size: 14px; }
.muted { color: var(--muted); }
.error { color: var(--error); }
.phone-only { display: none; }
.write:focus, .see:focus { outline: none; }
.back { margin: 0 0 8px; }
@media (max-width: 1199px) {
  .see { position: static; max-height: none; overflow: visible; }
  .workspace { grid-template-columns: minmax(280px, 0.9fr) minmax(360px, 1.4fr); grid-template-areas: 'steps steps' 'setup write' 'setup see' 'approve approve'; }
}
@media (max-width: 860px) {
  .workspace { grid-template-columns: 1fr; grid-template-areas: 'steps' 'setup' 'write' 'see' 'approve'; padding: 16px; }
  .phone-only { display: inline-block; font-size: 14px; padding: 12px 0; } /* 44px tap target */
  /* Keep the sticky bar short on a phone: the routine reassurance line goes; errors and the confirm stay. */
  #brief { height: 6.5em; } /* the audience count must clear the sticky slip on a phone's first screen */
  .brief-card h1 { font-size: 28px; }
  .status .calm { display: none; } /* only the routine reassurance goes; every real state stays */
  .workspace.fresh { grid-template-areas: 'steps' 'setup' 'write'; }
}

/* The send slip: a perforated receipt with a stub. Sticky, so the commitment is always in view. */
.slip {
  grid-area: approve; position: sticky; bottom: 12px; display: grid; grid-template-columns: minmax(0, 1fr) auto;
  background: var(--panel); border-radius: var(--radius-card); box-shadow: inset 0 0 0 1.5px var(--ink); /* the slip is ruled in ink, not floated */
}
.slip p { margin: 0; }
.slip .body { padding: 14px 24px; display: grid; gap: 6px; min-width: 0; }
.cols { display: flex; flex-wrap: wrap; gap: 4px 28px; margin: 0; }
.cols div { display: grid; gap: 2px; }
.cols dd { margin: 0; font-weight: 600; white-space: nowrap; }
.cols .figure { font-size: 40px; margin-right: 2px; }
.cols .code { font: 500 15px/40px var(--mono); }
.slip .stub {
  position: relative; display: flex; align-items: center; gap: 16px; padding: 14px 24px;
  border-left: 2px dotted var(--ink); /* the perforation */
}
/* Punched notches where the stub tears off. */
.slip .stub::before, .slip .stub::after { content: ''; position: absolute; left: -11px; width: 20px; height: 20px; border-radius: 50%; background: var(--paper); box-shadow: inset 0 0 0 1.5px var(--ink); clip-path: inset(0 0 0 0); }
.slip .stub::before { top: -10px; clip-path: inset(50% 0 0 0); }
.slip .stub::after { bottom: -10px; clip-path: inset(0 0 50% 0); }
.when { border: 0; margin: 0; padding: 0; display: flex; gap: 6px 10px; align-items: center; flex-wrap: wrap; font-size: 15px; }
.when .at { display: flex; gap: 6px; align-items: center; color: var(--muted); font-size: 14px; }
.when input[type=datetime-local] { padding: 6px 10px; border: 1px solid var(--line); border-radius: 999px; background: var(--field); }
.acts { display: flex; gap: 8px; align-items: center; }
.confirm-note { color: var(--ink); font-weight: 600; }
.slip.armed { box-shadow: inset 0 0 0 3px var(--ink); }
/* Franked on the armed confirm: the postmark lands over the stub. */
.slip .postmark { position: absolute; right: 18px; bottom: calc(100% - 34px); background: color-mix(in srgb, var(--panel) 70%, transparent); animation: frank 220ms cubic-bezier(0.16, 1, 0.3, 1) both; pointer-events: none; }
@keyframes frank { from { transform: rotate(-4deg) scale(1.35); opacity: 0; } to { transform: rotate(-12deg) scale(1); opacity: 1; } }
@media (prefers-reduced-motion: reduce) { .slip .postmark { animation: none; } }
/* Phones: the stub tears off below the slip; only the counts that cost money stay on it. */
@media (max-width: 860px) {
  .slip { grid-template-columns: 1fr; bottom: 8px; }
  .slip .body { padding: 10px 16px 8px; }
  .slip .stub { border-left: 0; border-top: 2px dotted var(--ink); padding: 10px 16px; flex-wrap: wrap; gap: 8px 12px; justify-content: space-between; }
  .cols { gap: 0 18px; }
  .cols div.aux { display: none; }
  .cols .figure { font-size: 24px; }
  .slip .stub::before, .slip .stub::after { display: none; }
  .slip .postmark { right: 12px; bottom: calc(100% - 24px); }
}
</style>

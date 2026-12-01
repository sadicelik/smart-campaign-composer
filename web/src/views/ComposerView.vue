<script setup>
import { computed, onBeforeUnmount, onMounted, reactive, ref, toRaw, watch } from 'vue'
import { api, stream } from '../api.js'
import { ELEMENT_NAME, encoding, partialPair, render } from '../lib/sms.js'
import { formatIstanbul, istanbulToISO } from '../lib/time.js'
import RuleChips from '../components/RuleChips.vue'
import ChannelEditor from '../components/ChannelEditor.vue'
import StepBar from '../components/StepBar.vue'
import PreviewStage from '../components/PreviewStage.vue'
import UiCard from '../components/ui/UiCard.vue'
import UiIcon from '../components/ui/UiIcon.vue'
import UiModal from '../components/ui/UiModal.vue'
import { useToast } from '../lib/toast.js'

const props = defineProps({
  id: Number, // set when reopening a saved draft
  params: { type: Object, default: () => ({}) }, // { segment, template } from "Use in a campaign" / "Use this template"
})
const toast = useToast()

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
const ruleDirty = ref(false) // rule chips have edits that "Update audience" has not applied yet
const segments = ref([])
const templates = ref([])
const segName = ref('')
const segOpen = ref(false)
const segError = ref('')

// The server enforces the same window; this only explains it before the click.
const sendAt = computed(() => (mode.value === 'schedule' && sendAtLocal.value ? istanbulToISO(sendAtLocal.value) : null))
const scheduleOK = computed(() => {
  if (mode.value === 'now') return true
  if (!sendAt.value) return false
  const ahead = new Date(sendAt.value) - Date.now()
  return ahead >= 60e3 && ahead <= 30 * 24 * 3600e3
})

onMounted(async () => {
  loadLists()
  if (props.params.template) useTemplate(props.params.template)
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
const canApprove = computed(() => draftsReady.value && total.value > 0 && scheduleOK.value && !ruleDirty.value)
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
    const isNew = !campaign.value
    campaign.value = campaign.value
      ? await api.putBrief(campaign.value.id, brief.value, campaign.value.version)
      : await api.create(brief.value)
    if (isNew && props.params.segment) await applyQueuedSegment(props.params.segment)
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
// The 8 s window pauses while the approve area has focus or the pointer: reading the recap never times out.
// Focus and pointer are tracked apart: the pointer leaving must not restart the timer while focus stays inside.
const held = { focus: false, pointer: false }
function armTimer() {
  clearTimeout(confirmTimer)
  if (held.focus || held.pointer) return
  confirmTimer = setTimeout(() => {
    cancelConfirm()
    timedOut.value = true
  }, 8000)
}
function hold(kind, on) {
  held[kind] = on
  if (confirming.value) armTimer()
}
function onApprove() {
  if (!confirming.value) {
    confirming.value = true
    timedOut.value = false
    armedAt = Date.now()
    armTimer()
    return
  }
  if (Date.now() - armedAt < 400) return // a double-click must not arm and confirm in one gesture
  cancelConfirm()
  approve()
}
watch([canApprove, mode, sendAtLocal, draftB, () => campaign.value?.rule], () => {
  cancelConfirm()
  timedOut.value = false
})
onBeforeUnmount(() => clearTimeout(confirmTimer))

async function approve() {
  approving.value = true
  problem.value = ''
  try {
    await api.approve(campaign.value.id, campaign.value.version, sendAt.value)
    location.hash = `#/send/${campaign.value.id}`
  } catch (e) {
    problem.value = e.message
  } finally {
    approving.value = false
  }
}

async function loadLists() {
  try {
    ;[segments.value, templates.value] = await Promise.all([api.segments.list(), api.templates.list()])
  } catch {
    /* the composer works without them */
  }
}

async function useTemplate(id) {
  try {
    const list = templates.value.length ? templates.value : await api.templates.list()
    const t = list.find((x) => x.id === id)
    if (t) brief.value = t.brief
  } catch {
    /* keep an empty brief */
  }
}

// A segment replaces the conditions only. The campaign keeps its channels: applying a
// segment must never silently add or drop SMS or email.
const segmentRule = (seg) => ({ ...seg.rule, channels: campaign.value.rule.channels })
async function applySegment(seg) {
  await applyRule(segmentRule(seg))
  if (!problem.value) toast?.push({ text: `“${seg.name}” applied`, body: 'Conditions replaced; channels kept.', tone: 'ok' })
}
async function applyQueuedSegment(id) {
  let seg
  try {
    seg = (await api.segments.list()).find((x) => x.id === id)
  } catch {
    seg = null
  }
  if (!seg) {
    toast?.push({ text: "Segment no longer exists; kept Claude's audience", tone: 'error' })
    return
  }
  try {
    campaign.value = await api.putRule(campaign.value.id, segmentRule(seg), campaign.value.version)
  } catch (e) {
    toast?.push({ text: `Could not apply “${seg.name}”`, body: e.message, tone: 'error' })
  }
}
async function saveSegment() {
  segError.value = ''
  try {
    const seg = await api.segments.create(segName.value.trim(), campaign.value.rule)
    segments.value = [...segments.value, seg]
    segOpen.value = false
    segName.value = ''
    toast?.push({ text: `Saved “${seg.name}” to Audiences`, tone: 'ok' })
  } catch (e) {
    segError.value = e.code === 'name_taken' ? 'That name is already used.' : e.message
  }
}
const stepGo = (id) => document.getElementById(id)?.scrollIntoView({ behavior: 'smooth', block: 'start' })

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
  <div>
    <div class="page-h">
      <div>
        <h1>{{ campaign ? (brief.split('\n')[0] || 'Draft') : 'New campaign' }}</h1>
        <p>{{ campaign ? `Draft No. ${campaign.id}` : 'Write the intent; Claude proposes the audience and the copy, you decide.' }}</p>
      </div>
    </div>
    <StepBar :done="stepsDone" @go="stepGo" />

    <div class="comp">
      <div class="comp-main">
        <UiCard id="step-brief" title="Brief" sub="Who it is for, the offer and the tone, in Turkish or English.">
          <div class="field">
            <label for="brief" class="sr">Campaign brief</label>
            <textarea id="brief" v-model="brief" class="input" rows="5" maxlength="2000"
              placeholder="e.g. Remind İstanbul shoppers who left items in their cart in the last 30 days; 30% off; warm and short." />
          </div>
          <div class="row-actions">
            <button type="button" class="btn" :class="campaign ? 'btn-s' : 'btn-p'" :disabled="!brief.trim() || stage === 'reading' || stage === 'writing'" @click="guarded('brief', generate)">
              {{ stage === 'reading' ? 'Reading the brief…' : replaceArmed === 'brief' ? 'Replace edited drafts' : campaign ? 'Update from brief' : 'Create campaign' }}
            </button>
            <label v-if="!campaign && templates.length" class="tpl-pick">
              <span class="sr">Start from a template</span>
              <select class="select sm" @change="useTemplate(Number($event.target.value)); $event.target.value = ''">
                <option value="">Start from a template…</option>
                <option v-for="t in templates" :key="t.id" :value="t.id">{{ t.name }}</option>
              </select>
            </label>
          </div>
          <p v-if="problem && !campaign" class="notice notice-err" role="alert">
            {{ problem }} <a v-if="notFound" href="#/campaigns">See all campaigns</a>
          </p>
          <button v-if="!brief && !campaign" type="button" class="example" data-test="sample" @click="brief = sample">
            <UiIcon name="pen" :size="15" /><span><b>Use the sample brief:</b> “{{ sample }}”</span>
          </button>
          <p v-if="replaceArmed" class="notice" role="status">This writes new drafts and your edits are lost. Click again to replace them, or keep editing.</p>
          <div v-if="unsupported.length" class="notice notice-err" role="alert">
            <p><strong>Claude couldn't turn this into an audience:</strong> {{ unsupported.join('; ') }}</p>
            <p>The audience can use city, age, language and cart, purchase or product-view activity. Rewrite that part and try again.</p>
          </div>
        </UiCard>

        <UiCard v-if="campaign" id="step-audience" class="audience-card" title="Audience" sub="Every condition must hold. Consent is checked in code, again at send time.">
          <div class="aud-grid">
            <div class="reach" aria-live="polite">
              <p class="count"><span class="big num">{{ n(campaign.counts.total) }}</span> {{ campaign.counts.total === 1 ? 'person matches' : 'people match' }}</p>
              <p v-if="!campaign.counts.total" class="notice" data-test="nobody">
                Nobody matches every condition. Remove a condition or widen one (a longer time window, a wider age range, another city).
              </p>
              <ul class="consent" aria-label="Opted in per channel">
                <li v-for="c in consentRows" :key="c.ch" class="reach-ch" :data-test="`consent-${c.ch}`">
                  <span>{{ c.label }}</span>
                  <span class="track" :class="{ alt: c.ch === 'email' }" aria-hidden="true"><span class="fill" :class="c.ch" :style="{ width: c.pct + '%' }" /></span>
                  <span class="num muted">{{ n(c.count) }} of {{ n(campaign.counts.total) }}</span>
                </li>
              </ul>
            </div>
            <RuleChips :rule="campaign.rule" :busy="ruleBusy" :disabled="stage === 'writing'" @apply="applyRule" @dirty="ruleDirty = $event" />
          </div>
          <div class="segrow">
            <label v-if="segments.length"><span class="sr">Apply a saved segment</span>
              <select class="select sm" data-test="apply-segment" :disabled="stage === 'writing' || ruleBusy"
                @change="applySegment(segments.find((x) => x.id === Number($event.target.value))); $event.target.value = ''">
                <option value="">Apply a saved segment…</option>
                <option v-for="sg in segments" :key="sg.id" :value="sg.id">{{ sg.name }}</option>
              </select>
            </label>
            <button type="button" class="btn btn-sm btn-g" data-test="save-segment" :disabled="ruleDirty"
              :title="ruleDirty ? 'Update the audience first' : null" @click="segOpen = true"><UiIcon name="bookmark" :size="14" />Save as segment</button>
          </div>
          <div v-if="regenerate" class="notice">
            <p>The audience now has different languages than the drafts.</p>
            <button type="button" class="btn btn-sm btn-s" @click="guarded('write', write)">{{ replaceArmed === 'write' ? 'Replace edited drafts' : 'Write drafts again' }}</button>
          </div>
        </UiCard>

        <UiCard id="step-draft" ref="writeEl" class="write" title="Draft" tabindex="-1">
          <template #actions>
            <button v-if="campaign" type="button" class="btn btn-sm btn-g phone-only" data-test="jump-preview" @click="jump(seeEl)">See the preview</button>
          </template>
          <div v-if="!campaign" class="guide" data-test="guide">
            <p>Claude reads the brief and proposes two things. You check both, edit what you like, and approve.</p>
            <dl class="dl">
              <dt>Who gets it</dt>
              <dd>City, age, language, and whether someone added to cart, purchased or viewed a product in the last days.</dd>
              <dt>What they read</dt>
              <dd>An SMS (up to 160 characters) and an email, in Turkish and English when the audience speaks both. Optionally an A/B test on one element.</dd>
            </dl>
          </div>
          <div v-else-if="stage === 'idle' && !campaign.content" class="notice">
            <p>No drafts yet. Write them now; if Claude fails again, shorten the brief or change the audience.</p>
            <button type="button" class="btn btn-sm btn-p" @click="write">Write drafts</button>
          </div>
          <div v-else class="draft-grid">
            <div class="editor">
              <div v-if="draftB" class="tabrow">
                <div class="tabs-u" role="tablist" aria-label="A/B variant" @keydown="tabKeys">
                  <button id="tab-a" role="tab" type="button" :aria-selected="side === 'a'" :aria-controls="panelIds" :tabindex="side === 'a' ? 0 : -1"
                    :class="{ active: side === 'a' }" @click="side = 'a'">A · control</button>
                  <button id="tab-b" role="tab" type="button" :aria-selected="side === 'b'" :aria-controls="panelIds" :tabindex="side === 'b' ? 0 : -1"
                    :class="{ active: side === 'b' }" @click="side = 'b'">
                    B · tests {{ ELEMENT_NAME[draftB.varies] ?? '…' }}</button>
                </div>
                <button v-if="stage === 'ready'" type="button" class="btn btn-sm btn-g" @click="dropB">Send A only</button>
              </div>
              <p v-if="draftB && stage === 'ready'" class="field-h">
                Half the audience gets A, half gets B. Only the {{ ELEMENT_NAME[draftB.varies] }} differs; the live view compares click-through rates.
              </p>
              <p v-if="side === 'b' && bVariesErrors.length" class="field-e" role="alert">{{ bVariesErrors.join(' ') }}</p>
              <div class="tabs-u" role="tablist" aria-label="Language" @keydown="tabKeys">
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
            </div>
            <div ref="seeEl" class="see" tabindex="-1" aria-label="Preview">
              <button type="button" class="btn btn-sm btn-g phone-only" data-test="jump-drafts" @click="jump(writeEl?.$el ?? writeEl)">Back to drafts</button>
              <PreviewStage :sms="shown('sms', 'body')" :subject="shown('email', 'subject')" :body="shown('email', 'body')"
                :channels="channels" :parts="stageParts" :person="preview" :placeholder="stage === 'reading' || (stage === 'idle' && !campaign.content)"
                @update:person="Object.assign(preview, $event)" />
            </div>
          </div>
        </UiCard>
      </div>

      <footer v-if="campaign" id="step-approve" class="card summary" :class="{ armed: confirming }" data-test="summary"
        @keydown.esc="cancelConfirm" @focusin="hold('focus', true)" @focusout="hold('focus', false)" @mouseenter="hold('pointer', true)" @mouseleave="hold('pointer', false)">
        <div class="card-h"><div><h2 class="card-t">Approve</h2><p class="card-s">What this send commits to</p></div></div>
        <div class="card-b">
          <p class="sr" data-test="recap">{{ messages(total) }}: {{ recap }}</p>
          <dl aria-hidden="true">
            <div class="sum-row"><dt>People</dt><dd class="num">{{ n(campaign.counts.total) }}</dd></div>
            <div v-if="channels.includes('sms')" class="sum-row"><dt>SMS</dt><dd class="num">{{ n(campaign.counts.sms) }}<small v-if="smsParts" class="muted"> · {{ smsParts }}</small></dd></div>
            <div v-if="channels.includes('email')" class="sum-row"><dt>Email</dt><dd class="num">{{ n(campaign.counts.email) }}</dd></div>
            <div v-if="languages.length" class="sum-row"><dt>Languages</dt><dd>{{ languages.map((l) => langName[l] ?? l).join(', ') }}</dd></div>
            <div v-if="draftB?.varies" class="sum-row"><dt>A/B test</dt><dd>{{ ELEMENT_NAME[draftB.varies] }}</dd></div>
            <div class="sum-row"><dt>Send</dt><dd>{{ mode === 'now' ? 'Now' : sendAt ? formatIstanbul(sendAt) + ' (Istanbul)' : 'Time not set' }}</dd></div>
          </dl>
          <fieldset class="when">
            <legend class="sr">When to send</legend>
            <label class="radio"><input id="when-now" v-model="mode" type="radio" name="when" value="now" />Send now</label>
            <label class="radio"><input id="when-schedule" v-model="mode" type="radio" name="when" value="schedule" />Schedule</label>
            <label v-if="mode === 'schedule'" class="field at">
              <span class="field-h">Send at (Istanbul time)</span>
              <input id="send-at" v-model="sendAtLocal" class="input sm" type="datetime-local" />
            </label>
          </fieldset>
          <p v-if="confirming" class="who" data-test="confirm-who">
            To {{ n(campaign.counts.total) }} {{ campaign.counts.total === 1 ? 'person' : 'people' }}: {{ campaign.description?.length ? campaign.description.join(' · ') : 'everyone' }}<template v-if="smsFirst">. SMS: “{{ smsFirst }}”</template>
          </p>
          <p v-if="problem" class="field-e" role="alert">{{ problem }}</p>
          <div v-else class="status" aria-live="polite">
            <p v-if="stage === 'reading' || stage === 'writing'">Drafts are still being written.</p>
            <p v-else-if="ruleDirty" data-test="rule-dirty">Update the audience to approve.</p>
            <p v-else-if="mode === 'schedule' && !sendAtLocal">Pick a send time.</p>
            <p v-else-if="mode === 'schedule' && !scheduleOK" class="bad">Pick a time between 1 minute and 30 days from now.</p>
            <p v-else-if="saving">Saving…</p>
            <p v-else-if="total === 0">Nobody to send to. Widen the audience to approve.</p>
            <p v-else-if="stage === 'idle' && !campaign.content">Write the drafts first.</p>
            <p v-else-if="stage === 'ready' && !canApprove">Fix the highlighted fields to approve.</p>
            <p v-else-if="confirming" class="confirm-note">Check the summary, then confirm. Back or Esc cancels.</p>
            <p v-else-if="timedOut">Confirm timed out. Nothing was sent; click again to send.</p>
            <p v-else>Nothing is sent until you approve. Consent is checked again at send time.</p>
          </div>
          <div class="acts">
            <button type="button" class="btn btn-p go" :class="{ confirming }" :disabled="!canApprove || approving" @click="onApprove">
              {{ confirming ? confirmLabel : approveLabel }}
            </button>
            <button v-if="confirming" type="button" class="btn btn-s" @click="cancelConfirm">Back</button>
            <button v-if="dirty && !saving" type="button" class="btn btn-s" @click="queueSave">Save edits</button>
          </div>
        </div>
      </footer>
    </div>

    <div v-if="campaign" class="mbar">
      <div class="grow"><b class="num">{{ messages(total) }}</b><br><span class="muted">{{ canApprove ? 'Ready to approve' : 'Not ready yet' }}</span></div>
      <button type="button" class="btn btn-s" @click="stepGo('step-approve')">Review</button>
    </div>

    <UiModal :open="segOpen" title="Save audience as segment" icon="bookmark" tone="accent" @close="segOpen = false">
      <div class="field" :class="{ err: !!segError }">
        <label for="seg-name" class="field-l">Segment name</label>
        <input id="seg-name" v-model="segName" class="input" maxlength="60" data-autofocus :aria-invalid="!!segError" @keydown.enter="segName.trim() && saveSegment()" />
        <p v-if="segError" class="field-e" data-test="seg-error">{{ segError }}</p>
        <p v-else class="field-h">Saved with the current conditions and channels.</p>
      </div>
      <template #foot>
        <button type="button" class="btn btn-s" @click="segOpen = false">Cancel</button>
        <button type="button" class="btn btn-p" data-test="seg-save" :disabled="!segName.trim()" @click="saveSegment">Save segment</button>
      </template>
    </UiModal>
  </div>
</template>

<style scoped>
.comp { margin-top: 0; }
.page-h h1 { display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; }
.row-actions { display: flex; gap: var(--s3); align-items: center; flex-wrap: wrap; margin-top: var(--s3); }
.tpl-pick .select { width: auto; }
.example { margin-top: var(--s3); }
.notice { margin: var(--s3) 0 0; padding: 10px 12px; border-radius: var(--r1); background: var(--warn-bg); color: var(--warn); font-size: 13.5px; display: grid; gap: 8px; justify-items: start; }
.notice p { margin: 0; }
.notice-err { background: var(--err-bg); color: var(--err); }
.notice a { color: inherit; font-weight: 600; }
.aud-grid { display: grid; grid-template-columns: minmax(0, 1fr); gap: var(--s4); }
.count { display: flex; align-items: baseline; gap: 8px; color: var(--text-2); }
.consent { list-style: none; margin: 0; padding: 0; display: grid; gap: 6px; }
.consent .fill { display: block; height: 100%; background: var(--accent); border-radius: 4px; }
.track.alt .fill { background: var(--alt); }
.segrow { margin-top: var(--s4); padding-top: var(--s3); border-top: 1px solid var(--line); }
.segrow .select { width: auto; }
.tabrow { display: flex; flex-wrap: wrap; align-items: center; gap: 0 12px; border-bottom: 1px solid var(--line); }
.tabrow .tabs-u { border-bottom: 0; }
.tabrow .btn { margin-left: auto; }
.tabs-u { display: flex; gap: 2px; align-items: center; border-bottom: 1px solid var(--line); flex-wrap: wrap; }
.tabs-u button { white-space: nowrap; border: 0; background: none; padding: 8px 12px; font-weight: 500; color: var(--text-3); cursor: pointer; border-bottom: 2px solid transparent; margin-bottom: -1px; }
.tabs-u button:hover:not(.active) { color: var(--text); }
.tabs-u button.active { color: var(--text); border-bottom-color: var(--accent); font-weight: 600; }
.writing { margin-left: auto; color: var(--accent-ink); font: 12.5px var(--mono); }
.drafts { display: flex; flex-direction: column; gap: var(--s4); }
.see:focus, .write:focus { outline: none; }
.summary dl { margin: 0; }
.summary .num small { font-weight: 400; }
.when { border: 0; margin: var(--s3) 0 0; padding: 0; display: flex; gap: var(--s2) var(--s4); flex-wrap: wrap; align-items: center; }
.radio { display: inline-flex; gap: 6px; align-items: center; font-size: 13.5px; cursor: pointer; }
.at { flex-basis: 100%; }
.who { margin: var(--s3) 0 0; font-size: 13px; color: var(--text); background: var(--accent-weak); padding: 8px 10px; border-radius: var(--r1); overflow-wrap: anywhere; }
.status { margin-top: var(--s3); font-size: 13px; color: var(--text-3); }
.status p { margin: 0; }
.status .bad { color: var(--err); }
.confirm-note { color: var(--text) !important; font-weight: 600; }
.acts { display: flex; flex-direction: column; gap: var(--s2); margin-top: var(--s3); }
.acts .btn { width: 100%; white-space: normal; height: auto; min-height: 38px; padding: 8px 14px; }
.summary.armed { box-shadow: 0 0 0 2px var(--accent), var(--sh1); }
.phone-only { display: none; }
@media (max-width: 900px) {
  .phone-only { display: inline-flex; }
}
@media (prefers-reduced-motion: reduce) { * { scroll-behavior: auto; } }
</style>

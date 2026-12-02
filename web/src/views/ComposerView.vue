<script setup>
import { computed, onBeforeUnmount, onMounted, reactive, ref, toRaw, watch } from 'vue'
import { api, stream } from '../api.js'
import { encoding, partialB, partialContent, render, variesLabel } from '../lib/sms.js'
import { formatIstanbul, istanbulToISO } from '../lib/time.js'
import AudienceBuilder from '../components/AudienceBuilder.vue'
import ChannelEditor from '../components/ChannelEditor.vue'
import StepBar from '../components/StepBar.vue'
import PreviewStage from '../components/PreviewStage.vue'
import UiCard from '../components/ui/UiCard.vue'
import UiIcon from '../components/ui/UiIcon.vue'
import UiModal from '../components/ui/UiModal.vue'
import UiSkeleton from '../components/ui/UiSkeleton.vue'
import UiSegmented from '../components/ui/UiSegmented.vue'
import UiSwitch from '../components/ui/UiSwitch.vue'
import { useToast } from '../lib/toast.js'
import { workspace } from '../lib/workspace.js'
import { LANG_NAME as langName, nameOf } from '../lib/campaign.js'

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
const unsupported = ref([])
const draft = ref({}) // content shown in the editors (streaming or editable)
const draftB = ref(null) // A/B variant {varies: [one element per channel], content}, or null for A only
// Campaigns saved before per-channel A/B kept one element as a string.
const asB = (b) => (b ? { ...structuredClone(toRaw(b)), varies: b.varies ?? [] } : null)
const abState = ref('idle') // 'writing' while Claude writes B
const abError = ref('')
let closeVariant = () => {}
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
const people = ref([]) // a few matching users, from /audience/count; null when that failed

// One step on screen at a time. Brief is always open; the rest open once the campaign exists.
const STEPS = ['brief', 'audience', 'drafts', 'approve']
const STEP_NAME = { brief: 'Brief', audience: 'Audience', drafts: 'Drafts', approve: 'Approve' }
const step = ref('brief')
const canGo = (s) => s === 'brief' || !!campaign.value
const next = computed(() => STEPS[STEPS.indexOf(step.value) + 1])
const stepbar = ref(null)
// Steps the marketer has opened. A step gets its tick only once seen, not merely because it validates.
const visited = reactive(new Set(['brief']))
function go(s) {
  if (!canGo(s) || s === step.value) return
  if (step.value === 'approve') cancelConfirm()
  step.value = s
  visited.add(s)
  stepbar.value?.$el?.scrollIntoView?.({ block: 'nearest' }) // a long step left the bar off screen
}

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
    draftB.value = asB(campaign.value.content_b)
    lang.value = campaign.value.languages.includes('tr') ? 'tr' : (campaign.value.languages[0] ?? 'tr')
    stage.value = campaign.value.content ? 'ready' : 'idle'
    edited.value = !!campaign.value.content
    step.value = 'drafts' // a reopened draft is reopened to edit its copy
    visited.add('drafts')
  } catch (e) {
    notFound.value = e.status === 404
    problem.value = notFound.value ? `Campaign ${props.id} doesn't exist. It may have been deleted.` : e.message
  }
})
const notFound = ref(false)
let closeStream = () => {}
onBeforeUnmount(() => closeStream())

// Turkish, English, German, whatever order the server lists them in.
const languages = computed(() => Object.keys(langName).filter((l) => campaign.value?.languages?.includes(l)))
const channels = computed(() => campaign.value?.rule.channels ?? [])
const total = computed(() => (campaign.value ? campaign.value.counts.sms + campaign.value.counts.email : 0))
const serverErrors = (path) => (campaign.value?.errors ?? []).filter((e) => e.path === path).map((e) => e.msg)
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
const varied = (ch, f) => !!draftB.value?.varies?.includes(elementOf(ch, f))
const locked = (ch, f) => side.value === 'b' && !varied(ch, f)
// While editing B, the element under test shows A's version above it, so the difference is visible.
const compareA = (l, ch, f) =>
  side.value === 'b' && varied(ch, f) ? (draft.value?.[l]?.[ch]?.[f] ?? '') : undefined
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
  () => stage.value === 'ready' && abState.value !== 'writing' && !saving.value && !dirty.value &&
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
  audience: visited.has('audience') && !!campaign.value && total.value > 0 && !campaign.value.rule.unsupported?.length,
  drafts: visited.has('drafts') && draftsReady.value,
}))

// The campaign name, edited in the summary and saved in the same queue as the copy.
const nameDraft = ref('')
const nameError = ref('')
watch(() => campaign.value?.name, (v) => (nameDraft.value = v ?? ''), { immediate: true })
function saveName() {
  const v = nameDraft.value.trim()
  nameError.value = ''
  if (!v) return (nameError.value = 'Give the campaign a name.')
  if (v === campaign.value.name) return
  saveChain = saveChain.then(async () => {
    try {
      campaign.value = await api.putName(campaign.value.id, v, campaign.value.version)
    } catch (e) {
      nameError.value = e.status === 409 ? 'This campaign was changed elsewhere. Reload the page.' : e.message
    }
  })
  return saveChain
}

function dropB() {
  closeVariant()
  abState.value = 'idle'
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
      ? await serial(() => api.putBrief(campaign.value.id, brief.value, campaign.value.version))
      : await api.create(brief.value)
    // A reload reopens this draft, and the ?segment= that started it is not applied to another one (#70).
    // replaceState fires no hashchange, so the view keeps running (the breadcrumb updates on the next navigation).
    if (isNew) history.replaceState(null, '', `#/compose/${campaign.value.id}`)
    if (isNew) workspace.campaigns++ // the sidebar count; only the Campaigns page recounts from the server (#74)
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
      draft.value = partialContent(buf)
    },
    done: (d) => {
      closeStream()
      draft.value = d.content
      edited.value = false
      draftB.value = null // new drafts start without an A/B test
      // The event carries everything that changed; no follow-up GET that could fail and leave us stuck (#64).
      campaign.value = { ...campaign.value, content: d.content, content_b: null, version: d.version, errors: d.errors }
      stage.value = 'ready'
    },
    error: (d) => {
      closeStream()
      // Put the saved copy back; a half-streamed pair must not be edited or saved over it.
      draft.value = structuredClone(toRaw(campaign.value?.content) ?? {})
      draftB.value = asB(campaign.value?.content_b)
      stage.value = campaign.value?.content ? 'ready' : 'idle'
      problem.value = d?.message ?? 'Lost the connection while writing drafts. Try again.'
      if (d?.details) problem.value += ' ' + describeErrors(d.details)
    },
  })
}

// The A/B switch. On: save pending edits, then Claude writes B from the saved A, one changed
// element per channel. Off: B is dropped and everyone gets A.
async function toggleAB(on) {
  abError.value = ''
  if (!on) return dropB()
  if (dirty.value) {
    clearTimeout(saveTimer)
    queueSave()
    await saveChain
    if (dirty.value) return (abError.value = 'Save your edits first; version B is written from them.')
  }
  abState.value = 'writing'
  side.value = 'b'
  draftB.value = { varies: [], content: {} }
  let buf = ''
  let round = 1
  closeVariant = stream(`/campaigns/${campaign.value.id}/variant`, {
    delta: (d) => {
      if (d.attempt !== round) {
        round = d.attempt
        buf = ''
      }
      buf += d.text
      draftB.value = partialB(buf)
    },
    done: (d) => {
      closeVariant()
      draftB.value = asB(d.content_b)
      campaign.value = { ...campaign.value, content_b: d.content_b, version: d.version, errors: d.errors }
      abState.value = 'idle'
    },
    error: (d) => {
      closeVariant()
      draftB.value = null
      side.value = 'a'
      abState.value = 'idle'
      abError.value = (d?.message ?? 'Lost the connection while writing version B.') + (d?.details ? ' ' + describeErrors(d.details) : '')
    },
  })
}
onBeforeUnmount(() => closeVariant())

async function applyRule(rule) {
  ruleBusy.value = true
  problem.value = ''
  try {
    campaign.value = await serial(() => api.putRule(campaign.value.id, rule, campaign.value.version))
    regenerate.value = campaign.value.regenerate_suggested
    // The server drops B when the channels change: it tested the old set.
    if (draftB.value && !campaign.value.content_b) {
      draftB.value = null
      side.value = 'a'
      toast?.push({ text: 'A/B test turned off', body: 'The channels changed. Turn it on again in Drafts to test them.', tone: 'warn' })
    }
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
// Other version-checked writes (brief, rule) queue behind the saves too, and read the version when they run (#75).
function serial(write) {
  const run = saveChain.then(write)
  saveChain = run.catch(() => {}) // a failed write is reported by its caller; the chain goes on
  return run
}

function edit(l, channel, field, value) {
  cancelConfirm()
  disarmReplace()
  edited.value = true
  // A language the audience gained after the drafts were written has no entry yet (#62).
  const put = (c) => (((c[l] ??= {})[channel] ??= {})[field] = value)
  if (side.value === 'b') put(draftB.value.content)
  else {
    put(draft.value)
    if (draftB.value && !varied(channel, field)) put(draftB.value.content)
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
// The first click only opens the confirm; the second sends. Only the second says "send".
const approveLabel = computed(() => (mode.value === 'schedule' ? 'Review and schedule…' : 'Review and approve…'))
const confirmLabel = computed(() =>
  mode.value === 'schedule'
    ? `Confirm: schedule ${messages(total.value)}${sendAt.value ? ' for ' + formatIstanbul(sendAt.value) : ''}`
    : `Confirm: send ${messages(total.value)}`,
)
// What the total is made of: "11 messages: 5 SMS + 6 emails to 10 people".
const approveTotal = computed(() => {
  const c = campaign.value?.counts
  if (!c) return ''
  const parts = [channels.value.includes('sms') && `${n(c.sms)} SMS`, channels.value.includes('email') && `${n(c.email)} email${c.email === 1 ? '' : 's'}`]
  return `${messages(total.value)}: ${parts.filter(Boolean).join(' + ')} to ${n(c.total)} ${c.total === 1 ? 'person' : 'people'}${draftB.value ? ' · A/B test, 50/50' : ''}`
})
// The words people read, per language and version, filled in for the preview person.
const proof = computed(() =>
  languages.value.map((l) => {
    const rows = []
    const add = (label, ch, f) => {
      const a = render(draft.value?.[l]?.[ch]?.[f] ?? '', preview)
      const b = draftB.value?.varies?.includes(elementOf(ch, f)) ? render(draftB.value.content?.[l]?.[ch]?.[f] ?? '', preview) : null
      rows.push({ label, a, b })
    }
    if (channels.value.includes('sms')) add('SMS', 'sms', 'body')
    if (channels.value.includes('email')) add('Email subject', 'email', 'subject')
    return { l, name: langName[l] ?? l, rows }
  }),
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
  if (draftB.value?.varies?.length) parts.push(`A/B on ${variesLabel(draftB.value.varies)}`)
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
    campaign.value = await serial(() => api.putRule(campaign.value.id, segmentRule(seg), campaign.value.version))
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
// The sample follows the applied rule. Only the latest answer counts when rules change quickly.
let peopleSeq = 0
watch(() => campaign.value && JSON.stringify(campaign.value.rule), async (key) => {
  const seq = ++peopleSeq
  if (!key) return
  try {
    const r = await api.countRule(campaign.value.rule)
    if (seq === peopleSeq) people.value = r.sample ?? []
  } catch {
    if (seq === peopleSeq) people.value = null // the sample is a help; the counts above stay authoritative
  }
})
const approveArea = ref(null)
const toApprove = () => approveArea.value?.scrollIntoView?.({ block: 'nearest' })

// The first line of the SMS on screen, for the confirm step: what people read first.
const smsFirst = computed(() => {
  const t = render(field(lang.value, 'sms', 'body'), preview).split('\n')[0]
  return t.length > 90 ? t.slice(0, 89) + '…' : t
})

// The stage shows the language and A/B side on screen, filled in for the sample person.
const shown = (ch, f) => render(field(lang.value, ch, f), preview)
// The live preview shows one channel: the one picked, or the one being edited.
const previewCh = ref('sms')
const liveCh = computed(() => (channels.value.includes(previewCh.value) ? previewCh.value : channels.value[0] ?? 'sms'))
const followFocus = (e) => {
  const m = /-(sms|subject|body)$/.exec(e.target?.id ?? '')
  if (m) previewCh.value = m[1] === 'sms' ? 'sms' : 'email'
}
const previewEmpty = computed(() => stage.value === 'reading' || (stage.value === 'idle' && !campaign.value?.content))
const stageParts = computed(() => partsOf(field(lang.value, 'sms', 'body')))
const field = (l, ch, f) => (side.value === 'b' ? draftB.value?.content : draft.value)?.[l]?.[ch]?.[f] ?? ''
</script>

<template>
  <div>
    <div class="page-h">
      <div>
        <h1>{{ campaign ? nameOf(campaign) : 'New campaign' }}</h1>
        <p>{{ campaign ? `Draft No. ${campaign.id}` : 'Write the intent; Claude proposes the audience and the copy, you decide.' }}</p>
      </div>
    </div>
    <StepBar ref="stepbar" :current="step" :done="stepsDone" :can-go="canGo" @go="go" />

    <div class="comp">
      <div class="comp-main">
        <div v-show="step === 'brief'" class="comp-main" data-step="brief">
          <UiCard id="step-brief" title="Brief" sub="Who it is for, the offer and the tone, in Turkish or English.">
            <div class="field">
              <div class="field-l"><label for="brief">What should this campaign do?</label><span class="field-c num">{{ n(brief.length) }} / 2,000</span></div>
              <textarea id="brief" v-model="brief" class="input" rows="5" maxlength="2000"
                placeholder="e.g. Remind İstanbul shoppers who left items in their cart in the last 30 days; 30% off; warm and short." />
            </div>
            <button v-if="!brief && !campaign" type="button" class="example" data-test="sample" @click="brief = sample">
              <UiIcon name="pen" :size="15" /><span><b>Use the sample brief:</b> “{{ sample }}”</span>
            </button>
            <p v-if="problem && !campaign" class="notice notice-err" role="alert">
              {{ problem }} <a v-if="notFound" href="#/campaigns">See all campaigns</a>
            </p>
            <p v-if="replaceArmed" class="notice" role="status">This writes new drafts and your edits are lost. Click again to replace them, or keep editing.</p>
            <div v-if="unsupported.length" class="notice notice-err" role="alert">
              <p><strong>Claude couldn't turn this into an audience:</strong> {{ unsupported.join('; ') }}</p>
              <p>The audience can use city, age, language and cart, purchase or product-view activity. Rewrite that part and try again.</p>
            </div>
            <template #foot>
              <label v-if="!campaign && templates.length" class="tpl-pick">
                <span class="sr">Start from a template</span>
                <select class="select sm" @change="useTemplate(Number($event.target.value)); $event.target.value = ''">
                  <option value="">Start from a template…</option>
                  <option v-for="t in templates" :key="t.id" :value="t.id">{{ t.name }}</option>
                </select>
              </label>
              <button type="button" class="btn foot-go" :class="campaign ? 'btn-s' : 'btn-p'" :disabled="!brief.trim() || stage === 'reading' || stage === 'writing'" @click="guarded('brief', generate)">
                <UiIcon name="pen" :size="15" />{{ stage === 'reading' ? 'Reading the brief…' : replaceArmed === 'brief' ? 'Replace edited drafts' : campaign ? 'Update from brief' : 'Create campaign' }}
              </button>
            </template>
          </UiCard>

          <UiCard v-if="stage === 'reading'" title="Claude is reading the brief" sub="An audience rule and the drafts, each checked before you see them." aria-busy="true">
            <div class="gen-grid">
              <div><div class="sec-t">Audience</div><UiSkeleton :rows="3" /></div>
              <div><div class="sec-t">SMS · Email</div><UiSkeleton :rows="4" /></div>
            </div>
          </UiCard>
          <UiCard v-else-if="campaign" title="Claude's proposal" data-test="proposal">
            <template #head><p class="valid"><UiIcon name="check" :size="14" />Audience checked against the allowed fields</p></template>
            <div class="gen-grid">
              <div>
                <div class="sec-t">Audience · {{ n(campaign.counts.total) }} {{ campaign.counts.total === 1 ? 'person' : 'people' }}</div>
                <div class="chips">
                  <span v-for="d in campaign.description ?? []" :key="d" class="chip">{{ d }}</span>
                  <span v-if="!campaign.description?.length" class="chip">Everyone</span>
                </div>
              </div>
              <div>
                <div class="sec-t">{{ channels.includes('sms') ? 'SMS' : 'Email subject' }} · {{ langName[lang] ?? lang }}</div>
                <div class="mini-msg">{{ (channels.includes('sms') ? draft?.[lang]?.sms?.body : draft?.[lang]?.email?.subject) || (stage === 'writing' ? 'Claude is writing…' : 'No drafts yet.') }}</div>
              </div>
            </div>
            <template #foot>
              <button type="button" class="btn btn-p foot-go" @click="go('audience')">Check the audience<UiIcon name="chevR" :size="15" /></button>
            </template>
          </UiCard>
          <UiCard v-else title="How it works">
            <dl class="dl how" data-test="guide">
              <dt>Who gets it</dt>
              <dd>City, age, language, and whether someone added to cart, purchased or viewed a product in the last days.</dd>
              <dt>What they read</dt>
              <dd>An SMS (up to 160 characters) and an email, in each language the audience speaks: Turkish, English or German. Optionally an A/B test on one element.</dd>
              <dt>Who decides</dt>
              <dd>You. Nothing is sent until you approve, and consent is checked again at send time.</dd>
            </dl>
          </UiCard>
        </div>

        <div v-show="step === 'audience'" class="comp-main" data-step="audience">
          <template v-if="campaign">
            <UiCard title="Saved segments" sub="Applying one replaces the conditions. The channels stay.">
              <template #actions>
                <button type="button" class="btn btn-s btn-sm" data-test="save-segment" :disabled="ruleDirty"
                  :title="ruleDirty ? 'Update the audience first' : null" @click="segOpen = true"><UiIcon name="bookmark" :size="14" />Save as segment</button>
              </template>
              <div v-if="segments.length" class="segrow">
                <button v-for="sg in segments" :key="sg.id" type="button" class="tog" :data-test="`apply-segment-${sg.id}`"
                  :disabled="stage === 'writing' || ruleBusy" @click="applySegment(sg)">{{ sg.name }}</button>
              </div>
              <p v-else class="muted small">No saved segments yet. Save this audience to use it again.</p>
            </UiCard>
            <div class="ab-grid">
              <UiCard id="step-audience" title="Conditions" sub="People must match every condition.">
                <AudienceBuilder :rule="campaign.rule" :busy="ruleBusy" :disabled="stage === 'writing'" @apply="applyRule" @dirty="ruleDirty = $event" />
                <div v-if="regenerate" class="notice">
                  <p>The audience now has different languages than the drafts.</p>
                  <button type="button" class="btn btn-sm btn-s" @click="guarded('write', write)">{{ replaceArmed === 'write' ? 'Replace edited drafts' : 'Write drafts again' }}</button>
                </div>
              </UiCard>
              <div class="reach">
                <UiCard class="audience-card" title="Reach">
                  <div aria-live="polite">
                    <p class="big num">{{ n(campaign.counts.total) }}</p>
                    <p class="muted reach-s">{{ campaign.counts.total === 1 ? 'person matches' : 'people match' }} every condition</p>
                    <p v-if="!campaign.counts.total" class="notice" data-test="nobody">
                      Nobody matches every condition. Remove a condition or widen one (a longer time window, a wider age range, another city).
                    </p>
                    <ul class="consent" aria-label="Opted in per channel">
                      <li v-for="c in consentRows" :key="c.ch" class="reach-ch" :data-test="`consent-${c.ch}`">
                        <span><UiIcon :name="c.ch === 'sms' ? 'phone' : 'mail'" :size="13" /> {{ c.label }}</span>
                        <span class="track" :class="{ alt: c.ch === 'email' }" aria-hidden="true"><span class="fill" :style="{ width: c.pct + '%' }" /></span>
                        <span class="num muted">{{ n(c.count) }} of {{ n(campaign.counts.total) }}</span>
                      </li>
                    </ul>
                    <p class="muted note">Only people who opted in get a message. Consent is checked in code, and again at send time.</p>
                  </div>
                </UiCard>
                <UiCard title="Who they are" :sub="people?.length ? `The first ${people.length} matches` : ''" :pad="false" data-test="people">
                  <p v-if="!people" class="muted empty">Could not load sample people.</p>
                  <p v-else-if="!people.length" class="muted empty">Nobody to show yet.</p>
                  <div v-else class="people-wrap">
                    <table class="people">
                      <thead><tr><th>Name</th><th>City</th><th><span class="sr">SMS</span><UiIcon name="phone" :size="13" /></th><th><span class="sr">Email</span><UiIcon name="mail" :size="13" /></th></tr></thead>
                      <tbody>
                        <tr v-for="(u, i) in people" :key="i">
                          <td><span class="who-n">{{ u.first_name }} {{ u.last_name }}</span><span class="muted who-m">{{ u.age }} · {{ langName[u.language] ?? u.language }}</span></td>
                          <td>{{ u.city }}</td>
                          <td><span :class="u.sms ? 'yes' : 'no'"><UiIcon :name="u.sms ? 'check' : 'x'" :size="14" /><span class="sr">SMS: {{ u.sms ? 'opted in' : 'no consent' }}</span></span></td>
                          <td><span :class="u.email ? 'yes' : 'no'"><UiIcon :name="u.email ? 'check' : 'x'" :size="14" /><span class="sr">Email: {{ u.email ? 'opted in' : 'no consent' }}</span></span></td>
                        </tr>
                      </tbody>
                    </table>
                  </div>
                </UiCard>
              </div>
            </div>
          </template>
        </div>

        <div v-show="step === 'drafts'" class="comp-main" data-step="drafts">
          <UiCard v-if="campaign" id="step-draft" class="write" title="Drafts" sub="Edit freely; limits are measured with the longest real name and city filled in." tabindex="-1">
            <template #actions>
              <UiSwitch v-if="stage !== 'idle' || campaign.content" data-test="ab-toggle" :model-value="!!draftB" :disabled="stage !== 'ready'"
                @update:model-value="toggleAB">A/B test<template #sub>{{ abState === 'writing' ? 'Claude is writing B…' : draftB ? 'Half get B' : 'Off' }}</template></UiSwitch>
            </template>
            <p v-if="abError" class="notice notice-err ab-err" role="alert" data-test="ab-error">{{ abError }}</p>
            <div v-if="stage === 'idle' && !campaign.content" class="notice">
              <p>No drafts yet. Write them now; if Claude fails again, shorten the brief or change the audience.</p>
              <button type="button" class="btn btn-sm btn-p" @click="write">Write drafts</button>
            </div>
            <div v-else class="drafts-wrap">
                <div v-if="draftB" class="tabrow">
                  <div class="tabs-u" role="tablist" aria-label="A/B variant" @keydown="tabKeys">
                    <button id="tab-a" role="tab" type="button" :aria-selected="side === 'a'" :aria-controls="panelIds" :tabindex="side === 'a' ? 0 : -1"
                      :class="{ active: side === 'a' }" @click="side = 'a'">A · control</button>
                    <button id="tab-b" role="tab" type="button" :aria-selected="side === 'b'" :aria-controls="panelIds" :tabindex="side === 'b' ? 0 : -1"
                      :class="{ active: side === 'b' }" @click="side = 'b'">
                      B · tests {{ variesLabel(draftB.varies) || '…' }}</button>
                  </div>
                  <span v-if="abState === 'writing'" class="writing" aria-live="polite">Claude is writing B…</span>
                </div>
                <p v-if="draftB && abState !== 'writing'" class="field-h">
                  Half the audience gets A, half gets B. B changes the {{ variesLabel(draftB.varies) }}, one element per channel; the live view compares click rates on each channel.
                </p>
                <p v-if="side === 'b' && bVariesErrors.length" class="field-e" role="alert">{{ bVariesErrors.join(' ') }}</p>
                <div class="tabs-u" role="tablist" aria-label="Language" @keydown="tabKeys">
                  <button v-for="l in languages" :id="`tab-lang-${l}`" :key="l" role="tab" type="button" :aria-selected="lang === l"
                    :aria-controls="`panel-${l}`" :tabindex="lang === l ? 0 : -1" :class="{ active: lang === l }" @click="lang = l">{{ langName[l] }}</button>
                  <span v-if="stage === 'writing'" class="writing" aria-live="polite">
                    Claude is writing{{ attempt > 1 ? ` (fixing round ${attempt - 1})` : '' }}…
                  </span>
                </div>
                <div class="draft-cols">
                  <div class="eds-col" @focusin="followFocus">
                    <template v-for="l in languages" :key="l">
                      <div v-show="lang === l" :id="`panel-${l}`" class="drafts" role="tabpanel" :aria-labelledby="`tab-lang-${l}`">
                        <ChannelEditor v-if="channels.includes('sms')" :id="`${pre}${l}-sms`" label="SMS" kind="sms"
                          :model-value="field(l, 'sms', 'body')" :longest="campaign.longest" :streaming="stage !== 'ready' || abState === 'writing'"
                          :locked="locked('sms', 'body')" :compare="compareA(l, 'sms', 'body')" :server-errors="serverErrors(errPath(l, 'sms', 'body'))"
                          @update:model-value="edit(l, 'sms', 'body', $event)" @validity="local[`${pre}${l}-sms`] = $event" />
                        <template v-if="channels.includes('email')">
                          <ChannelEditor :id="`${pre}${l}-subject`" label="Email subject" kind="subject"
                            :model-value="field(l, 'email', 'subject')" :longest="campaign.longest" :streaming="stage !== 'ready' || abState === 'writing'"
                            :locked="locked('email', 'subject')" :compare="compareA(l, 'email', 'subject')" :server-errors="serverErrors(errPath(l, 'email', 'subject'))"
                            @update:model-value="edit(l, 'email', 'subject', $event)" @validity="local[`${pre}${l}-subject`] = $event" />
                          <ChannelEditor :id="`${pre}${l}-body`" label="Email body" kind="body"
                            :model-value="field(l, 'email', 'body')" :longest="campaign.longest" :streaming="stage !== 'ready' || abState === 'writing'"
                            :locked="locked('email', 'body')" :compare="compareA(l, 'email', 'body')" :server-errors="serverErrors(errPath(l, 'email', 'body'))"
                            @update:model-value="edit(l, 'email', 'body', $event)" @validity="local[`${pre}${l}-body`] = $event" />
                        </template>
                      </div>
                    </template>
                  </div>
                  <section class="live" aria-labelledby="live-h" data-test="live-preview">
                    <h3 id="live-h" class="live-t">Live preview</h3>
                    <UiSegmented v-if="channels.length > 1" v-model="previewCh" class="live-seg" label="Preview channel"
                      :options="[{ value: 'sms', label: 'SMS' }, { value: 'email', label: 'Email' }]" />
                    <PreviewStage :part="liveCh" :sms="shown('sms', 'body')" :subject="shown('email', 'subject')" :body="shown('email', 'body')"
                      :parts="stageParts" :person="preview" :placeholder="previewEmpty" />
                    <div class="person" data-test="sample-person">
                      <span>Preview as</span>
                      <input v-model="preview.first_name" class="input sm" aria-label="Sample first name" />
                      <span>from</span>
                      <input v-model="preview.city" class="input sm" aria-label="Sample city" />
                    </div>
                  </section>
                </div>
            </div>
          </UiCard>
        </div>

        <div v-show="step === 'approve'" class="comp-main" data-step="approve">
          <template v-if="campaign">
            <UiCard title="What people will read" :sub="`As ${preview.first_name} from ${preview.city} receives it. Change the preview person in Drafts.`">
              <div class="proof" data-test="approve-proof">
                <section v-for="p in proof" :key="p.l" class="proof-lang">
                  <h3 class="sec-t">{{ p.name }}</h3>
                  <dl>
                    <div v-for="r in p.rows" :key="r.label" class="proof-row">
                      <dt>{{ r.label }}</dt>
                      <dd>
                        <p class="proof-msg"><span v-if="r.b !== null" class="ab-tag">A</span>{{ r.a || '—' }}</p>
                        <p v-if="r.b !== null" class="proof-msg"><span class="ab-tag">B</span>{{ r.b || '—' }}</p>
                      </dd>
                    </div>
                  </dl>
                </section>
              </div>
              <div class="chips recap-chips">
                <span v-for="d in campaign.description ?? []" :key="d" class="chip">{{ d }}</span>
                <span v-if="languages.length" class="chip">{{ languages.map((l) => langName[l] ?? l).join(', ') }}</span>
                <span v-if="draftB?.varies?.length" class="chip"><b>A/B</b> {{ variesLabel(draftB.varies) }} · 50/50</span>
                <span v-if="smsParts" class="chip">{{ smsParts }}</span>
              </div>
              <p v-if="canApprove" class="verdict-ok"><UiIcon name="check" :size="16" /><span><b>Ready.</b> Nothing is sent until you approve.</span></p>
            </UiCard>
            <UiCard title="When to send">
              <fieldset class="when">
                <legend class="sr">When to send</legend>
                <label class="radio"><input id="when-now" v-model="mode" type="radio" name="when" value="now" />Send now</label>
                <label class="radio"><input id="when-schedule" v-model="mode" type="radio" name="when" value="schedule" />Schedule</label>
                <span v-if="mode === 'schedule'" class="at">
                  <input id="send-at" v-model="sendAtLocal" class="input sm" type="datetime-local" aria-label="Send at" aria-describedby="send-at-h" />
                  <span id="send-at-h" class="field-h">Istanbul time, 1 minute to 30 days from now</span>
                </span>
              </fieldset>
            </UiCard>
          </template>
        </div>
      </div>

      <aside class="summary" :class="{ armed: confirming }" aria-label="Summary" data-test="summary">
        <section class="card">
          <header class="card-h"><div><h2 class="card-t">Summary</h2><p class="card-s">What this send commits to</p></div></header>
          <div class="card-b">
            <div v-if="campaign" class="field name-f" :class="{ err: !!nameError }">
              <div class="field-l"><label for="camp-name">Campaign name</label></div>
              <input id="camp-name" v-model="nameDraft" class="input sm" maxlength="60" :aria-invalid="!!nameError"
                @change="saveName" @keydown.enter.prevent="$event.target.blur()" />
              <p v-if="nameError" class="field-e" role="alert">{{ nameError }}</p>
            </div>
            <p v-if="campaign" class="sr" data-test="recap">{{ messages(total) }}: {{ recap }}</p>
            <dl aria-hidden="true">
              <div class="sum-row"><dt>People</dt><dd class="num">{{ campaign ? n(campaign.counts.total) : '—' }}</dd></div>
              <div class="sum-row"><dt>SMS</dt><dd class="num">{{ campaign && channels.includes('sms') ? n(campaign.counts.sms) : '—' }}<small v-if="campaign && smsParts" class="muted"> · {{ smsParts }}</small></dd></div>
              <div class="sum-row"><dt>Email</dt><dd class="num">{{ campaign && channels.includes('email') ? n(campaign.counts.email) : '—' }}</dd></div>
              <div class="sum-row"><dt>Languages</dt><dd>{{ languages.length ? languages.map((l) => langName[l] ?? l).join(', ') : '—' }}</dd></div>
              <div class="sum-row"><dt>A/B test</dt><dd>{{ draftB?.varies?.length ? variesLabel(draftB.varies) : 'Off' }}</dd></div>
              <div class="sum-row"><dt>Send</dt><dd>{{ mode === 'now' ? 'Now' : sendAt ? formatIstanbul(sendAt) + ' (Istanbul)' : 'Time not set' }}</dd></div>
            </dl>
          </div>
          <footer ref="approveArea" class="card-f sum-f" :class="{ armed: confirming }" data-test="approve-area"
            @keydown.esc="cancelConfirm" @focusin="hold('focus', true)" @focusout="hold('focus', false)" @mouseenter="hold('pointer', true)" @mouseleave="hold('pointer', false)">
            <p v-if="confirming" class="who" data-test="confirm-who">
              To {{ n(campaign.counts.total) }} {{ campaign.counts.total === 1 ? 'person' : 'people' }}: {{ campaign.description?.length ? campaign.description.join(' · ') : 'everyone' }}<template v-if="smsFirst">. SMS: “{{ smsFirst }}”</template>
            </p>
            <p v-if="problem && campaign" class="field-e" role="alert">{{ problem }}</p>
            <div v-else class="status" aria-live="polite">
              <p v-if="!campaign">Write a brief and create the campaign.</p>
              <p v-else-if="stage === 'reading' || stage === 'writing'">Drafts are still being written.</p>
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
              <template v-if="campaign">
                <div v-show="step === 'approve'" class="acts">
                  <button type="button" class="btn btn-p go" :class="{ confirming }" :disabled="!canApprove || approving" @click="onApprove">
                    {{ confirming ? confirmLabel : approveLabel }}
                  </button>
                  <button v-if="confirming" type="button" class="btn btn-s" @click="cancelConfirm">Back</button>
                  <p class="total num" data-test="approve-total">{{ approveTotal }}</p>
                </div>
              </template>
              <button v-show="step !== 'approve'" type="button" class="btn btn-p" data-test="next" :disabled="!canGo(next)" @click="go(next)">
                Continue to {{ STEP_NAME[next] }}<UiIcon name="chevR" :size="15" />
              </button>
              <button v-if="dirty && !saving" type="button" class="btn btn-s" @click="queueSave">Save edits</button>
            </div>
          </footer>
        </section>
      </aside>
    </div>

    <div v-if="campaign" class="mbar">
      <div class="grow"><b class="num">{{ messages(total) }}</b><br><span class="muted">{{ canApprove ? 'Ready to approve' : 'Not ready yet' }}</span></div>
      <button v-if="step !== 'approve'" type="button" class="btn btn-p" @click="go(next)">{{ STEP_NAME[next] }}<UiIcon name="chevR" :size="15" /></button>
      <button v-else type="button" class="btn btn-s" @click="toApprove">Review</button>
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
.page-h h1 { display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; }
.tpl-pick .select { width: auto; }
.foot-go { margin-left: auto; }
.example { margin-top: var(--s3); }
.notice { margin: var(--s3) 0 0; padding: 10px 12px; border-radius: var(--r1); background: var(--warn-bg); color: var(--warn); font-size: 13.5px; display: grid; gap: 8px; justify-items: start; }
.notice p { margin: 0; }
.notice-err { background: var(--err-bg); color: var(--err); }
.notice a { color: inherit; font-weight: 600; }
.how { display: grid; grid-template-columns: 120px minmax(0, 1fr); gap: 10px var(--s4); margin: 0; font-size: 13.5px; }
.how dt { color: var(--text-3); }
.how dd { color: var(--text-2); }
.small { font-size: 13px; margin: 0; }
.reach-s { font-size: 13px; margin: 2px 0 var(--s4); }
.consent { list-style: none; margin: 0; padding: 0; display: grid; gap: 8px; }
.note { font-size: 12.5px; margin: var(--s3) 0 0; }
.empty { padding: var(--s4); margin: 0; font-size: 13px; }
.people-wrap { padding: 4px 8px 8px; overflow-x: auto; }
.who-n, .who-m { display: block; }
.who-m { font-size: 12px; }
.tabrow { display: flex; flex-wrap: wrap; align-items: center; gap: 0 12px; border-bottom: 1px solid var(--line); }
.tabrow .tabs-u { border-bottom: 0; }
.tabrow .btn { margin-left: auto; }
.tabs-u { display: flex; gap: 2px; align-items: center; border-bottom: 1px solid var(--line); flex-wrap: wrap; }
.tabs-u button { white-space: nowrap; border: 0; background: none; padding: 8px 12px; font-weight: 500; color: var(--text-3); cursor: pointer; border-bottom: 2px solid transparent; margin-bottom: -1px; }
.tabs-u button:hover:not(.active) { color: var(--text); }
.tabs-u button.active { color: var(--text); border-bottom-color: var(--accent); font-weight: 600; }
.ab-err { margin: 0 0 var(--s3); }
.writing { margin-left: auto; color: var(--accent-ink); font: 12.5px var(--mono); }
.drafts-wrap { display: flex; flex-direction: column; gap: var(--s4); container-type: inline-size; }
.drafts { display: flex; flex-direction: column; gap: var(--s4); }
/* Editors on the left; one live preview on the right that follows the channel being edited. */
.draft-cols { display: grid; grid-template-columns: minmax(0, 1fr); gap: var(--s5); }
.live { display: grid; gap: var(--s3); align-content: start; min-width: 0; }
.live-t { margin: 0; font-size: 13.5px; font-weight: 600; }
.live-seg { display: flex; }
.live-seg :deep(button) { flex: 1; }
.person { display: grid; grid-template-columns: minmax(0, 1fr) auto minmax(0, 1fr); align-items: center; gap: 4px 6px; color: var(--text-3); font-size: 12.5px; }
.person > span:first-child { grid-column: 1 / -1; }
.person .input { width: 100%; min-width: 0; }
@container (min-width: 620px) {
  .draft-cols { grid-template-columns: minmax(0, 1fr) 270px; gap: 0; }
  .eds-col { padding-right: var(--s5); border-right: 1px solid var(--line); }
  .live { padding-left: var(--s5); position: sticky; top: var(--s4); }
}
.write:focus { outline: none; }
.proof { display: grid; gap: var(--s4); }
.proof-lang dl { margin: 0; display: grid; gap: var(--s3); }
.proof-row { display: grid; grid-template-columns: 110px minmax(0, 1fr); gap: var(--s3); }
.proof-row dt { font-size: 12.5px; color: var(--text-3); padding-top: 9px; }
.proof-row dd { margin: 0; display: grid; gap: 6px; }
.proof-msg { margin: 0; padding: 8px 12px; border-radius: var(--r1); background: var(--sunken); font-size: 13.5px; white-space: pre-wrap; overflow-wrap: anywhere; display: flex; gap: 8px; align-items: baseline; }
.ab-tag { flex: none; font: 600 11px var(--mono); color: var(--accent-ink); background: var(--accent-weak); border-radius: 4px; padding: 1px 5px; }
.total { margin: 0; font-size: 12.5px; color: var(--text-2); text-align: center; }
.name-f { margin-bottom: var(--s3); }
/* Armed: the whole summary becomes the slip being signed, so the second click is a deliberate act. */
.summary > .card { transition: box-shadow .2s ease-out, border-color .2s ease-out; }
.summary.armed > .card { border-color: var(--accent); box-shadow: 0 0 0 3px var(--accent-ring), var(--shpop); }
.summary.armed .who { animation: who-in .22s ease-out; }
@keyframes who-in { from { opacity: 0; transform: translateY(-4px); } }
@media (max-width: 600px) { .proof-row { grid-template-columns: minmax(0, 1fr); gap: 4px; } .proof-row dt { padding-top: 0; } }
@media (prefers-reduced-motion: reduce) { .summary.armed .who { animation: none; } .summary > .card { transition: none; } }
.recap-chips { margin-top: var(--s4); }
.verdict-ok { display: flex; gap: 8px; align-items: flex-start; margin: var(--s4) 0 0; padding: 10px 12px; border-radius: var(--r1); background: var(--ok-bg); color: var(--ok); font-size: 13.5px; }
.verdict-ok svg { flex: none; margin-top: 2px; }
.summary dl { margin: 0; }
.summary .num small { font-weight: 400; }
.sum-f { flex-direction: column; align-items: stretch; gap: var(--s3); }
.when { border: 0; margin: 0; padding: 0; display: flex; gap: var(--s3) var(--s4); flex-wrap: wrap; align-items: center; }
.radio { display: inline-flex; gap: 6px; align-items: center; font-size: 13.5px; cursor: pointer; }
.at { display: inline-flex; flex-wrap: wrap; align-items: center; gap: 6px var(--s3); }
.at .input { width: auto; }
.at .field-h { margin: 0; }
.who { margin: 0; font-size: 13px; color: var(--text); background: var(--accent-weak); padding: 8px 10px; border-radius: var(--r1); overflow-wrap: anywhere; }
.status { font-size: 13px; color: var(--text-3); }
.status p { margin: 0; }
.status .bad { color: var(--err); }
.confirm-note { color: var(--text) !important; font-weight: 600; }
.acts { display: flex; flex-direction: column; gap: var(--s2); }
.acts .btn { width: 100%; white-space: normal; height: auto; min-height: 38px; padding: 8px 14px; justify-content: center; }
.sum-f.armed { box-shadow: inset 0 2px 0 var(--accent); }
@media (max-width: 900px) {
  .how { grid-template-columns: minmax(0, 1fr); gap: 2px; }
  .how dd { margin-bottom: 8px; }
}
@media (prefers-reduced-motion: reduce) { * { scroll-behavior: auto; } }
</style>

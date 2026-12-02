import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

const handlers = {}
const content = {
  tr: { sms: { body: 'Merhaba {{first_name}}' }, email: { subject: 'Sepet', body: 'Merhaba' } },
}
const view = (over = {}) => ({
  id: 7, version: 2, brief: 'b', status: 'draft', content: null, errors: [],
  rule: { conditions: [], channels: ['sms', 'email'], unsupported: [] },
  counts: { total: 10, sms: 5, email: 6 }, description: [], languages: ['tr'], longest: { first_name: 5 },
  ...over,
})

vi.mock('../api.js', () => ({
  api: {
    create: vi.fn(), get: vi.fn(), putName: vi.fn(), countRule: vi.fn(async () => ({ total: 0, sms: 0, email: 0, sample: [] })), putContent: vi.fn(), putRule: vi.fn(), approve: vi.fn(), cancel: vi.fn(), putBrief: vi.fn(),
    segments: { list: vi.fn(async () => []), create: vi.fn() },
    templates: { list: vi.fn(async () => []) },
  },
  stream: vi.fn((path, h) => { handlers[path.endsWith('/variant') ? 'variant' : 'generate'] = h; return () => {} }),
}))
import { api } from '../api.js'
import Composer from './ComposerView.vue'
import { TOAST_KEY, createToasts } from '../lib/toast.js'
import { workspace } from '../lib/workspace.js'

const approveButton = (w) => w.findAll('button').find((b) => b.text().startsWith('Review and approve'))

let toasts
async function ready(over = {}) {
  api.create.mockResolvedValue(view(over))
  api.get.mockResolvedValue(view({ content, version: 3, ...over }))
  const w = mount(Composer, { props: over.props ?? {}, global: { provide: { [TOAST_KEY]: (toasts = createToasts()) }, stubs: { teleport: true } } })
  await w.get('#brief').setValue('sample')
  await w.findAll('button').find((b) => b.text() === 'Create campaign').trigger('click')
  await flushPromises()
  handlers.generate.done({ content: structuredClone(content), content_b: null, version: 3, errors: [] })
  await flushPromises()
  return w
}

beforeEach(() => {
  vi.useFakeTimers()
  vi.clearAllMocks()
})

describe('Composer', () => {
  it('says so when a reopened campaign does not exist, instead of a silent empty page', async () => {
    api.get.mockRejectedValue(Object.assign(new Error('not found'), { status: 404 }))
    const w = mount(Composer, { props: { id: 64 } })
    await flushPromises()
    expect(w.get('[role=alert]').text()).toContain("Campaign 64 doesn't exist")
    expect(w.get('[role=alert] a').attributes('href')).toBe('#/campaigns')
  })

  it('puts the new campaign in the URL, so a reload reopens it (#70)', async () => {
    history.replaceState(null, '', '#/compose/new?segment=3')
    const w = await ready()
    expect(location.hash).toBe('#/compose/7') // the segment query is gone too: a reload must not apply it again
    w.unmount()
  })

  it('counts a new campaign in the sidebar at once (#74)', async () => {
    workspace.campaigns = 3
    await ready()
    expect(workspace.campaigns).toBe(4)
  })

  it('shows a create failure before any campaign exists', async () => {
    api.create.mockRejectedValue(new Error('The server is down'))
    const w = mount(Composer)
    await w.get('#brief').setValue('x')
    await w.findAll('button').find((b) => b.text() === 'Create campaign').trigger('click')
    await flushPromises()
    expect(w.get('[role=alert]').text()).toContain('The server is down')
  })

  it('names who gets the messages and the SMS opening on the confirm step', async () => {
    const w = await ready({ description: ['city is İstanbul', 'added to cart in the last 30 days'] })
    expect(w.find('[data-test=confirm-who]').exists()).toBe(false)
    await approveButton(w).trigger('click')
    const who = w.get('[data-test=confirm-who]').text()
    expect(who).toContain('To 10 people: city is İstanbul · added to cart')
    expect(who).toContain('SMS: “Merhaba Ayşe”')
  })

  it('explains an audience nobody matches', async () => {
    const w = await ready({ counts: { total: 0, sms: 0, email: 0 } })
    expect(w.get('[data-test=nobody]').text()).toContain('Nobody matches every condition')
  })

  it('enables approve for valid, saved drafts', async () => {
    const w = await ready()
    expect(approveButton(w).attributes('disabled')).toBeUndefined()
  })

  it('blocks approve while an edit is unsaved after a failed save', async () => {
    const w = await ready()
    api.putContent.mockRejectedValue(new Error('network down'))
    await w.get('#tr-sms').setValue('Merhaba {{first_name}}, yeni metin')
    vi.advanceTimersByTime(600)
    await flushPromises()
    expect(approveButton(w).attributes('disabled')).toBeDefined()
    expect(w.text()).toContain('not saved')
  })

  it('saves text typed in a language the drafts do not have yet (#62)', async () => {
    // The audience gained German after the drafts were written: the tab shows, the copy has no "de" yet.
    const w = await ready({ languages: ['tr', 'de'] })
    api.putContent.mockResolvedValue(view({ content, version: 4, languages: ['tr', 'de'] }))
    await w.get('#de-sms').setValue('Hallo {{first_name}}')
    vi.advanceTimersByTime(600)
    await flushPromises()
    expect(api.putContent).toHaveBeenCalledTimes(1)
    expect(api.putContent.mock.calls[0][1].de.sms.body).toBe('Hallo {{first_name}}')
  })

  it('never runs two saves at once and uses the latest version', async () => {
    const w = await ready()
    let resolveFirst
    api.putContent
      .mockImplementationOnce(() => new Promise((r) => (resolveFirst = r)))
      .mockResolvedValueOnce(view({ content, version: 5 }))
    await w.get('#tr-sms').setValue('one')
    vi.advanceTimersByTime(600)
    await w.get('#tr-sms').setValue('two')
    vi.advanceTimersByTime(600)
    await flushPromises()
    expect(api.putContent).toHaveBeenCalledTimes(1)
    resolveFirst(view({ content, version: 4 }))
    await flushPromises()
    expect(api.putContent).toHaveBeenCalledTimes(2)
    expect(api.putContent.mock.calls[1][3]).toBe(4)
  })

  it('waits for an in-flight save before changing the rule or the name, and uses its version (#75)', async () => {
    const w = await ready()
    let resolveSave
    api.putContent.mockImplementationOnce(() => new Promise((r) => (resolveSave = r)))
    await w.get('#tr-sms').setValue('Merhaba {{first_name}}!')
    vi.advanceTimersByTime(600) // the save is on the wire with version 3
    await flushPromises()
    const rule = { conditions: [], channels: ['sms'], unsupported: [] }
    api.putRule.mockResolvedValue(view({ content, version: 5, rule }))
    api.putName.mockResolvedValue(view({ content, version: 6, rule, name: 'Yaz' }))
    await w.findComponent({ name: 'AudienceBuilder' }).vm.$emit('apply', rule)
    await w.get('#camp-name').setValue('Yaz')
    await w.get('#camp-name').trigger('change')
    await flushPromises()
    expect(api.putRule).not.toHaveBeenCalled() // version 3 now would be a false "changed in another tab"
    expect(api.putName).not.toHaveBeenCalled()
    resolveSave(view({ content, version: 4 }))
    await flushPromises()
    expect(api.putRule).toHaveBeenCalledWith(7, rule, 4)
    expect(api.putName).toHaveBeenCalledWith(7, 'Yaz', 5)
  })

  it('does not let hidden email editors block an SMS-only approve', async () => {
    const w = await ready()
    api.putRule.mockResolvedValue(view({ content, version: 4, rule: { conditions: [], channels: ['sms'], unsupported: [] }, counts: { total: 10, sms: 5, email: 0 } }))
    // email subject becomes invalid, then email is switched off
    await w.get('#tr-subject').setValue('')
    api.putContent.mockResolvedValue(view({ content, version: 4 }))
    vi.advanceTimersByTime(600)
    await flushPromises()
    await w.get('[data-test=channel-email]').trigger('click')
    await w.findAll('button').find((b) => b.text() === 'Update audience').trigger('click')
    await flushPromises()
    expect(w.find('#tr-subject').exists()).toBe(false)
    expect(approveButton(w).attributes('disabled')).toBeUndefined()
  })

  it('offers to write drafts again after the first attempt failed', async () => {
    api.create.mockResolvedValue(view())
    const w = mount(Composer)
    await w.get('#brief').setValue('sample')
    await w.findAll('button').find((b) => b.text() === 'Create campaign').trigger('click')
    await flushPromises()
    handlers.generate.error({ error: 'empty_audience', message: 'Nobody matches this audience.' })
    await flushPromises()
    expect(w.text()).toContain('Nobody matches this audience.')
    expect(w.findAll('button').some((b) => b.text() === 'Write drafts')).toBe(true)
  })

  it('opens the Turkish drafts first when the audience has Turkish users', async () => {
    const w = await ready({ languages: ['en', 'tr'], content: { ...content, en: content.tr } })
    const tab = w.findAll('[role=tab]').find((t) => t.attributes('aria-selected') === 'true')
    expect(tab.text()).toBe('Turkish')
  })

  it('schedules for a later Istanbul time', async () => {
    const w = await ready()
    await w.get('input[value=schedule]').setValue(true)
    const at = new Date(Date.now() + 2 * 3600e3)
    const local = new Date(at.getTime() + 3 * 3600e3).toISOString().slice(0, 16) // Istanbul wall time
    await w.get('#send-at').setValue(local)
    const button = w.findAll('button').find((b) => b.text().startsWith('Review and schedule'))
    expect(button.attributes('disabled')).toBeUndefined()
    api.approve.mockResolvedValue({ created: 11, status: 'scheduled' })
    await button.trigger('click') // arms
    expect(button.text()).toMatch(/^Confirm: schedule 11 messages for \d+ \w+ \d\d:\d\d$/)
    vi.advanceTimersByTime(500)
    await button.trigger('click') // confirms
    await flushPromises()
    expect(api.approve.mock.calls[0][2]).toBe(new Date(local + ':00+03:00').toISOString())
  })

  it('refuses a schedule less than a minute ahead', async () => {
    const w = await ready()
    await w.get('input[value=schedule]').setValue(true)
    const soon = new Date(Date.now() + 10e3 + 3 * 3600e3).toISOString().slice(0, 16)
    await w.get('#send-at').setValue(soon)
    const button = w.findAll('button').find((b) => b.text().startsWith('Review and schedule'))
    expect(button.attributes('disabled')).toBeDefined()
    expect(w.text()).toContain('Pick a time between 1 minute and 30 days from now.')
  })

  it('reopens a saved draft by id', async () => {
    api.get.mockResolvedValue(view({ content, version: 5 }))
    const w = mount(Composer, { props: { id: 7 } })
    await flushPromises()
    expect(w.get('#tr-sms').element.value).toBe('Merhaba {{first_name}}')
    expect(approveButton(w).attributes('disabled')).toBeUndefined()
  })

  it('asks for a send time instead of pointing at highlighted fields', async () => {
    const w = await ready()
    await w.get('input[value=schedule]').setValue(true)
    expect(w.text()).toContain('Pick a send time.')
    expect(w.text()).not.toContain('Fix the highlighted fields')
  })

  it('groups the send options as one labelled radio group', async () => {
    const w = await ready()
    const radios = w.findAll('input[type=radio]')
    expect(radios.map((r) => r.attributes('name'))).toEqual(['when', 'when'])
    expect(radios.map((r) => r.element.labels[0].textContent.trim())).toEqual(['Send now', 'Schedule'])
  })

  it('updates the reopened draft from an edited brief instead of creating a new campaign', async () => {
    api.get.mockResolvedValue(view({ content, version: 5 }))
    api.putBrief.mockResolvedValue(view({ version: 6, brief: 'yeni brief' }))
    const w = mount(Composer, { props: { id: 7 } })
    await flushPromises()
    await w.get('#brief').setValue('yeni brief')
    const button = w.findAll('button').find((b) => b.text() === 'Update from brief')
    await button.trigger('click') // a reopened draft may hold edits: the first click only asks
    expect(api.putBrief).not.toHaveBeenCalled()
    await button.trigger('click')
    await flushPromises()
    expect(api.putBrief).toHaveBeenCalledWith(7, 'yeni brief', 5)
    expect(api.create).not.toHaveBeenCalled()
    expect(handlers.generate).toBeDefined() // fresh drafts are being written for the same campaign
  })

  it('a second click on the new-campaign page updates the campaign it already made', async () => {
    const w = await ready()
    api.putBrief.mockResolvedValue(view({ version: 4 }))
    await w.get('#brief').setValue('değişen brief')
    await w.findAll('button').find((b) => b.text() === 'Update from brief').trigger('click')
    await flushPromises()
    expect(api.create).toHaveBeenCalledTimes(1)
    expect(api.putBrief).toHaveBeenCalledWith(7, 'değişen brief', 3)
  })
})

describe('Composer layout', () => {
  it('offers Update audience only after the chips change', async () => {
    const w = await ready()
    const update = () => w.findAll('button').find((b) => b.text() === 'Update audience')
    expect(update()).toBeUndefined()
    await w.get('[data-test=channel-email]').trigger('click')
    expect(update()).toBeTruthy()
  })

  it('shows one live preview beside the editors and switches it between SMS and Email', async () => {
    const w = await ready()
    const live = w.get('[data-test=live-preview]')
    expect(live.text()).toContain('Live preview')
    expect(live.find('[data-test=rendered-sms]').exists()).toBe(true)
    expect(live.find('[data-test=rendered-email]').exists()).toBe(false)
    await live.findAll('[aria-label="Preview channel"] button').find((b) => b.text() === 'Email').trigger('click')
    expect(live.find('[data-test=rendered-email]').text()).toContain('Sepet')
    expect(live.find('[data-test=rendered-sms]').exists()).toBe(false)
  })

  it('follows the editor in focus: the email fields show the email, the SMS the phone', async () => {
    const w = await ready()
    await w.get('textarea[id$=tr-subject]').trigger('focusin')
    expect(w.find('[data-test=rendered-email]').exists()).toBe(true)
    await w.get('textarea[id$=tr-sms]').trigger('focusin')
    expect(w.find('[data-test=rendered-sms]').exists()).toBe(true)
  })

  it('lists languages Turkish, English, German whatever order the server sends', async () => {
    const w = await ready({ languages: ['de', 'en', 'tr'], content: { ...content, en: content.tr, de: content.tr } })
    const tabs = w.findAll('[role=tablist][aria-label=Language] [role=tab]').map((t) => t.text())
    expect(tabs).toEqual(['Turkish', 'English', 'German'])
  })

  it('demotes Update from brief once a campaign exists', async () => {
    const w = await ready()
    expect(w.findAll('button').find((b) => b.text() === 'Update from brief').classes()).toContain('btn-s')
  })
})

describe('Composer errors', () => {
  it('names fields in the marketer\'s words when generation fails', async () => {
    const w = await ready()
    handlers.generate.error({ message: 'The model\'s answer did not pass validation.', details: [{ path: 'b.content.tr.sms.body', msg: 'too long' }] })
    await flushPromises()
    expect(w.get('[role=alert]').text()).toContain('Turkish SMS (B): too long')
    expect(w.get('[role=alert]').text()).not.toContain('b.content')
  })
})

describe('Composer accessibility', () => {
  it('wires tabs to their panels and moves between them with arrow keys', async () => {
    const w = await ready({ languages: ['en', 'tr'], content: { ...content, en: content.tr } })
    const tabs = w.findAll('[role=tablist][aria-label=Language] [role=tab]')
    expect(tabs[0].attributes('aria-controls')).toBe('panel-tr')
    expect(w.get('#panel-tr').attributes('aria-labelledby')).toBe('tab-lang-tr')
    expect(tabs[0].attributes('tabindex')).toBe('0') // Turkish is listed and selected first
    expect(tabs[1].attributes('tabindex')).toBe('-1')
    await tabs[0].trigger('keydown', { key: 'ArrowRight' })
    expect(tabs[1].attributes('aria-selected')).toBe('true')
  })

  it('names the condition each remove button removes', async () => {
    const w = await ready({ rule: { conditions: [{ field: 'city', op: 'eq', value: 'İstanbul' }], channels: ['sms', 'email'], unsupported: [] } })
    expect(w.get('button.remove').attributes('aria-label')).toBe('Remove condition: city is İstanbul')
  })
})

describe('Composer regenerate', () => {
  const updateButton = (w) => w.findAll('button').find((b) => ['Update from brief', 'Replace edited drafts'].includes(b.text()))

  it('regenerates untouched drafts at once', async () => {
    const w = await ready()
    api.putBrief.mockResolvedValue(view({ version: 4 }))
    await updateButton(w).trigger('click')
    await flushPromises()
    expect(api.putBrief).toHaveBeenCalledTimes(1)
  })

  it('asks before replacing edited drafts', async () => {
    const w = await ready()
    api.putContent.mockResolvedValue(view({ content, version: 4 }))
    await w.get('#tr-sms').setValue('Benim metnim')
    api.putBrief.mockResolvedValue(view({ version: 5 }))
    await updateButton(w).trigger('click')
    expect(api.putBrief).not.toHaveBeenCalled()
    expect(updateButton(w).text()).toBe('Replace edited drafts')
    expect(w.text()).toContain('your edits are lost')
    await updateButton(w).trigger('click')
    await flushPromises()
    expect(api.putBrief).toHaveBeenCalledTimes(1)
  })
})

describe('Composer steps', () => {
  const opts = () => ({ global: { provide: { [TOAST_KEY]: createToasts() }, stubs: { teleport: true } } })
  const hidden = (wr) => !!wr.element.closest('[style*="display: none"]')
  const step = (w, s) => w.get(`[data-step=${s}]`)

  it('shows one step at a time, with the summary beside it from the start', async () => {
    const w = mount(Composer, opts())
    await flushPromises()
    expect(hidden(step(w, 'brief'))).toBe(false)
    for (const s of ['audience', 'drafts', 'approve']) expect(hidden(step(w, s))).toBe(true)
    const summary = w.get('[data-test=summary]')
    expect(summary.text()).toContain('People')
    expect(summary.text()).toContain('—')
  })

  it('locks the later steps until the campaign exists', async () => {
    const w = mount(Composer, opts())
    await flushPromises()
    expect(w.findAll('ol.steps button').slice(1).every((b) => b.attributes('disabled') !== undefined)).toBe(true)
    expect(w.get('[data-test=next]').attributes('disabled')).toBeDefined()
  })

  it("stays on Brief to show Claude's proposal, then Continue walks to Approve", async () => {
    const w = await ready({ description: ['city is İstanbul'] })
    expect(hidden(step(w, 'brief'))).toBe(false)
    expect(w.get('[data-test=proposal]').text()).toContain('city is İstanbul')
    expect(w.get('[data-test=proposal]').text()).toContain('Merhaba {{first_name}}')
    expect(hidden(approveButton(w))).toBe(true)
    for (const s of ['audience', 'drafts', 'approve']) {
      await w.get('[data-test=next]').trigger('click')
      expect(hidden(step(w, s))).toBe(false)
    }
    expect(hidden(step(w, 'brief'))).toBe(true)
    expect(hidden(approveButton(w))).toBe(false)
    expect(hidden(w.get('[data-test=next]'))).toBe(true)
    await w.findAll('ol.steps button')[1].trigger('click')
    expect(hidden(step(w, 'audience'))).toBe(false)
    expect(w.findAll('ol.steps button')[1].attributes('aria-current')).toBe('step')
  })

  it('opens a reopened draft on its Drafts step', async () => {
    api.get.mockResolvedValue(view({ content }))
    const w = mount(Composer, { props: { id: 7 }, ...opts() })
    await flushPromises()
    expect(hidden(step(w, 'drafts'))).toBe(false)
  })

  it('shows Drafts done only when approve could proceed', async () => {
    const w = await ready()
    await w.get('[data-test=next]').trigger('click')
    await w.get('[data-test=next]').trigger('click')
    await w.get('[data-test=next]').trigger('click') // Brief -> Audience -> Drafts -> Approve
    const drafts = () => w.findAll('ol.steps li')[2]
    expect(drafts().classes()).toContain('done')
    await w.get('#tr-subject').setValue('') // invalid and unsaved
    expect(drafts().classes()).not.toContain('done')
  })
})

describe('Composer review', () => {
  it('ticks a step only after the marketer has opened it', async () => {
    const w = await ready()
    const li = (i) => w.findAll('ol.steps li')[i]
    expect(li(1).classes()).not.toContain('done') // valid, but nobody has looked yet
    expect(li(2).classes()).not.toContain('done')
    await w.findAll('ol.steps button')[1].trigger('click')
    await w.findAll('ol.steps button')[2].trigger('click')
    expect(li(1).classes()).toContain('done')
    expect(li(2).classes()).not.toContain('done') // on screen now: its number, not a tick
  })

  it('shows the words people will read on the Approve step, and what the total adds up to', async () => {
    const w = await ready()
    const proof = w.get('[data-test=approve-proof]')
    expect(proof.text()).toContain('Merhaba Ayşe') // SMS, filled in for the preview person
    expect(proof.text()).toContain('Sepet') // email subject
    expect(w.get('[data-test=approve-total]').text()).toBe('11 messages: 5 SMS + 6 emails to 10 people')
  })

  it('arms with "Review and approve…" and sends only on "Confirm"', async () => {
    const w = await ready()
    expect(approveButton(w).text()).toBe('Review and approve…')
    await approveButton(w).trigger('click')
    expect(w.findAll('button').some((b) => /^Confirm: send 11 messages$/.test(b.text()))).toBe(true)
    expect(w.get('[data-test=summary]').classes()).toContain('armed')
  })
})

describe('Composer name', () => {
  it("titles the draft with Claude's name and renames it from the summary", async () => {
    const w = await ready({ name: 'Sepet hatırlatma · İstanbul' })
    expect(w.get('h1').text()).toBe('Sepet hatırlatma · İstanbul')
    api.putName.mockResolvedValue(view({ content, name: 'Yaz kampanyası', version: 4 }))
    await w.get('#camp-name').setValue('Yaz kampanyası')
    await w.get('#camp-name').trigger('change')
    await flushPromises()
    expect(api.putName).toHaveBeenCalledWith(7, 'Yaz kampanyası', 3)
    expect(w.get('h1').text()).toBe('Yaz kampanyası')
  })

  it('refuses a blank name and keeps the saved one', async () => {
    const w = await ready({ name: 'Sepet' })
    await w.get('#camp-name').setValue('  ')
    await w.get('#camp-name').trigger('change')
    await flushPromises()
    expect(api.putName).not.toHaveBeenCalled()
    expect(w.text()).toContain('Give the campaign a name.')
  })

  it("falls back to the brief's first line for campaigns made before names", async () => {
    const w = await ready({ name: '' })
    expect(w.get('h1').text()).toBe('b')
  })
})

describe('Composer audience', () => {
  it('says so when the sample people cannot be loaded, instead of claiming nobody matches', async () => {
    api.countRule.mockRejectedValue(new Error('down'))
    const w = await ready()
    expect(w.get('[data-test=people]').text()).toContain('Could not load sample people.')
  })

  it('lists a few matching people with their consent per channel', async () => {
    api.countRule.mockResolvedValue({ total: 10, sms: 5, email: 6, sample: [
      { first_name: 'Ayşe', last_name: 'Kaya', age: 31, city: 'İstanbul', language: 'tr', sms: true, email: false },
    ] })
    const w = await ready()
    expect(api.countRule).toHaveBeenCalledWith(view().rule)
    const row = w.get('[data-test=people] tbody tr')
    expect(row.text()).toContain('Ayşe Kaya')
    expect(row.text()).toContain('İstanbul')
    expect(row.findAll('.sr').map((x) => x.text())).toEqual(['SMS: opted in', 'Email: no consent'])
  })

  it('draws one consent bar per selected channel against everyone matched', async () => {
    const w = await ready({ counts: { total: 10, sms: 5, email: 6 } })
    expect(w.get('[data-test=consent-sms]').text()).toContain('5 of 10')
    expect(w.get('[data-test=consent-sms] .fill').attributes('style')).toContain('width: 50%')
    expect(w.get('[data-test=consent-email] .fill').attributes('style')).toContain('width: 60%')
  })

  it('announces the per-channel consent counts when the audience changes', async () => {
    const w = await ready({ counts: { total: 10, sms: 5, email: 6 } })
    const live = w.get('.audience-card [aria-live=polite]')
    expect(live.text()).toContain('10')
    expect(live.text()).toContain('5 of 10')
    expect(live.text()).toContain('6 of 10')
  })

  it('has no consent bar for an unselected channel', async () => {
    const w = await ready({ rule: { conditions: [], channels: ['sms'], unsupported: [] } })
    expect(w.find('[data-test=consent-email]').exists()).toBe(false)
  })
})

describe('Composer approve', () => {
  const confirmButton = (w) => w.findAll('button').find((b) => b.text().startsWith('Confirm:'))

  it('recaps channels, languages and time next to the approve', async () => {
    const w = await ready()
    expect(w.get('[data-test=recap]').text()).toContain('sent now')
    expect(w.get('[data-test=recap]').text()).toContain('Turkish')
  })

  it('estimates billed SMS parts in the recap when Turkish copy splits', async () => {
    const long = { tr: { ...content.tr, sms: { body: 'Ş'.repeat(90) } } }
    const w = await ready({ content: long })
    handlers.generate.done({ content: structuredClone(long), content_b: null, version: 3, errors: [] })
    await flushPromises()
    expect(w.get('[data-test=recap]').text()).toContain('5 SMS (~10 parts)')
  })

  it('shows the rendered SMS as the sample person receives it', async () => {
    const w = await ready()
    expect(w.get('[data-test=rendered-sms]').text()).toContain('Merhaba Ayşe')
  })

  it('one sample person drives both proofs', async () => {
    const w = await ready()
    await w.get('input[aria-label="Sample first name"]').setValue('Mehmet')
    expect(w.get('[data-test=rendered-sms]').text()).toContain('Merhaba Mehmet')
    await w.get('textarea[id$=tr-subject]').trigger('focusin')
    expect(w.get('[data-test=rendered-email]').text()).toContain('To: Mehmet')
  })

  it('needs a second click to send', async () => {
    const w = await ready()
    api.approve.mockResolvedValue({ created: 11, status: 'approved' })
    await approveButton(w).trigger('click')
    expect(api.approve).not.toHaveBeenCalled()
    expect(confirmButton(w).text()).toMatch(/^Confirm: send \d+ messages?$/)
    vi.advanceTimersByTime(500)
    await confirmButton(w).trigger('click')
    await flushPromises()
    expect(api.approve).toHaveBeenCalledTimes(1)
  })

  it('Back, Esc, an edit or waiting disarms the confirm', async () => {
    const w = await ready()
    await approveButton(w).trigger('click')
    await w.findAll('button').find((b) => b.text() === 'Back').trigger('click')
    expect(confirmButton(w)).toBeUndefined()

    await approveButton(w).trigger('click')
    await w.get('[data-test=approve-area]').trigger('keydown', { key: 'Escape' })
    expect(confirmButton(w)).toBeUndefined()

    await approveButton(w).trigger('click')
    await w.get('#tr-sms').setValue('Yeni metin')
    expect(confirmButton(w)).toBeUndefined()
  })

  it('disarms after 8 seconds and says so', async () => {
    const w = await ready()
    await approveButton(w).trigger('click')
    vi.advanceTimersByTime(8000)
    await flushPromises()
    expect(confirmButton(w)).toBeUndefined()
    expect(api.approve).not.toHaveBeenCalled()
    expect(w.get('[data-test=approve-area]').text()).toContain('Confirm timed out')
  })

  it('ignores a double-click: arming and confirming need two separate clicks', async () => {
    const w = await ready()
    await approveButton(w).trigger('click')
    await confirmButton(w).trigger('click') // same instant: ignored
    await flushPromises()
    expect(api.approve).not.toHaveBeenCalled()
    expect(confirmButton(w)).toBeTruthy()
  })

  it('looks armed: the footer and button switch to the go colour', async () => {
    const w = await ready()
    await approveButton(w).trigger('click')
    expect(w.get('[data-test=approve-area]').classes()).toContain('armed')
    expect(confirmButton(w).classes()).toContain('confirming')
  })
})

describe('Composer A/B', () => {
  const contentB = {
    varies: ['sms_body', 'email_subject'],
    content: { tr: { sms: { body: 'Son şans {{first_name}}!' }, email: { subject: 'Bugün bitiyor', body: 'Merhaba' } } },
  }
  // A campaign whose B already exists, as a reopened draft.
  const abReady = async () => {
    api.get.mockResolvedValue(view({ content: structuredClone(content), content_b: structuredClone(contentB), version: 3 }))
    const w = mount(Composer, { props: { id: 7 }, global: { provide: { [TOAST_KEY]: (toasts = createToasts()) }, stubs: { teleport: true } } })
    await flushPromises()
    return w
  }
  const tab = (w, text) => w.findAll('[role=tab]').find((b) => b.text().startsWith(text))
  const toggle = (w) => w.get('[data-test=ab-toggle]')

  it('new drafts have no A/B test; it is a switch that starts off', async () => {
    const w = await ready()
    expect(toggle(w).attributes('aria-checked')).toBe('false')
    expect(tab(w, 'B ·')).toBeUndefined()
    expect(approveButton(w)).toBeTruthy()
  })

  it('turning A/B on saves pending edits, then asks Claude for B and opens it', async () => {
    const w = await ready()
    api.putContent.mockResolvedValue(view({ content, version: 4 }))
    await w.get('#tr-sms').setValue('Benim metnim {{first_name}}')
    await toggle(w).trigger('click')
    await flushPromises()
    expect(api.putContent).toHaveBeenCalledTimes(1) // the edit is saved before B is written from it
    const { stream } = await import('../api.js')
    expect(stream.mock.calls.at(-1)[0]).toBe('/campaigns/7/variant')
    expect(toggle(w).attributes('aria-checked')).toBe('true')
    handlers.variant.delta({ attempt: 1, text: '{"varies":["sms_body","email_subject"],"content":{"tr":{"sms":{"body":"Son' })
    await flushPromises()
    expect(w.get('[data-test=rendered-sms]').text()).toContain('Son')
    api.get.mockResolvedValue(view({ content, content_b: contentB, version: 5 }))
    handlers.variant.done({ content_b: structuredClone(contentB), version: 5, errors: [] })
    await flushPromises()
    expect(tab(w, 'B · tests SMS text and email subject').attributes('aria-selected')).toBe('true')
    expect(w.get('[data-test=approve-total]').text()).toContain('A/B test, 50/50')
  })

  it('is ready to edit when drafts finish, even if the network then fails (#64)', async () => {
    api.create.mockResolvedValue(view())
    api.get.mockRejectedValue(new Error('network down'))
    const w = mount(Composer, { global: { provide: { [TOAST_KEY]: createToasts() }, stubs: { teleport: true } } })
    await w.get('#brief').setValue('sample')
    await w.findAll('button').find((b) => b.text() === 'Create campaign').trigger('click')
    await flushPromises()
    handlers.generate.done({ content: structuredClone(content), content_b: null, version: 3, errors: [] })
    await flushPromises()
    expect(w.get('#tr-sms').attributes('readonly')).toBeUndefined()
    api.putContent.mockResolvedValue(view({ content, version: 4 }))
    await w.get('#tr-sms').setValue('Yeni {{first_name}}')
    vi.advanceTimersByTime(600)
    await flushPromises()
    expect(api.putContent.mock.calls[0][3]).toBe(3) // the version from the done event
  })

  it('leaves the B writing state when B finishes, even if the network then fails (#64)', async () => {
    const w = await ready()
    await toggle(w).trigger('click')
    await flushPromises()
    api.get.mockRejectedValue(new Error('network down'))
    handlers.variant.done({ content_b: structuredClone(contentB), version: 5, errors: [] })
    await flushPromises()
    expect(w.text()).not.toContain('writing B')
    expect(tab(w, 'B · tests SMS text and email subject')).toBeTruthy()
  })

  it('a failed B turns the switch back off and says why', async () => {
    const w = await ready()
    await toggle(w).trigger('click')
    await flushPromises()
    handlers.variant.error({ message: 'the model could not be reached; try again' })
    await flushPromises()
    expect(toggle(w).attributes('aria-checked')).toBe('false')
    expect(w.get('[data-test=ab-error]').text()).toContain('could not be reached')
    expect(tab(w, 'B ·')).toBeUndefined()
  })

  it('in B the element under test on each channel is editable; the rest mirror A', async () => {
    const w = await abReady()
    await tab(w, 'B · tests').trigger('click')
    expect(w.get('#b-tr-sms').element.value).toBe('Son şans {{first_name}}!')
    expect(w.get('#b-tr-sms').attributes('readonly')).toBeUndefined()
    expect(w.get('#b-tr-subject').attributes('readonly')).toBeUndefined()
    expect(w.get('#b-tr-body').attributes('readonly')).toBeDefined()
    expect(w.findAll('[data-test=compare]').map((x) => x.text())).toEqual(['A: ' + content.tr.sms.body, 'A: ' + content.tr.email.subject])
  })

  it('editing a shared field in A mirrors it into B', async () => {
    const w = await abReady()
    api.putContent.mockResolvedValue(view({ content, content_b: contentB, version: 4 }))
    await w.get('#tr-body').setValue('Yeni gövde')
    vi.advanceTimersByTime(600)
    await flushPromises()
    const [, a, b] = api.putContent.mock.calls[0]
    expect(a.tr.email.body).toBe('Yeni gövde')
    expect(b.content.tr.email.body).toBe('Yeni gövde')
    expect(b.content.tr.email.subject).toBe('Bugün bitiyor')
  })

  it('the stage follows the A/B tab', async () => {
    const w = await abReady()
    await tab(w, 'B · tests').trigger('click')
    expect(w.get('[data-test=rendered-sms]').text()).toContain('Son şans Ayşe!')
  })

  it('turning A/B off drops B', async () => {
    const w = await abReady()
    api.putContent.mockResolvedValue(view({ content, version: 4 }))
    await toggle(w).trigger('click')
    vi.advanceTimersByTime(600)
    await flushPromises()
    expect(api.putContent.mock.calls[0][2]).toBeNull()
    expect(tab(w, 'B ·')).toBeUndefined()
  })

  it('changing the channels turns the A/B test off and says so', async () => {
    const w = await abReady()
    api.putRule.mockResolvedValue(view({ content, content_b: null, version: 4, rule: { conditions: [], channels: ['email'], unsupported: [] } }))
    await w.findComponent({ name: 'AudienceBuilder' }).vm.$emit('apply', { conditions: [], channels: ['email'], unsupported: [] })
    await flushPromises()
    expect(tab(w, 'B ·')).toBeUndefined()
    expect(toggle(w).attributes('aria-checked')).toBe('false')
    expect(toasts.items.value.at(-1).text).toBe('A/B test turned off')
  })

  it('streams partial copy into the phone while writing', async () => {
    api.create.mockResolvedValue(view())
    const w = mount(Composer)
    await w.get('#brief').setValue('sample')
    await w.findAll('button').find((b) => b.text() === 'Create campaign').trigger('click')
    await flushPromises()
    handlers.generate.delta({ attempt: 1, text: '{"tr":{"sms":{"body":"Merhaba' })
    await flushPromises()
    expect(w.get('[data-test=rendered-sms]').text()).toContain('Merhaba')
  })

  it('keeps the saved A and B when writing again fails', async () => {
    const w = await abReady()
    api.putBrief.mockResolvedValue(view({ content, content_b: contentB, version: 4 }))
    await w.findAll('button').find((b) => b.text() === 'Update from brief').trigger('click')
    await flushPromises()
    handlers.generate.delta({ attempt: 1, text: '{"tr":{"sms":{"body":"yar' })
    handlers.generate.error({ message: 'model failed' })
    await flushPromises()
    expect(w.get('#tr-sms').element.value).toBe('Merhaba {{first_name}}')
    expect(tab(w, 'B · tests SMS text and email subject')).toBeTruthy()
  })
})

describe('Composer workspace features', () => {
  const segRule = { conditions: [{ field: 'city', op: 'eq', value: 'İzmir' }], channels: ['sms', 'email'], unsupported: [] }

  it('blocks approve while rule edits are staged', async () => {
    const w = await ready()
    expect(approveButton(w).attributes('disabled')).toBeUndefined()
    w.findComponent({ name: 'AudienceBuilder' }).vm.$emit('dirty', true)
    await flushPromises()
    expect(approveButton(w).attributes('disabled')).toBeDefined()
    expect(w.get('[data-test=rule-dirty]').text()).toBe('Update the audience to approve.')
  })

  it('every disabled approve says why', async () => {
    const w = await ready({ counts: { total: 0, sms: 0, email: 0 } })
    expect(approveButton(w).attributes('disabled')).toBeDefined()
    expect(w.get('[data-test=approve-area] .status').text()).toBe('Nobody to send to. Widen the audience to approve.')
  })

  it('the confirm timer pauses while the approve area has focus', async () => {
    const w = await ready()
    await approveButton(w).trigger('click')
    await w.get('[data-test=approve-area]').trigger('focusin')
    await vi.advanceTimersByTimeAsync(10000)
    expect(w.find('[data-test=confirm-who]').exists()).toBe(true)
    await w.get('[data-test=approve-area]').trigger('focusout')
    await vi.advanceTimersByTimeAsync(8000)
    expect(w.find('[data-test=confirm-who]').exists()).toBe(false)
  })

  it('stays paused while focus is inside, even when the pointer leaves', async () => {
    const w = await ready()
    await approveButton(w).trigger('click')
    await w.get('[data-test=approve-area]').trigger('focusin')
    await w.get('[data-test=approve-area]').trigger('mouseenter')
    await w.get('[data-test=approve-area]').trigger('mouseleave')
    await vi.advanceTimersByTimeAsync(10000)
    expect(w.find('[data-test=confirm-who]').exists()).toBe(true)
  })

  it('cannot save the audience as a segment while rule edits are staged', async () => {
    const w = await ready()
    w.findComponent({ name: 'AudienceBuilder' }).vm.$emit('dirty', true)
    await flushPromises()
    expect(w.get('[data-test=save-segment]').attributes('disabled')).toBeDefined()
  })

  it("applying a segment keeps the campaign's channels", async () => {
    api.segments.list.mockResolvedValue([{ id: 5, name: 'İzmir', rule: segRule, count: { total: 1, sms: 1, email: 1 } }])
    const w = await ready({ rule: { conditions: [], channels: ['sms'], unsupported: [] } })
    api.putRule.mockResolvedValue(view({ content, version: 4, rule: { ...segRule, channels: ['sms'] } }))
    await w.get('[data-test=apply-segment-5]').trigger('click')
    await flushPromises()
    expect(api.putRule).toHaveBeenCalledWith(7, { ...segRule, channels: ['sms'] }, 3)
  })

  it('saves the audience as a segment, and shows a name clash inline', async () => {
    const w = await ready()
    await w.get('[data-test=save-segment]').trigger('click')
    api.segments.create.mockRejectedValueOnce(Object.assign(new Error('taken'), { code: 'name_taken' }))
    await w.get('#seg-name').setValue('VIP')
    await w.get('[data-test=seg-save]').trigger('click')
    await flushPromises()
    expect(api.segments.create).toHaveBeenCalledWith('VIP', expect.objectContaining({ channels: ['sms', 'email'] }))
    expect(w.get('[data-test=seg-error]').text()).toBe('That name is already used.')
  })

  it('a template prefills the brief', async () => {
    api.templates.list.mockResolvedValue([{ id: 2, name: 'Win back', brief: 'Bring back lapsed buyers.' }])
    const w = mount(Composer, { props: { params: { template: 2 } }, global: { provide: { [TOAST_KEY]: createToasts() }, stubs: { teleport: true } } })
    await flushPromises()
    expect(w.get('#brief').element.value).toBe('Bring back lapsed buyers.')
  })

  it('approve navigates to the live view', async () => {
    const w = await ready()
    api.approve.mockResolvedValue({ created: 11, status: 'approved' })
    await approveButton(w).trigger('click')
    await vi.advanceTimersByTimeAsync(500)
    await w.findAll('button').find((b) => b.text().startsWith('Confirm:')).trigger('click')
    await flushPromises()
    expect(location.hash).toBe('#/send/7')
  })

  it("a deleted queued segment keeps Claude's audience and says so", async () => {
    api.segments.list.mockResolvedValue([])
    await ready({ props: { params: { segment: 99 } } })
    expect(api.putRule).not.toHaveBeenCalled()
    expect(toasts.items.value.at(-1).text).toBe("Segment no longer exists; kept Claude's audience")
  })
})

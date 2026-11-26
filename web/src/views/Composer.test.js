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
  api: { create: vi.fn(), get: vi.fn(), putContent: vi.fn(), putRule: vi.fn(), approve: vi.fn() },
  stream: vi.fn((path, h) => { handlers.generate = h; return () => {} }),
}))
import { api } from '../api.js'
import Composer from './Composer.vue'

const approveButton = (w) => w.findAll('button').find((b) => b.text().startsWith('Approve and send'))

async function ready(over = {}) {
  api.create.mockResolvedValue(view(over))
  api.get.mockResolvedValue(view({ content, version: 3, ...over }))
  const w = mount(Composer)
  await w.get('#brief').setValue('sample')
  await w.findAll('button').find((b) => b.text() === 'Create campaign').trigger('click')
  await flushPromises()
  handlers.generate.done({ content: structuredClone(content), version: 3, errors: [] })
  await flushPromises()
  return w
}

beforeEach(() => {
  vi.useFakeTimers()
  vi.clearAllMocks()
})

describe('Composer', () => {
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
    expect(api.putContent.mock.calls[1][2]).toBe(4)
  })

  it('does not let hidden email editors block an SMS-only approve', async () => {
    const w = await ready()
    api.putRule.mockResolvedValue(view({ content, version: 4, rule: { conditions: [], channels: ['sms'], unsupported: [] }, counts: { total: 10, sms: 5, email: 0 } }))
    // email subject becomes invalid, then email is switched off
    await w.get('#tr-subject').setValue('')
    api.putContent.mockResolvedValue(view({ content, version: 4 }))
    vi.advanceTimersByTime(600)
    await flushPromises()
    await w.findAll('input[type=checkbox]')[1].trigger('change')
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
})

import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

const rule = { conditions: [{ field: 'city', op: 'eq', value: 'İzmir' }], channels: ['sms'], unsupported: [] }
vi.mock('../api.js', () => ({
  api: {
    segments: {
      list: vi.fn(async () => [{ id: 3, name: 'İzmir shoppers', rule, count: { total: 120, sms: 90, email: 80 } }]),
      create: vi.fn(),
      update: vi.fn(async (id, name, r) => ({ id, name, rule: r })),
      remove: vi.fn(async () => null),
    },
    countRule: vi.fn(async () => ({ total: 45, sms: 30, email: 20 })),
  },
}))
import { api } from '../api.js'
import { TOAST_KEY, createToasts } from '../lib/toast.js'
import SegmentsView from './SegmentsView.vue'

const mountView = () => mount(SegmentsView, { global: { provide: { [TOAST_KEY]: createToasts() }, stubs: { teleport: true } } })

describe('SegmentsView', () => {
  beforeEach(() => vi.clearAllMocks())

  it('lists saved segments with their live counts', async () => {
    const w = mountView()
    await flushPromises()
    expect(w.text()).toContain('İzmir shoppers')
    expect(w.text()).toContain('120 people')
  })

  it('a count that lands after switching segments stays with its own segment (#69)', async () => {
    const other = { conditions: [{ field: 'city', op: 'eq', value: 'Bursa' }], channels: ['sms'], unsupported: [] }
    api.segments.list.mockResolvedValueOnce([
      { id: 3, name: 'İzmir shoppers', rule, count: { total: 120, sms: 90, email: 80 } },
      { id: 4, name: 'Bursa shoppers', rule: other, count: { total: 70, sms: 50, email: 40 } },
    ])
    let resolve
    api.countRule.mockImplementationOnce(() => new Promise((r) => (resolve = r)))
    const w = mountView()
    await flushPromises()
    await w.get('[data-test=seg-3]').trigger('click')
    await w.findComponent({ name: 'AudienceBuilder' }).vm.$emit('apply', rule)
    await w.get('[data-test=seg-4]').trigger('click')
    resolve({ total: 45, sms: 30, email: 20 }) // segment 3's count arrives while 4 is open
    await flushPromises()
    expect(w.get('[data-test=seg-count]').text()).toBe('70 people · SMS 50 · Email 40')
  })

  it('a failed count leaves the segment rule as it was (#69)', async () => {
    api.countRule.mockRejectedValueOnce(new Error('the rule is not valid'))
    const w = mountView()
    await flushPromises()
    await w.get('[data-test=seg-3]').trigger('click')
    const wider = { ...rule, channels: ['sms', 'email'] }
    await w.findComponent({ name: 'AudienceBuilder' }).vm.$emit('apply', wider)
    await flushPromises()
    expect(w.findComponent({ name: 'AudienceBuilder' }).props('rule')).toEqual(rule)
  })

  it('edits a segment with the rule chips and recounts', async () => {
    const w = mountView()
    await flushPromises()
    await w.get('[data-test=seg-3]').trigger('click')
    expect(w.find('.add-row').exists()).toBe(true)
    await w.findComponent({ name: 'AudienceBuilder' }).vm.$emit('apply', rule)
    await flushPromises()
    expect(api.countRule).toHaveBeenCalledWith(rule)
    expect(w.get('[data-test=seg-count]').text()).toBe('45 people · SMS 30 · Email 20')
  })

  it('shows a name clash inline', async () => {
    api.segments.create.mockRejectedValueOnce(Object.assign(new Error('taken'), { code: 'name_taken' }))
    const w = mountView()
    await flushPromises()
    await w.get('[data-test=new-segment]').trigger('click')
    await w.get('#seg-name').setValue('İzmir shoppers')
    await w.findComponent({ name: 'AudienceBuilder' }).vm.$emit('apply', rule)
    await flushPromises()
    await w.get('[data-test=seg-save]').trigger('click')
    await flushPromises()
    expect(w.get('[data-test=seg-error]').text()).toBe('That name is already used.')
  })

  it('will not save while rule edits are staged', async () => {
    const w = mountView()
    await flushPromises()
    await w.get('[data-test=seg-3]').trigger('click')
    await w.findComponent({ name: 'AudienceBuilder' }).vm.$emit('dirty', true)
    expect(w.get('[data-test=seg-save]').attributes('disabled')).toBeDefined()
    expect(w.text()).toContain('Update the audience to save')
  })

  it('uses a segment in a new campaign', async () => {
    const w = mountView()
    await flushPromises()
    await w.get('[data-test=seg-3]').trigger('click')
    await w.get('[data-test=seg-use]').trigger('click')
    expect(location.hash).toBe('#/compose/new?segment=3')
  })
})

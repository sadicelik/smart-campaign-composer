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

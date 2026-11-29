import { describe, expect, it, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

vi.mock('../api.js', () => ({
  api: {
    list: vi.fn(async () => [
      { id: 7, brief: 'Sepet hatırlatma', status: 'done', totals: { sent: 740, failed: 2, skipped: 40 } },
      { id: 8, brief: 'Yaz indirimi', status: 'sending', totals: { queued: 100, sending: 5, retrying: 3, sent: 50 } },
    ]),
  },
}))

import { api } from '../api.js'
import Campaigns from './Campaigns.vue'

describe('Campaigns', () => {
  it('counts sent, failed and skipped messages as done', async () => {
    const w = mount(Campaigns)
    await flushPromises()
    const rows = w.findAll('tbody tr')
    expect(rows[0].text()).toContain('782 / 782')
    expect(rows[1].text()).toContain('50 / 158')
    expect(rows[0].text()).toContain('Finished')
    expect(rows[1].text()).toContain('Sending')
  })

  it('shows status pills and a progress bar per row', async () => {
    const w = mount(Campaigns)
    await flushPromises()
    const rows = w.findAll('tbody tr')
    expect(rows[0].get('.pill-done').text()).toBe('Finished')
    expect(rows[1].find('.pill-sending').exists()).toBe(true)
    expect(rows[0].get('.progress .fill').attributes('style')).toContain('width: 100%')
    expect(rows[1].get('.progress .fill').attributes('style')).toContain('width: 32%')
  })

  it('invites the first campaign when the list is empty', async () => {
    api.list.mockResolvedValueOnce([])
    const w = mount(Campaigns)
    await flushPromises()
    expect(w.text()).toContain('No campaigns yet.')
    const cta = w.findAll('a').find((a) => a.text() === 'Create the first campaign')
    expect(cta.attributes('href')).toBe('#/')
  })
})

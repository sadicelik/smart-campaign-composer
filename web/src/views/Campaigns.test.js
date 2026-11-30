import { describe, expect, it, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

vi.mock('../api.js', () => ({
  api: {
    list: vi.fn(async () => [
      { id: 7, brief: 'Sepet hatırlatma', status: 'done', totals: { sent: 740, failed: 2, skipped: 40 } },
      { id: 8, brief: 'Yaz indirimi', status: 'sending', totals: { queued: 100, sending: 5, retrying: 3, sent: 50 } },
      { id: 9, brief: 'Taslak', status: 'draft', totals: null },
    ]),
    deleteCampaigns: vi.fn(async (ids) => ({ deleted: ids, kept: [] })),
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

  it('lets only drafts and finished campaigns be selected', async () => {
    const w = mount(Campaigns)
    await flushPromises()
    const boxes = w.findAll('tbody input[type=checkbox]')
    expect(boxes.map((b) => b.element.disabled)).toEqual([false, true, false])
    expect(w.find('[data-test=delete]').exists()).toBe(false)
  })

  it('selects every deletable campaign and deletes them after a confirm', async () => {
    const w = mount(Campaigns)
    await flushPromises()
    await w.get('[data-test=select-all]').setValue(true)
    await w.get('[data-test=delete]').trigger('click')
    expect(api.deleteCampaigns).not.toHaveBeenCalled()
    expect(w.text()).toContain("Delete 2 campaigns? This can't be undone.")
    await w.get('[data-test=confirm-delete]').trigger('click')
    await flushPromises()
    expect(api.deleteCampaigns).toHaveBeenCalledWith([7, 9])
    expect(w.findAll('tbody tr').map((r) => r.text())).toEqual([expect.stringContaining('Yaz indirimi')])
    expect(w.find('[data-test=delete]').exists()).toBe(false)
  })

  it('says which campaigns were kept because they went live', async () => {
    api.deleteCampaigns.mockResolvedValueOnce({ deleted: [7], kept: [9] })
    const w = mount(Campaigns)
    await flushPromises()
    for (const b of w.findAll('tbody input[type=checkbox]').filter((b) => !b.element.disabled)) await b.setValue(true)
    await w.get('[data-test=delete]').trigger('click')
    await w.get('[data-test=confirm-delete]').trigger('click')
    await flushPromises()
    expect(w.findAll('tbody tr')).toHaveLength(2)
    expect(w.get('[role=status]').text()).toContain('1 campaign was kept: it is no longer a draft')
  })
})

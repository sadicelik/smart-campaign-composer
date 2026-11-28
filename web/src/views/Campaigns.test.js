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
})

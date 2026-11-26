import { describe, expect, it, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

const handlers = {}
vi.mock('../api.js', () => ({
  api: { get: vi.fn(async () => ({ id: 12, brief: 'Sepet hatırlatma', status: 'sending' })) },
  stream: vi.fn((path, h) => {
    handlers[path] = h
    return () => {}
  }),
}))

import Dashboard from './Dashboard.vue'

describe('Dashboard', () => {
  it('renders live per-channel progress and failures', async () => {
    const w = mount(Dashboard, { props: { id: 12 } })
    await flushPromises()
    handlers['/campaigns/12/events'].status({
      campaign_status: 'sending',
      per_channel: {
        sms: { queued: 230, sending: 24, sent: 640, retrying: 18, failed: 0 },
        email: { queued: 0, sending: 0, sent: 1000, retrying: 0, failed: 0 },
      },
      recent_failures: [{ channel: 'sms', user_id: 4821, status: 'retrying', reason: 'HTTP 429', attempts: 0, throttles: 2, next_attempt_at: null }],
    })
    handlers['/stats/stream'].rate({ t: 1, sms_rps: 97, email_rps: 40 })
    await flushPromises()

    const sms = w.get('[data-test=channel-sms]')
    expect(sms.text()).toContain('640')
    expect(sms.text()).toContain('70%') // 640 of 912
    expect(w.get('[data-test=failures]').text()).toContain('429')
    expect(w.text()).toContain('97')
  })
})

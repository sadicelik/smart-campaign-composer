import { describe, expect, it, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

const handlers = {}
vi.mock('../api.js', () => ({
  api: { get: vi.fn(async () => ({ id: 12, brief: 'Sepet hatırlatma', status: 'sending', version: 3 })), cancel: vi.fn(async () => ({})) },
  stream: vi.fn((path, h) => {
    handlers[path] = h
    return () => {}
  }),
}))

import { api, stream } from '../api.js'
import Dashboard from './LiveSendView.vue'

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
    expect(w.get('.state').text()).toBe('Sending')
  })

  it('closes its streams when left before the campaign has loaded (#63)', async () => {
    let resolve
    api.get.mockImplementationOnce(() => new Promise((r) => (resolve = r)))
    const open = new Set()
    stream.mockImplementation((path, h) => {
      handlers[path] = h
      open.add(path)
      return () => open.delete(path)
    })
    const w = mount(Dashboard, { props: { id: 12 } })
    w.unmount() // the user leaves while GET /campaigns/12 is still pending
    resolve({ id: 12, brief: 'b', status: 'sending', version: 3 })
    await flushPromises()
    expect([...open]).toEqual([])
  })

  it('says so when the campaign does not exist, instead of connecting forever (#67)', async () => {
    api.get.mockRejectedValueOnce(Object.assign(new Error('no such campaign'), { status: 404 }))
    const open = new Set()
    stream.mockImplementation((path, h) => {
      handlers[path] = h
      open.add(path)
      return () => open.delete(path)
    })
    const w = mount(Dashboard, { props: { id: 9999 } })
    await flushPromises()
    expect(w.text()).not.toContain('Connecting…')
    expect(w.get('[role=alert]').text()).toContain("Campaign 9999 doesn't exist")
    expect(w.get('[role=alert] a').attributes('href')).toBe('#/campaigns')
    expect([...open]).toEqual([]) // the streams for a missing campaign are closed
  })

  it('shows the status as a pill and keeps the live status line', async () => {
    const w = mount(Dashboard, { props: { id: 12 } })
    await flushPromises()
    handlers['/campaigns/12/events'].status({ campaign_status: 'sending', per_channel: { sms: { queued: 1, sending: 0, sent: 1, retrying: 0, failed: 0 } }, recent_failures: [] })
    await flushPromises()
    const pill = w.get('[data-test=status-pill]')
    expect(pill.classes()).toContain('pill-sending')
    expect(pill.attributes('aria-hidden')).toBe('true')
    expect(w.get('.state[aria-live=polite]').text()).toContain('Sending')
  })

  it('shows a scheduled campaign with a working cancel', async () => {
    const w = mount(Dashboard, { props: { id: 12 } })
    await flushPromises()
    handlers['/campaigns/12/events'].status({
      campaign_status: 'scheduled', send_at: '2026-11-28T11:00:00Z',
      per_channel: { sms: { queued: 10, sending: 0, sent: 0, retrying: 0, failed: 0, skipped: 0 } }, recent_failures: [],
    })
    await flushPromises()
    expect(w.text()).toContain('Scheduled for 28 Nov 14:00 (Istanbul)')
    await w.findAll('button').find((b) => b.text() === 'Cancel schedule').trigger('click')
    await flushPromises()
    expect(api.cancel).toHaveBeenCalledWith(12, 3)
    expect(location.hash).toBe('#/compose/12')
  })

  it('counts skipped messages as finished', async () => {
    const w = mount(Dashboard, { props: { id: 12 } })
    await flushPromises()
    handlers['/campaigns/12/events'].status({
      campaign_status: 'done', send_at: null,
      per_channel: { sms: { queued: 0, sending: 0, sent: 9, retrying: 0, failed: 0, skipped: 1 } }, recent_failures: [],
    })
    await flushPromises()
    expect(w.get('[data-test=channel-sms]').text()).toContain('100% finished')
  })
})

describe('Dashboard after the send', () => {
  it('shows a receipt instead of the live chart, SMS first, and hides counts that never happened', async () => {
    api.get.mockResolvedValueOnce({ id: 12, brief: 'Sepet hatırlatma\nikinci satır', status: 'done', version: 3,
      description: ['city is İstanbul'], content: { tr: { sms: { body: 'Merhaba' }, email: { subject: 'Sepet', body: 'x' } } } })
    const w = mount(Dashboard, { props: { id: 12 } })
    await flushPromises()
    handlers['/campaigns/12/events'].status({
      campaign_status: 'done',
      per_channel: { email: { queued: 0, sending: 0, sent: 1200, retrying: 0, failed: 0 }, sms: { queued: 0, sending: 0, sent: 9, retrying: 0, failed: 1, skipped: 2 } },
      recent_failures: [],
    })
    await flushPromises()
    expect(w.get('h1').text()).toBe('Sepet hatırlatma')
    expect(w.get('[data-test=receipt]').text()).toContain('1,209 sent · 1 failed · 2 skipped (no consent)')
    expect(w.find('[aria-label=Throughput]').exists()).toBe(false)
    expect(w.findAll('.channel').map((c) => c.attributes('data-test'))).toEqual(['channel-sms', 'channel-email'])
    expect(w.get('[data-test=channel-email]').find('dl').exists()).toBe(false)
    expect(w.get('[data-test=channel-sms]').text()).not.toContain('retrying')
    expect(w.get('[data-test=what-sent]').text()).toContain('city is İstanbul')
  })
})

describe('Dashboard A/B panel', () => {
  const base = { campaign_status: 'sending', per_channel: {}, recent_failures: [] }
  it('shows CTR per variant and the verdict', async () => {
    const w = mount(Dashboard, { props: { id: 12 } })
    await flushPromises()
    handlers['/campaigns/12/events'].status({
      ...base,
      ab: [
        { channel: 'sms', varies: 'sms_body', variants: { a: { sent: 1000, clicked: 50 }, b: { sent: 1000, clicked: 80 } },
          lift: 0.6, p_value: 0.0068, verdict: 'B wins' },
        { channel: 'email', varies: 'email_subject', variants: { a: { sent: 900, clicked: 90 }, b: { sent: 900, clicked: 81 } },
          lift: -0.1, p_value: 0.5, verdict: 'not significant yet' },
      ],
    })
    await flushPromises()
    const panels = w.findAll('[data-test=ab]')
    expect(panels).toHaveLength(2) // one comparison per channel B changed
    expect(panels[1].text()).toContain('Email: email subject')
    expect(panels[1].text()).toContain('not significant yet')
    const ab = panels[0]
    expect(ab.text()).toContain('SMS: SMS text')
    expect(ab.text()).toContain('5.0%')
    expect(ab.text()).toContain('8.0%')
    expect(ab.text()).toContain('B wins')
    expect(ab.text()).toContain('+60%')
    expect(ab.text()).toContain('simulated')
  })
  it('hides the panel for an A-only campaign', async () => {
    const w = mount(Dashboard, { props: { id: 12 } })
    await flushPromises()
    handlers['/campaigns/12/events'].status({ ...base, ab: null })
    await flushPromises()
    expect(w.find('[data-test=ab]').exists()).toBe(false)
  })
})

describe('Live send view', () => {
  it('announces the finished send once, with its totals', async () => {
    const { TOAST_KEY, createToasts } = await import('../lib/toast.js')
    const toasts = createToasts()
    const w = mount(Dashboard, { props: { id: 12 }, global: { provide: { [TOAST_KEY]: toasts } } })
    await flushPromises()
    const ev = (st) => ({ campaign_status: st, per_channel: { sms: { queued: 0, sending: 0, sent: 9, retrying: 0, failed: 1 } }, recent_failures: [] })
    handlers['/campaigns/12/events'].status(ev('sending'))
    await flushPromises()
    handlers['/campaigns/12/events'].status(ev('done'))
    await flushPromises()
    handlers['/campaigns/12/events'].status(ev('done'))
    await flushPromises()
    const done = toasts.items.value.filter((t) => t.text.startsWith('Send finished'))
    expect(done).toHaveLength(1)
    expect(done[0].text).toBe('Send finished: 9 sent · 1 failed')
    w.unmount()
  })

  it('shows who the campaign sends as', async () => {
    api.get.mockResolvedValueOnce({ id: 12, brief: 'B', status: 'sending', version: 3,
      sender: { sms_sender: 'SHOP', email_from_name: 'Shop', email_from_address: 'news@shop.example.com' } })
    const w = mount(Dashboard, { props: { id: 12 } })
    await flushPromises()
    expect(w.get('[data-test=sender]').text()).toBe('From: SHOP · Shop <news@shop.example.com>')
  })
})

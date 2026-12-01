import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

vi.mock('../api.js', () => ({
  api: {
    settings: {
      get: vi.fn(async () => ({
        settings: { workspace_name: 'Shop HQ', sms_sender: 'SHOP', email_from_name: 'Shop', email_from_address: 'news@shop.example.com' },
        rules: { rate_per_channel: 100, max_attempts: 5, retry: '429 and 5xx, exponential backoff', dedup: 'one message per campaign, person and channel',
          schedule_window: '1 minute to 30 days, Istanbul time', sms_max: 160, subject_max: 80, body_max: 5000 },
      })),
      put: vi.fn(),
    },
  },
}))
import { api } from '../api.js'
import { TOAST_KEY, createToasts } from '../lib/toast.js'
import { workspace } from '../lib/workspace.js'
import SettingsView from './SettingsView.vue'

let toasts
const mountView = () => mount(SettingsView, { global: { provide: { [TOAST_KEY]: (toasts = createToasts()) } } })

describe('SettingsView', () => {
  beforeEach(() => vi.clearAllMocks())

  it('shows the sending rules from the server', async () => {
    const w = mountView()
    await flushPromises()
    expect(w.get('[data-test=rules]').text()).toContain('100 messages per second per channel')
    expect(w.get('[data-test=rules]').text()).toContain('5 attempts')
  })

  it('shows a field error from the server inline', async () => {
    api.settings.put.mockRejectedValueOnce(Object.assign(new Error('check'), { details: [{ path: 'sms_sender', msg: '3 to 11 letters, digits or spaces, starting with a letter' }] }))
    const w = mountView()
    await flushPromises()
    await w.get('#set-sms').setValue('1BAD')
    await w.get('[data-test=save-settings]').trigger('click')
    await flushPromises()
    expect(w.get('[data-test=err-sms_sender]').text()).toContain('starting with a letter')
  })

  it('saves and renames the workspace in the shell', async () => {
    api.settings.put.mockImplementationOnce(async (s) => ({ settings: s }))
    const w = mountView()
    await flushPromises()
    await w.get('#set-ws').setValue('New HQ')
    await w.get('[data-test=save-settings]').trigger('click')
    await flushPromises()
    expect(api.settings.put).toHaveBeenCalledWith(expect.objectContaining({ workspace_name: 'New HQ', sms_sender: 'SHOP' }))
    expect(workspace.name).toBe('New HQ')
    expect(toasts.items.value.at(-1).text).toBe('Settings saved')
  })
})

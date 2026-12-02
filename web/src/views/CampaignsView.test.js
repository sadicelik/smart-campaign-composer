import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { h } from 'vue'

vi.mock('../api.js', () => ({
  api: {
    list: vi.fn(async () => [
      { id: 7, brief: 'Sepet hatırlatma\nikinci satır', status: 'done', channels: ['sms', 'email'], created_at: '2026-11-28T10:00:00Z', totals: { sent: 740, failed: 2, skipped: 40 } },
      { id: 8, brief: 'Yaz indirimi', status: 'sending', channels: ['sms'], created_at: '2026-11-29T10:00:00Z', totals: { queued: 100, sending: 5, retrying: 3, sent: 50 } },
      { id: 9, brief: 'Taslak', status: 'draft', channels: ['email'], created_at: '2026-11-30T10:00:00Z', totals: null },
    ]),
    get: vi.fn(async (id) => ({ id, brief: 'Sepet hatırlatma', status: 'done', version: 3, rule: { channels: ['sms'] }, description: ['city is İstanbul'],
      counts: { total: 80, sms: 55, email: 65 }, languages: ['tr'], content: { tr: { sms: { body: 'Merhaba' }, email: { subject: 'Sepet', body: 'x' } } }, content_b: null,
      sender: { sms_sender: 'SHOP', email_from_name: 'Shop', email_from_address: 'news@shop.example.com' } })),
    duplicate: vi.fn(async () => ({ id: 42 })),
    deleteCampaigns: vi.fn(async (ids) => ({ deleted: ids, kept: [] })),
  },
}))

// Fresh modules per test: pendingDelete keeps deleted ids for the session, and every test reuses ids 7-9.
let api, TOAST_KEY, createToasts, CampaignsView, workspace

let toasts
// Renders TransitionGroup's tag with its children and no leave animation, so removed rows go at once.
const listStub = { props: ['tag', 'name'], render() { return h(this.tag || 'span', this.$slots.default?.()) } }
const mountView = (props = {}) => {
  toasts = createToasts()
  return mount(CampaignsView, { props, global: { provide: { [TOAST_KEY]: toasts }, stubs: { teleport: true, 'transition-group': listStub } } })
}
const rows = (w) => w.findAll('tbody tr')

describe('CampaignsView', () => {
  beforeEach(async () => {
    vi.resetModules()
    ;({ api } = await import('../api.js'))
    ;({ TOAST_KEY, createToasts } = await import('../lib/toast.js'))
    ;({ default: CampaignsView } = await import('./CampaignsView.vue'))
    ;({ workspace } = await import('../lib/workspace.js'))
    vi.useFakeTimers()
    vi.clearAllMocks()
  })
  afterEach(async () => {
    await vi.runAllTimersAsync() // settle pending deletes so the next test starts clean
    vi.useRealTimers()
  })

  it('counts sent, failed and skipped messages as done', async () => {
    const w = mountView()
    await flushPromises()
    expect(rows(w)[0].text()).toContain('782 / 782')
    expect(rows(w)[1].text()).toContain('50 / 158')
    expect(rows(w)[0].text()).toContain('Finished')
    expect(rows(w)[1].text()).toContain('Sending')
  })

  it('shows the campaign name, falling back to the brief for older campaigns', async () => {
    api.list.mockResolvedValueOnce([
      { id: 1, name: 'Yaz kampanyası', brief: 'Uzun bir brief', status: 'draft', created_at: '2026-11-27T10:00:00Z', totals: {}, channels: ['sms'] },
      { id: 2, name: '', brief: 'Eski brief\nikinci satır', status: 'draft', created_at: '2026-11-27T10:00:00Z', totals: {}, channels: ['sms'] },
    ])
    const w = mountView()
    await flushPromises()
    expect(rows(w).map((r) => r.get('.cname').text())).toEqual(['Yaz kampanyası', 'Eski brief'])
  })

  it('uses the first line of the brief as the name, with a progress bar per row', async () => {
    const w = mountView()
    await flushPromises()
    expect(rows(w)[0].get('.cname').text()).toBe('Sepet hatırlatma')
    expect(rows(w)[0].get('.pill-done').text()).toBe('Finished')
    expect(rows(w)[0].get('.minibar span').attributes('style')).toContain('width: 100%')
    expect(rows(w)[1].get('.minibar span').attributes('style')).toContain('width: 32%')
  })

  it('invites the first campaign when the list is empty', async () => {
    api.list.mockResolvedValueOnce([])
    const w = mountView()
    await flushPromises()
    expect(w.text()).toContain('No campaigns yet')
    expect(w.findAll('a').some((a) => a.attributes('href') === '#/compose/new')).toBe(true)
  })

  it('filters by status and searches names', async () => {
    const w = mountView()
    await flushPromises()
    expect(w.get('[data-test=tab-draft]').text()).toContain('1')
    await w.get('[data-test=tab-live]').trigger('click')
    expect(rows(w).map((r) => r.get('.cname').text())).toEqual(['Yaz indirimi'])
    await w.get('[data-test=tab-all]').trigger('click')
    await w.get('input[type=search]').setValue('sepet')
    expect(rows(w)).toHaveLength(1)
  })

  it('lets only drafts and finished campaigns be selected', async () => {
    const w = mountView()
    await flushPromises()
    const boxes = w.findAll('tbody input[type=checkbox]')
    expect(boxes.map((b) => b.element.disabled)).toEqual([false, true, false])
  })

  it('deletes a draft at once with undo, and commits after 6 seconds', async () => {
    const w = mountView()
    await flushPromises()
    await w.get('[aria-label="Delete: Taslak"]').trigger('click')
    expect(rows(w)).toHaveLength(2)
    expect(toasts.items.value[0].action.label).toBe('Undo')
    await vi.advanceTimersByTimeAsync(6000)
    expect(api.deleteCampaigns).toHaveBeenCalledWith([9])
  })

  it('a deleted row stays gone after the delete commits', async () => {
    const w = mountView()
    await flushPromises()
    await w.get('[aria-label="Delete: Taslak"]').trigger('click')
    await vi.advanceTimersByTimeAsync(6000)
    await flushPromises()
    expect(rows(w)).toHaveLength(2)
  })

  it('a pending delete still commits after the view is closed', async () => {
    const w = mountView()
    await flushPromises()
    await w.get('[aria-label="Delete: Taslak"]').trigger('click')
    w.unmount()
    await vi.advanceTimersByTimeAsync(6000)
    expect(api.deleteCampaigns).toHaveBeenCalledWith([9])
  })

  it('a list reopened during the undo window does not bring the deleted row back (#66)', async () => {
    const first = mountView()
    await flushPromises()
    await first.get('[aria-label="Delete: Taslak"]').trigger('click')
    first.unmount() // the user opens New campaign...
    const again = mountView() // ...and comes back: the server still lists the draft
    await flushPromises()
    expect(rows(again)).toHaveLength(2)
    await vi.advanceTimersByTimeAsync(6000)
    await flushPromises()
    expect(rows(again)).toHaveLength(2)
  })

  it('undo brings the row back and deletes nothing', async () => {
    const w = mountView()
    await flushPromises()
    await w.get('[aria-label="Delete: Taslak"]').trigger('click')
    toasts.act(toasts.items.value[0])
    await flushPromises()
    expect(rows(w)).toHaveLength(3)
    await vi.advanceTimersByTimeAsync(7000)
    expect(api.deleteCampaigns).not.toHaveBeenCalled()
  })

  it('asks before deleting a finished campaign', async () => {
    const w = mountView()
    await flushPromises()
    await w.get('[aria-label="Delete: Sepet hatırlatma"]').trigger('click')
    expect(rows(w)).toHaveLength(3)
    expect(w.text()).toContain('Delete “Sepet hatırlatma”?')
    await w.get('[data-test=confirm-delete]').trigger('click')
    expect(rows(w)).toHaveLength(2)
  })

  it('bulk delete asks once, then undoes or commits together', async () => {
    const w = mountView()
    await flushPromises()
    await w.get('[data-test=select-all]').setValue(true)
    await w.get('[data-test=delete]').trigger('click')
    expect(w.text()).toContain('Delete 2 campaigns?')
    await w.get('[data-test=confirm-delete]').trigger('click')
    expect(rows(w).map((r) => r.get('.cname').text())).toEqual(['Yaz indirimi'])
    await vi.advanceTimersByTimeAsync(6000)
    expect(api.deleteCampaigns).toHaveBeenCalledWith([7, 9])
  })

  it('brings back and reports campaigns the server kept', async () => {
    api.deleteCampaigns.mockResolvedValueOnce({ deleted: [], kept: [9] })
    const w = mountView()
    await flushPromises()
    await w.get('[aria-label="Delete: Taslak"]').trigger('click')
    await vi.advanceTimersByTimeAsync(6000)
    await flushPromises()
    expect(rows(w)).toHaveLength(3)
    expect(toasts.items.value.at(-1).text).toContain('1 campaign was kept')
  })

  it('duplicate opens the copy in the composer', async () => {
    const w = mountView()
    await flushPromises()
    await w.get('[aria-label="Duplicate: Taslak"]').trigger('click')
    await flushPromises()
    expect(api.duplicate).toHaveBeenCalledWith(9)
    expect(location.hash).toBe('#/compose/42')
    expect(workspace.campaigns).toBe(4) // the copy counts in the sidebar before Campaigns is opened again (#74)
  })

  it('a slow reply for the previous row never replaces the open campaign (#68)', async () => {
    let resolveFirst
    const camp = (id, city) => ({ id, brief: 'b', status: 'done', version: 3, rule: { channels: ['sms'] }, description: [`city is ${city}`],
      counts: { total: 1, sms: 1, email: 0 }, languages: ['tr'], content: null, content_b: null, sender: null })
    api.get.mockImplementationOnce(() => new Promise((r) => (resolveFirst = r)))
    api.get.mockImplementationOnce(async () => camp(8, 'Ankara'))
    const w = mountView({ id: 7 })
    await flushPromises()
    await w.setProps({ id: 8 })
    await flushPromises()
    resolveFirst(camp(7, 'İstanbul')) // the reply for row 7 lands last
    await flushPromises()
    expect(w.get('[data-test=detail]').text()).toContain('city is Ankara')
  })

  it('opens the details drawer for a campaign id', async () => {
    const w = mountView({ id: 7 })
    await flushPromises()
    const d = w.get('[data-test=detail]')
    expect(d.text()).toContain('city is İstanbul')
    expect(d.text()).toContain('Merhaba')
    expect(d.text()).toContain('SHOP')
  })
})

import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

vi.mock('../api.js', () => ({
  api: {
    templates: {
      list: vi.fn(async () => [{ id: 2, name: 'Win back', brief: 'Bring back lapsed buyers.' }]),
      create: vi.fn(),
      update: vi.fn(),
      remove: vi.fn(async () => null),
    },
  },
}))
import { api } from '../api.js'
import { TOAST_KEY, createToasts } from '../lib/toast.js'
import { workspace } from '../lib/workspace.js'
import TemplatesView from './TemplatesView.vue'

const mountView = () => mount(TemplatesView, { global: { provide: { [TOAST_KEY]: createToasts() }, stubs: { teleport: true } } })

describe('TemplatesView', () => {
  beforeEach(() => vi.clearAllMocks())

  it('lists templates and starts a campaign from one', async () => {
    const w = mountView()
    await flushPromises()
    expect(w.text()).toContain('Win back')
    await w.get('[data-test=use-2]').trigger('click')
    expect(location.hash).toBe('#/compose/new?template=2')
  })

  it('shows the server field errors inline when saving', async () => {
    api.templates.create.mockRejectedValueOnce(Object.assign(new Error('check'), { details: [{ path: 'brief', msg: '1 to 2000 characters' }] }))
    const w = mountView()
    await flushPromises()
    await w.get('[data-test=new-template]').trigger('click')
    await w.get('#tpl-name').setValue('Promo')
    await w.get('#tpl-brief').setValue('x')
    await w.get('[data-test=tpl-save]').trigger('click')
    await flushPromises()
    expect(w.text()).toContain('1 to 2000 characters')
  })

  it('creates a template', async () => {
    api.templates.create.mockResolvedValueOnce({ id: 9, name: 'Promo', brief: 'Short.' })
    const w = mountView()
    await flushPromises()
    await w.get('[data-test=new-template]').trigger('click')
    await w.get('#tpl-name').setValue('Promo')
    await w.get('#tpl-brief').setValue('Short.')
    await w.get('[data-test=tpl-save]').trigger('click')
    await flushPromises()
    expect(api.templates.create).toHaveBeenCalledWith('Promo', 'Short.')
    expect(w.text()).toContain('Promo')
    expect(workspace.templates).toBe(2) // the sidebar count follows
  })
})

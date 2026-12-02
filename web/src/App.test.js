import { describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

vi.mock('./api.js', () => ({
  api: {
    meta: vi.fn(async () => ({ llm: 'claude' })),
    list: vi.fn(async () => []),
    settings: { get: vi.fn(async () => ({ settings: { workspace_name: 'Shop HQ' }, rules: {} })) },
    segments: { list: vi.fn(async () => []) },
    templates: { list: vi.fn(async () => []) },
  },
  stream: vi.fn(() => () => {}),
}))
import App from './App.vue'

describe('App shell', () => {
  it('shows the sidebar with the workspace name and every section', async () => {
    location.hash = '#/campaigns'
    const w = mount(App, { global: { stubs: { teleport: true } } })
    await flushPromises()
    const nav = w.get('nav').text()
    for (const s of ['Campaigns', 'Audiences', 'Templates', 'Settings']) expect(nav).toContain(s)
    expect(w.text()).toContain('Shop HQ')
  })

  it('counts campaigns, audiences and templates in the sidebar before any is opened', async () => {
    const { api } = await import('./api.js')
    api.list.mockResolvedValueOnce([{ id: 1 }, { id: 2 }, { id: 3 }])
    api.segments.list.mockResolvedValueOnce([{ id: 1 }])
    api.templates.list.mockResolvedValueOnce([{ id: 1 }, { id: 2 }])
    location.hash = '#/settings'
    const w = mount(App, { global: { stubs: { teleport: true } } })
    await flushPromises()
    const count = (label) => w.findAll('nav a').find((a) => a.text().includes(label)).find('.count').text()
    expect(count('Campaigns')).toBe('3')
    expect(count('Audiences')).toBe('1')
    expect(count('Templates')).toBe('2')
  })

  it('the theme toggle switches light and dark', async () => {
    localStorage.clear()
    document.documentElement.dataset.theme = 'light'
    const w = mount(App, { global: { stubs: { teleport: true } } })
    await flushPromises()
    await w.get('[data-test=theme-toggle]').trigger('click')
    const after = document.documentElement.dataset.theme
    await w.get('[data-test=theme-toggle]').trigger('click')
    expect(new Set([after, document.documentElement.dataset.theme])).toEqual(new Set(['light', 'dark']))
  })
})

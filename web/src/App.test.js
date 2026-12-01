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

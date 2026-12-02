import { beforeEach, describe, expect, it, vi } from 'vitest'
import { readFileSync } from 'node:fs'
import { initialTheme, setTheme } from './theme.js'

const system = (dark) => vi.stubGlobal('matchMedia', (q) => ({ matches: dark && q.includes('dark'), addEventListener() {}, removeEventListener() {} }))

describe('theme', () => {
  beforeEach(() => {
    localStorage.clear()
    delete document.documentElement.dataset.theme
  })

  it('follows the system when nothing is stored', () => {
    system(true)
    expect(initialTheme()).toBe('dark')
    system(false)
    expect(initialTheme()).toBe('light')
  })

  it('prefers a stored choice', () => {
    system(true)
    localStorage.setItem('scc-theme', 'light')
    expect(initialTheme()).toBe('light')
  })

  it('ignores a stored value that is not a theme', () => {
    system(true)
    localStorage.setItem('scc-theme', 'purple')
    expect(initialTheme()).toBe('dark')
  })

  it('setTheme marks the document and remembers the choice', () => {
    setTheme('dark')
    expect(document.documentElement.dataset.theme).toBe('dark')
    expect(localStorage.getItem('scc-theme')).toBe('dark')
  })

  // index.html repeats this logic inline (it must run before the app loads); both must agree (#73).
  it('the pre-paint script in index.html picks the same theme as initialTheme', () => {
    const html = readFileSync('index.html', 'utf8') // vitest runs from web/
    const prePaint = new Function(html.match(/<script>([\s\S]*?)<\/script>/)[1])
    for (const stored of [null, 'light', 'dark', 'purple']) {
      for (const dark of [true, false]) {
        system(dark)
        localStorage.clear()
        if (stored) localStorage.setItem('scc-theme', stored)
        prePaint()
        expect(document.documentElement.dataset.theme, `stored=${stored} systemDark=${dark}`).toBe(initialTheme())
      }
    }
  })
})

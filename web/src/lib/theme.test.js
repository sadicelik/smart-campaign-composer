import { beforeEach, describe, expect, it, vi } from 'vitest'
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
})

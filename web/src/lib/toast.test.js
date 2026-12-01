import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createToasts } from './toast.js'

describe('toasts', () => {
  beforeEach(() => vi.useFakeTimers())
  afterEach(() => vi.useRealTimers())

  it('dismisses itself after its time', () => {
    const t = createToasts()
    t.push({ text: 'Saved', ms: 6000 })
    expect(t.items.value).toHaveLength(1)
    vi.advanceTimersByTime(5999)
    expect(t.items.value).toHaveLength(1)
    vi.advanceTimersByTime(1)
    expect(t.items.value).toHaveLength(0)
  })

  it('dismiss removes a toast at once', () => {
    const t = createToasts()
    const id = t.push({ text: 'Deleted', ms: 6000 })
    t.dismiss(id)
    expect(t.items.value).toHaveLength(0)
  })
})

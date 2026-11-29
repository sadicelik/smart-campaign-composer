import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import StatusPill from './StatusPill.vue'
import { STATE_TEXT } from '../lib/labels.js'

describe('StatusPill', () => {
  it('labels and colours every campaign status', () => {
    for (const s of ['draft', 'approved', 'scheduled', 'sending', 'done']) {
      const w = mount(StatusPill, { props: { status: s } })
      expect(w.text()).toBe(STATE_TEXT[s])
      expect(w.classes()).toContain(`pill-${s}`)
    }
  })

  it('can be decorative', () => {
    expect(mount(StatusPill, { props: { status: 'done', decorative: true } }).attributes('aria-hidden')).toBe('true')
    expect(mount(StatusPill, { props: { status: 'done' } }).attributes('aria-hidden')).toBeUndefined()
  })
})

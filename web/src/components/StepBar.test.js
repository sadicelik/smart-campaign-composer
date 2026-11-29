import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import StepBar from './StepBar.vue'

describe('StepBar', () => {
  it('marks done and current steps', () => {
    const w = mount(StepBar, { props: { done: { brief: true, audience: true, drafts: false } } })
    const li = w.findAll('li')
    expect(li[0].classes()).toContain('done')
    expect(li[1].classes()).toContain('done')
    expect(li[2].classes()).toContain('current')
    expect(li[3].classes()).not.toContain('done')
    expect(w.get('ol').attributes('aria-label')).toBe('Step 3 of 4: Drafts')
  })

  it('starts at Brief', () => {
    const w = mount(StepBar, { props: { done: { brief: false, audience: false, drafts: false } } })
    expect(w.findAll('li')[0].classes()).toContain('current')
  })
})

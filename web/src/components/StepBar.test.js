import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import StepBar from './StepBar.vue'

const props = (over = {}) => ({ current: 'drafts', done: { brief: true, audience: true, drafts: true }, canGo: () => true, ...over })

describe('StepBar', () => {
  it('marks done steps and the one on screen', () => {
    const w = mount(StepBar, { props: props() })
    const li = w.findAll('li')
    expect(li[0].classes()).toContain('done')
    expect(li[2].classes()).not.toContain('done') // on screen: shows its number, not a tick
    expect(w.findAll('button')[2].attributes('aria-current')).toBe('step')
    expect(w.findAll('button')[0].attributes('aria-current')).toBeUndefined()
  })

  it('disables the steps it cannot open and emits the step to open', async () => {
    const w = mount(StepBar, { props: props({ current: 'brief', canGo: (s) => s === 'brief' }) })
    expect(w.findAll('button').slice(1).every((b) => b.attributes('disabled') !== undefined)).toBe(true)
    await w.findAll('button')[0].trigger('click')
    expect(w.emitted('go')[0]).toEqual(['brief'])
  })
})

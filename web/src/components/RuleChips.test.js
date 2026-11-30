import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import RuleChips from './RuleChips.vue'

const rule = () => ({
  conditions: [
    { field: 'city', op: 'eq', value: 'İstanbul' },
    { event: 'cart_add', op: 'did', within_days: 30 },
  ],
  channels: ['sms', 'email'],
  unsupported: [],
})
const button = (w, text) => w.findAll('button').find((b) => b.text() === text)

describe('RuleChips', () => {
  it('Reset changes brings a removed condition back', async () => {
    const w = mount(RuleChips, { props: { rule: rule() } })
    await w.findAll('button.remove')[0].trigger('click')
    expect(w.findAll('li.chip')).toHaveLength(1)
    await button(w, 'Reset changes').trigger('click')
    expect(w.findAll('li.chip')).toHaveLength(2)
    expect(button(w, 'Reset changes')).toBeUndefined() // nothing left to reset
  })

  it('adds back a removed city condition in the shape the server accepts', async () => {
    const w = mount(RuleChips, { props: { rule: rule() } })
    await w.findAll('button.remove')[0].trigger('click')
    await w.get('[data-test=add-condition]').setValue('city_eq')
    await w.get('input[aria-label=City]').setValue('İzmir')
    await button(w, 'Update audience').trigger('click')
    const sent = w.emitted('apply')[0][0]
    expect(sent.conditions).toEqual([
      { event: 'cart_add', op: 'did', within_days: 30 },
      { field: 'city', op: 'eq', value: 'İzmir' },
    ])
    expect(w.get('[data-test=add-condition]').element.value).toBe('') // ready for the next one
  })

  it('adds every whitelisted condition type', async () => {
    const w = mount(RuleChips, { props: { rule: { conditions: [], channels: ['sms'], unsupported: [] } } })
    for (const kind of ['city_in', 'age_gte', 'age_lte', 'age_between', 'language', 'event']) {
      await w.get('[data-test=add-condition]').setValue(kind)
    }
    await button(w, 'Update audience').trigger('click')
    expect(w.emitted('apply')[0][0].conditions).toEqual([
      { field: 'city', op: 'in', value: [] },
      { field: 'age', op: 'gte', value: 18 },
      { field: 'age', op: 'lte', value: 65 },
      { field: 'age', op: 'between', value: [18, 65] },
      { field: 'language', op: 'eq', value: 'tr' },
      { event: 'cart_add', op: 'did', within_days: 30 },
    ])
  })

  it('reads each condition as a sentence and opens its controls on click', async () => {
    const w = mount(RuleChips, { props: { rule: rule() } })
    expect(w.find('input[aria-label=City]').exists()).toBe(false)
    expect(w.findAll('li.chip')[1].text()).toContain('added to cart in the last 30 days')
    await w.get('button[aria-label="Edit condition: city is İstanbul"]').trigger('click')
    await w.get('input[aria-label=City]').setValue('İzmir')
    await button(w, 'Done').trigger('click')
    expect(w.findAll('li.chip')[0].text()).toContain('city is İzmir')
    await button(w, 'Update audience').trigger('click')
    expect(w.emitted('apply')[0][0].conditions[0]).toEqual({ field: 'city', op: 'eq', value: 'İzmir' }) // no UI state leaks to the server
  })

  it('hides add and reset while drafts are being written', () => {
    const w = mount(RuleChips, { props: { rule: rule(), disabled: true } })
    expect(w.find('[data-test=add-condition]').exists()).toBe(false)
  })
})

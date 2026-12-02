import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import AudienceBuilder from './AudienceBuilder.vue'

const rule = () => ({
  conditions: [
    { field: 'city', op: 'eq', value: 'İstanbul' },
    { event: 'cart_add', op: 'did', within_days: 30 },
  ],
  channels: ['sms', 'email'],
  unsupported: [],
})
const button = (w, text) => w.findAll('button').find((b) => b.text() === text)
const sent = (w) => w.emitted('apply').at(-1)[0]

describe('AudienceBuilder', () => {
  it('shows each condition as a labelled row joined by AND', () => {
    const w = mount(AudienceBuilder, { props: { rule: rule() } })
    const rows = w.findAll('.cond')
    expect(rows).toHaveLength(2)
    expect(rows[0].get('.cond-k').text()).toBe('City')
    expect(rows[1].get('.cond-k').text()).toBe('Activity')
    expect(w.findAll('.and')).toHaveLength(1)
  })

  it('Reset changes brings a removed condition back', async () => {
    const w = mount(AudienceBuilder, { props: { rule: rule() } })
    await w.findAll('button.remove')[0].trigger('click')
    expect(w.findAll('.cond')).toHaveLength(1)
    await button(w, 'Reset changes').trigger('click')
    expect(w.findAll('.cond')).toHaveLength(2)
    expect(button(w, 'Reset changes')).toBeUndefined() // nothing left to reset
  })

  it('keeps unapplied edits when the same rule comes back from an unrelated save (#65)', async () => {
    const w = mount(AudienceBuilder, { props: { rule: rule() } })
    await w.findAll('button.remove')[0].trigger('click')
    await w.setProps({ rule: rule() }) // e.g. a rename returned the campaign: new object, same rule
    expect(w.findAll('.cond')).toHaveLength(1)
    await w.setProps({ rule: { ...rule(), channels: ['sms'] } }) // the rule really changed
    expect(w.findAll('.cond')).toHaveLength(2)
  })

  it('names the condition each remove button removes', () => {
    const w = mount(AudienceBuilder, { props: { rule: rule() } })
    expect(w.findAll('button.remove').map((b) => b.attributes('aria-label'))).toEqual([
      'Remove condition: city is İstanbul', 'Remove condition: added to cart in the last 30 days',
    ])
  })

  it('picks cities with toggles: one city is "eq", more are "in"', async () => {
    const w = mount(AudienceBuilder, { props: { rule: rule() } })
    const city = (name) => w.findAll('.cond')[0].findAll('button.tog').find((b) => b.text() === name)
    expect(city('İstanbul').attributes('aria-pressed')).toBe('true')
    await city('İzmir').trigger('click')
    await button(w, 'Update audience').trigger('click')
    expect(sent(w).conditions[0]).toEqual({ field: 'city', op: 'in', value: ['İstanbul', 'İzmir'] })
    await city('İstanbul').trigger('click')
    await button(w, 'Update audience').trigger('click')
    expect(sent(w).conditions[0]).toEqual({ field: 'city', op: 'eq', value: 'İzmir' })
  })

  it("keeps a city Claude chose that is not in the usual list", () => {
    const r = rule()
    r.conditions[0].value = 'Kadıköy'
    const w = mount(AudienceBuilder, { props: { rule: r } })
    const k = w.findAll('button.tog').find((b) => b.text() === 'Kadıköy')
    expect(k.attributes('aria-pressed')).toBe('true')
  })

  it('adds each condition type in the shape the server accepts', async () => {
    const w = mount(AudienceBuilder, { props: { rule: { conditions: [], channels: ['sms'], unsupported: [] } } })
    expect(w.text()).toContain('Everyone in the database')
    for (const k of ['Age', 'Language', 'Activity']) await button(w, k).trigger('click')
    expect(button(w, 'Age').attributes('disabled')).toBeDefined() // one age condition is enough
    await button(w, 'Update audience').trigger('click')
    expect(sent(w).conditions).toEqual([
      { field: 'age', op: 'between', value: [25, 40] },
      { field: 'language', op: 'eq', value: 'tr' },
      { event: 'purchase', op: 'did', within_days: 30 },
    ])
  })

  it('will not apply a condition that cannot be valid, and says why', async () => {
    const w = mount(AudienceBuilder, { props: { rule: { conditions: [], channels: ['sms'], unsupported: [] } } })
    await button(w, 'City').trigger('click')
    expect(w.get('.cond-err').text()).toBe('Pick at least one city.')
    expect(button(w, 'Update audience').attributes('disabled')).toBeDefined()
    await w.findAll('button.tog').find((b) => b.text() === 'Bursa').trigger('click')
    expect(w.find('.cond-err').exists()).toBe(false)
    expect(button(w, 'Update audience').attributes('disabled')).toBeUndefined()
  })

  it('edits age, language and activity in place', async () => {
    const w = mount(AudienceBuilder, {
      props: { rule: { conditions: [
        { field: 'age', op: 'gte', value: 30 }, { field: 'language', op: 'eq', value: 'tr' }, { event: 'cart_add', op: 'did', within_days: 30 },
      ], channels: ['sms'], unsupported: [] } },
    })
    await w.get('select[aria-label="Age rule"]').setValue('between')
    await w.get('input[aria-label="Maximum age"]').setValue('20')
    expect(w.get('.cond-err').text()).toBe('The first age must not be above the second.')
    await w.get('input[aria-label="Maximum age"]').setValue('45')
    await w.findAll('button').find((b) => b.text() === 'English').trigger('click')
    await w.get('select[aria-label="Did or did not"]').setValue('did_not')
    await w.get('input[aria-label=Days]').setValue('7')
    await button(w, 'Update audience').trigger('click')
    expect(sent(w).conditions).toEqual([
      { field: 'age', op: 'between', value: [30, 45] },
      { field: 'language', op: 'in', value: ['tr', 'en'] },
      { event: 'cart_add', op: 'did_not', within_days: 7 },
    ])
  })

  it('picks one or more languages, German included', async () => {
    const w = mount(AudienceBuilder, {
      props: { rule: { conditions: [{ field: 'language', op: 'eq', value: 'tr' }], channels: ['sms'], unsupported: [] } },
    })
    const lang = (n) => w.findAll('.cond button.tog').find((b) => b.text() === n)
    expect(w.findAll('.cond button.tog').map((b) => b.text())).toEqual(['Turkish', 'English', 'German'])
    await lang('German').trigger('click')
    await lang('English').trigger('click')
    expect(lang('Turkish').attributes('aria-pressed')).toBe('true')
    await button(w, 'Update audience').trigger('click')
    expect(sent(w).conditions).toEqual([{ field: 'language', op: 'in', value: ['tr', 'en', 'de'] }])
    await lang('Turkish').trigger('click')
    await lang('English').trigger('click')
    await button(w, 'Update audience').trigger('click')
    expect(sent(w).conditions).toEqual([{ field: 'language', op: 'eq', value: 'de' }])
    await lang('German').trigger('click')
    expect(w.get('.cond-err').text()).toBe('Pick at least one language.')
    expect(button(w, 'Update audience').attributes('disabled')).toBeDefined()
  })

  it('toggles the channels and keeps them in a fixed order', async () => {
    const w = mount(AudienceBuilder, { props: { rule: rule() } })
    const ch = (n) => w.get(`[data-test=channel-${n}]`)
    expect(ch('sms').attributes('aria-pressed')).toBe('true')
    await ch('sms').trigger('click')
    await ch('sms').trigger('click')
    await ch('email').trigger('click')
    await button(w, 'Update audience').trigger('click')
    expect(sent(w).channels).toEqual(['sms'])
  })

  it('locks every control while drafts are being written', () => {
    const w = mount(AudienceBuilder, { props: { rule: rule(), disabled: true } })
    expect(w.find('.add-row').exists()).toBe(false)
    expect(w.find('button.remove').exists()).toBe(false)
    expect(w.findAll('button.tog').every((b) => b.attributes('disabled') !== undefined)).toBe(true)
  })
})

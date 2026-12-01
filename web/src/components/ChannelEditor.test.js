import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import ChannelEditor from './ChannelEditor.vue'

const base = { id: 'tr-sms', label: 'SMS', kind: 'sms', longest: { first_name: 12 }, serverErrors: [] }

describe('ChannelEditor', () => {
  it('uses the shared field look: label and count on one line, the standard input, errors with an icon', () => {
    const w = mount(ChannelEditor, { props: { ...base, modelValue: 'a'.repeat(161) } })
    expect(w.classes()).toEqual(expect.arrayContaining(['field', 'err']))
    expect(w.get('.field-l label').text()).toBe('SMS')
    expect(w.get('.field-l [data-test=counter]').classes()).toContain('field-c')
    expect(w.get('textarea').classes()).toContain('input')
    expect(w.get('.field-e svg').exists()).toBe(true)
  })

  it('shows the counter over the limit as an error and reports invalid', async () => {
    const w = mount(ChannelEditor, { props: { ...base, modelValue: 'a'.repeat(161) } })
    const counter = w.get('[data-test=counter]')
    expect(counter.text()).toContain('161/160')
    expect(counter.classes()).toContain('over')
    expect(w.emitted('validity').at(-1)).toEqual([false])
  })

  it('shows SMS parts in plain words, with the encoding as a tooltip', () => {
    const w = mount(ChannelEditor, { props: { ...base, modelValue: 'Merhaba Şule' } })
    expect(w.get('[data-test=counter]').text()).toContain('1 SMS part')
    expect(w.get('[data-test=counter]').text()).not.toContain('UCS-2')
    expect(w.get('[data-test=counter]').attributes('title')).toBe('UCS-2 encoding')
    expect(w.find('[data-test=parts-hint]').exists()).toBe(false)
  })

  it('marks billed-part boundaries on the ruler and turns it amber past one part', () => {
    const one = mount(ChannelEditor, { props: { ...base, modelValue: 'Şule' } })
    expect(one.findAll('[data-test=ruler-tick]')).toHaveLength(2) // UCS-2: at 70 and 134
    expect(one.get('[data-test=ruler-fill]').classes()).not.toContain('multi')
    const two = mount(ChannelEditor, { props: { ...base, modelValue: 'Ş'.repeat(80) } })
    expect(two.get('[data-test=ruler-fill]').classes()).toContain('multi')
    const gsm = mount(ChannelEditor, { props: { ...base, modelValue: 'Hello' } })
    expect(gsm.findAll('[data-test=ruler-tick]')).toHaveLength(0) // one GSM-7 part fits the whole limit
  })

  it('explains why Turkish letters make a multi-part SMS', () => {
    const w = mount(ChannelEditor, { props: { ...base, modelValue: 'Ş'.repeat(80) } })
    expect(w.get('[data-test=counter]').text()).toContain('2 SMS parts')
    expect(w.get('[data-test=parts-hint]').text()).toContain('67 characters per part')
  })

  it('explains a malformed placeholder', () => {
    const w = mount(ChannelEditor, { props: { ...base, modelValue: 'Hi {{ first_name }}' } })
    expect(w.text()).toContain('Fix the placeholder')
    expect(w.get('textarea').attributes('aria-invalid')).toBe('true')
  })

  it('emits edits', async () => {
    const w = mount(ChannelEditor, { props: { ...base, modelValue: '' } })
    await w.get('textarea').setValue('Merhaba')
    expect(w.emitted('update:modelValue').at(-1)).toEqual(['Merhaba'])
  })

  it('shows one message per problem when the server reports the same field', () => {
    const w = mount(ChannelEditor, {
      props: { ...base, modelValue: 'a'.repeat(161), serverErrors: ['161 characters after filling placeholders, max 160'] },
    })
    expect(w.findAll('.errs .field-e')).toHaveLength(1)
    expect(w.text()).toContain('1 character too long')
  })

  it('still shows server-only problems such as links', () => {
    const w = mount(ChannelEditor, { props: { ...base, modelValue: 'Merhaba', serverErrors: ['link "bit.ly/x" is not in the brief'] } })
    expect(w.findAll('.errs .field-e')).toHaveLength(1)
    expect(w.text()).toContain('bit.ly/x')
  })

  it('grows the subject field to fit its text, with no resize handle (#48)', async () => {
    const w = mount(ChannelEditor, { props: { ...base, id: 'tr-subject', label: 'Email subject', kind: 'subject', modelValue: 'short' }, attachTo: document.body })
    const ta = w.get('textarea').element
    expect(ta.classList.contains('fit')).toBe(true)
    Object.defineProperty(ta, 'scrollHeight', { configurable: true, get: () => 66 })
    await w.setProps({ modelValue: 'a subject long enough to wrap onto a second line on a phone' })
    await w.vm.$nextTick()
    expect(ta.style.height).toBe('66px')
    w.unmount()
  })
})


import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import PreviewStage from './PreviewStage.vue'

const base = {
  sms: 'Merhaba Ayşe!', subject: 'Sepetin seni bekliyor', body: 'Merhaba Ayşe,\nindirim var.',
  parts: 1, person: { first_name: 'Ayşe', city: 'İstanbul' }, placeholder: false,
}

describe('PreviewStage', () => {
  it('shows the SMS on a phone', () => {
    const w = mount(PreviewStage, { props: { ...base, part: 'sms' } })
    expect(w.get('[data-test=rendered-sms]').text()).toContain('Merhaba Ayşe!')
    expect(w.find('[data-test=rendered-email]').exists()).toBe(false)
  })

  it('shows the email in a mail window, addressed to the sample person', () => {
    const w = mount(PreviewStage, { props: { ...base, body: 'Merhaba Ayşe,\n\nindirim var.\nbugün.', part: 'email' } })
    const mail = w.get('[data-test=rendered-email]')
    expect(mail.text()).toContain('Sepetin seni bekliyor')
    expect(mail.text()).toContain('To: Ayşe')
    expect(mail.findAll('.mail-body p').map((p) => p.text())).toEqual(['Merhaba Ayşe,', 'indirim var.\nbugün.'])
    expect(w.find('[data-test=rendered-sms]').exists()).toBe(false)
  })

  it('shows a placeholder before drafts', () => {
    const w = mount(PreviewStage, { props: { ...base, part: 'sms', placeholder: true } })
    expect(w.text()).toContain('Drafts appear here')
    expect(w.text()).not.toContain('Merhaba Ayşe!')
  })

  it('reports the worst-case parts', () => {
    expect(mount(PreviewStage, { props: { ...base, part: 'sms', parts: 2 } }).text()).toContain('SMS · up to 2 parts')
    expect(mount(PreviewStage, { props: { ...base, part: 'sms' } }).text()).toContain('SMS · 1 part')
  })
})

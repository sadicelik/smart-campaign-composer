import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import PreviewStage from './PreviewStage.vue'

const base = {
  sms: 'Merhaba Ayşe!', subject: 'Sepetin seni bekliyor', body: 'Merhaba Ayşe,\nindirim var.',
  channels: ['sms', 'email'], parts: 1, person: { first_name: 'Ayşe', city: 'İstanbul' }, placeholder: false,
}

describe('PreviewStage', () => {
  it('shows phone and inbox for both channels', () => {
    const w = mount(PreviewStage, { props: base })
    expect(w.text()).toContain('Ayşe from İstanbul receives')
    expect(w.get('[data-test=rendered-sms]').text()).toContain('Merhaba Ayşe!')
    expect(w.get('[data-test=rendered-email]').text()).toContain('Sepetin seni bekliyor')
  })

  it('hides the inbox for an SMS-only rule', () => {
    const w = mount(PreviewStage, { props: { ...base, channels: ['sms'] } })
    expect(w.find('[data-test=rendered-email]').exists()).toBe(false)
  })

  it('shows a placeholder before drafts', () => {
    const w = mount(PreviewStage, { props: { ...base, placeholder: true } })
    expect(w.text()).toContain('Drafts appear here')
  })

  it('reports the worst-case parts', () => {
    expect(mount(PreviewStage, { props: { ...base, parts: 2 } }).text()).toContain('SMS · up to 2 parts')
    expect(mount(PreviewStage, { props: base }).text()).toContain('SMS · 1 part')
  })

  it('edits the sample person', async () => {
    const w = mount(PreviewStage, { props: base })
    await w.get('input[aria-label="Sample first name"]').setValue('Mehmet')
    expect(w.emitted('update:person')[0][0]).toEqual({ first_name: 'Mehmet', city: 'İstanbul' })
  })
})

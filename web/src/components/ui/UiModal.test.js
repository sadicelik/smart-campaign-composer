import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import UiModal from './UiModal.vue'

describe('UiModal', () => {
  it('closes on Escape', async () => {
    const w = mount(UiModal, { props: { open: true, title: 'Delete?' }, global: { stubs: { teleport: true } } })
    await w.get('[role=dialog]').trigger('keydown', { key: 'Escape' })
    expect(w.emitted('close')).toHaveLength(1)
    w.unmount()
  })
})

import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import ThroughputChart from './ThroughputChart.vue'

describe('ThroughputChart', () => {
  it('stretches to the full width of its box instead of keeping its aspect ratio', () => {
    const w = mount(ThroughputChart, { props: { points: [{ t: 1, sms_rps: 50, email_rps: 20 }] } })
    expect(w.get('svg').attributes('preserveAspectRatio')).toBe('none')
  })

  it('has no text inside the stretched drawing (it would be distorted); the caption names the limit', () => {
    const w = mount(ThroughputChart, { props: { points: [] } })
    expect(w.find('svg text').exists()).toBe(false)
    expect(w.get('figcaption').text()).toContain('limit 100')
  })
})

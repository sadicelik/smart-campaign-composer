import { describe, expect, it } from 'vitest'
import { istanbulToISO, formatIstanbul } from './time.js'

describe('Istanbul time', () => {
  it('turns a datetime-local value in Istanbul time into a UTC instant', () => {
    expect(istanbulToISO('2026-11-28T14:00')).toBe('2026-11-28T11:00:00.000Z')
  })
  it('formats a UTC instant as Istanbul wall time', () => {
    expect(formatIstanbul('2026-11-28T11:00:00Z')).toBe('28 Nov 14:00')
  })

  it('returns null for a value the browser accepts but Date cannot represent', () => {
    expect(istanbulToISO('20266-11-28T14:00')).toBeNull()
    expect(istanbulToISO('')).toBeNull()
  })
})

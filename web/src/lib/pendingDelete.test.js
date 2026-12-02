import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

vi.mock('../api.js', () => ({ api: { deleteCampaigns: vi.fn(async (ids) => ({ deleted: ids, kept: [] })) } }))
import { api } from '../api.js'
import { isHidden, schedule, undo } from './pendingDelete.js'

describe('pending delete', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    vi.clearAllMocks()
  })
  afterEach(async () => {
    await vi.runAllTimersAsync()
    vi.useRealTimers()
  })

  it('hides the rows at once and deletes after 6 seconds', async () => {
    schedule([9])
    expect(isHidden(9)).toBe(true)
    await vi.advanceTimersByTimeAsync(5999)
    expect(api.deleteCampaigns).not.toHaveBeenCalled()
    await vi.advanceTimersByTimeAsync(1)
    expect(api.deleteCampaigns).toHaveBeenCalledWith([9])
    // Still hidden after the delete: a list loaded during the 6 seconds still has the row (#66).
    expect(isHidden(9)).toBe(true)
  })

  it('undo before the 6 seconds keeps the campaign', async () => {
    const token = schedule([10])
    undo(token)
    expect(isHidden(10)).toBe(false)
    await vi.advanceTimersByTimeAsync(7000)
    expect(api.deleteCampaigns).not.toHaveBeenCalled()
  })

  it('brings back what the server kept or failed to delete', async () => {
    const kept = vi.fn()
    api.deleteCampaigns.mockResolvedValueOnce({ deleted: [11], kept: [12] })
    schedule([11, 12], { onKept: kept })
    await vi.advanceTimersByTimeAsync(6000)
    expect(kept).toHaveBeenCalledWith([12])
    expect(isHidden(12)).toBe(false)

    const failed = vi.fn()
    api.deleteCampaigns.mockRejectedValueOnce(new Error('down'))
    schedule([13], { onKept: failed })
    await vi.advanceTimersByTimeAsync(6000)
    expect(failed).toHaveBeenCalledWith([13])
  })
})

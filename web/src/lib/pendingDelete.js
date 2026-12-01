// Undo-able deletes. Rows hide at once; the real delete runs after UNDO_MS unless undone.
// Module state, not a view's: leaving the page does not cancel or lose a pending delete.
import { reactive } from 'vue'
import { api } from '../api.js'

export const UNDO_MS = 6000

const pending = reactive(new Map()) // token -> { ids, timer }
let seq = 0

export const isPending = (id) => [...pending.values()].some((p) => p.ids.includes(id))

// onDeleted lets the open list drop the rows the server removed; onKept brings back what it kept.
export function schedule(ids, { onKept = () => {}, onDeleted = () => {} } = {}) {
  const token = ++seq
  const timer = setTimeout(async () => {
    try {
      const { deleted = [], kept = [] } = await api.deleteCampaigns(ids)
      if (deleted.length) onDeleted(deleted)
      if (kept.length) onKept(kept)
    } catch {
      onKept(ids)
    } finally {
      pending.delete(token)
    }
  }, UNDO_MS)
  pending.set(token, { ids, timer })
  return token
}

export function undo(token) {
  const p = pending.get(token)
  if (!p) return
  clearTimeout(p.timer)
  pending.delete(token)
}

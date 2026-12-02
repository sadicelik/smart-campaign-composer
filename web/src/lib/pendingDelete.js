// Undo-able deletes. Rows hide at once; the real delete runs after UNDO_MS unless undone.
// Module state, not a view's: leaving the page does not cancel or lose a pending delete.
import { reactive } from 'vue'
import { api } from '../api.js'

export const UNDO_MS = 6000

const pending = reactive(new Map()) // token -> { ids, timer }
// Deleted ids stay hidden for the session: a list loaded during the undo window still has their rows (#66).
const gone = reactive(new Set())
let seq = 0

export const isHidden = (id) => gone.has(id) || [...pending.values()].some((p) => p.ids.includes(id))

// onKept brings back what the server kept.
export function schedule(ids, { onKept = () => {} } = {}) {
  const token = ++seq
  const timer = setTimeout(async () => {
    try {
      const { deleted = [], kept = [] } = await api.deleteCampaigns(ids)
      deleted.forEach((id) => gone.add(id))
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

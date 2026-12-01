// Toast service, shared through provide/inject. A toast may carry one action (e.g. Undo).
import { inject, ref } from 'vue'

export const TOAST_KEY = Symbol('toasts')

export function createToasts() {
  const items = ref([])
  let seq = 0
  const timers = new Map()
  function dismiss(id) {
    clearTimeout(timers.get(id))
    timers.delete(id)
    items.value = items.value.filter((x) => x.id !== id)
  }
  function push({ text, body = '', tone = 'info', action = null, ms = 5000 }) {
    const id = ++seq
    items.value = [...items.value, { id, text, body, tone, action, ms }]
    timers.set(id, setTimeout(() => dismiss(id), ms))
    return id
  }
  function act(x) {
    dismiss(x.id)
    x.action?.run()
  }
  return { items, push, dismiss, act }
}

export const useToast = () => inject(TOAST_KEY)

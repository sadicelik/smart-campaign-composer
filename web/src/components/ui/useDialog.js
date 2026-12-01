// Focus handling shared by modal and drawer: focus the first control on open, trap Tab,
// close on Escape, give focus back to whatever opened the dialog.
import { nextTick, onBeforeUnmount, ref, watch } from 'vue'

export function useDialog(props, emit) {
  const box = ref(null)
  let prev = null
  watch(
    () => props.open,
    async (open) => {
      if (open) {
        prev = document.activeElement
        await nextTick()
        ;(box.value?.querySelector('[data-autofocus]') || box.value?.querySelector('button, input, textarea, select'))?.focus()
      } else if (prev && document.contains(prev)) {
        prev.focus()
      }
    },
    { immediate: true },
  )
  onBeforeUnmount(() => prev && document.contains(prev) && prev.focus())
  function keys(e) {
    if (e.key === 'Escape') {
      e.stopPropagation()
      emit('close')
      return
    }
    if (e.key !== 'Tab' || !box.value) return
    const f = [...box.value.querySelectorAll('button:not([disabled]), input, textarea, select, a[href]')]
    if (!f.length) return
    const first = f[0]
    const last = f[f.length - 1]
    if (e.shiftKey && document.activeElement === first) {
      e.preventDefault()
      last.focus()
    } else if (!e.shiftKey && document.activeElement === last) {
      e.preventDefault()
      first.focus()
    }
  }
  return { box, keys }
}

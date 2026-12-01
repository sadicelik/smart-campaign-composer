// Hash router. #/compose/new?segment=3 → { name: 'compose', id: null, params: { segment: 3 } }.
import { ref } from 'vue'

const NAMED = ['campaigns', 'segments', 'templates', 'settings']

export function parse(hash) {
  const [path, query = ''] = (hash || '').replace(/^#/, '').split('?')
  const parts = path.split('/').filter(Boolean)
  const params = {}
  for (const [k, v] of new URLSearchParams(query)) {
    if ((k === 'segment' || k === 'template') && /^\d+$/.test(v)) params[k] = Number(v)
  }
  const num = (s) => (/^\d+$/.test(s ?? '') ? Number(s) : null)
  const [head, sub] = parts
  if (!head || (head === 'compose' && (!sub || sub === 'new'))) return { name: 'compose', id: null, params }
  if (head === 'compose' && num(sub) !== null) return { name: 'compose', id: num(sub), params }
  if (head === 'send' && num(sub) !== null) return { name: 'send', id: num(sub), params }
  if (head === 'campaigns' && num(sub) !== null) return { name: 'campaign', id: num(sub), params }
  if (NAMED.includes(head)) return { name: head, id: null, params }
  return { name: 'campaigns', id: null, params }
}

export function useRoute() {
  const hash = ref(location.hash)
  const onHash = () => (hash.value = location.hash)
  window.addEventListener('hashchange', onHash)
  return { hash, stop: () => window.removeEventListener('hashchange', onHash) }
}

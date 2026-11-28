// Mirrors internal/content (Go). UI feedback only: the backend validator is authoritative.

const GSM_BASIC =
  '@£$¥èéùìòÇ\nØø\rÅåΔ_ΦΓΛΩΠΨΣΘΞÆæßÉ !"#¤%&\'()*+,-./0123456789:;<=>?' +
  '¡ABCDEFGHIJKLMNOPQRSTUVWXYZÄÖÑÜ§¿abcdefghijklmnopqrstuvwxyzäöñüà'
const GSM_EXT = '^{}\\[~]|€\f'

export const MAX = { sms: 160, subject: 80, body: 5000 }
export const ALLOWED = ['first_name', 'city']
// A/B elements (internal/content.Elements) as the marketer reads them.
export const ELEMENT_NAME = { sms_body: 'SMS text', email_subject: 'email subject', email_body: 'email body' }

const parts = (n, single, multi) => (n === 0 ? 0 : n <= single ? 1 : Math.ceil(n / multi))

export function encoding(text) {
  let septets = 0
  for (const ch of text) {
    if (GSM_BASIC.includes(ch)) septets += 1
    else if (GSM_EXT.includes(ch)) septets += 2
    else return { enc: 'UCS-2', segments: parts(text.length, 70, 67) } // .length counts UTF-16 units
  }
  return { enc: 'GSM-7', segments: parts(septets, 160, 153) }
}

const TOKEN = /\{\{([a-z_]+)\}\}/g

export function placeholders(text) {
  const names = []
  for (const m of text.matchAll(TOKEN)) if (!names.includes(m[1])) names.push(m[1])
  return { names, malformed: /[{}]/.test(text.replace(TOKEN, '')) }
}

export function expandedLength(text, longest = {}) {
  let n = [...text].length
  for (const m of text.matchAll(TOKEN)) n += (longest[m[1]] ?? 0) - m[0].length
  return n
}

export const render = (text, vals) => text.replace(TOKEN, (_, k) => vals[k] ?? '')

// Problems the editor can show before the server answers.
export function localErrors(text, max, longest) {
  const errs = []
  if (!text.trim()) errs.push('Write something here.')
  const { names, malformed } = placeholders(text)
  if (malformed) errs.push('Fix the placeholder: use exactly {{first_name}} or {{city}}.')
  for (const n of names) if (!ALLOWED.includes(n)) errs.push(`{{${n}}} is not available. Use {{first_name}} or {{city}}.`)
  const len = expandedLength(text, longest)
  if (len > max) {
    const n = len - max
    errs.push(`${n} character${n === 1 ? '' : 's'} too long with the longest real name filled in.`)
  }
  return errs
}

// partialContent pulls the fields out of a JSON object that is still streaming in,
// so drafts appear in their fields as Claude writes them.
const FIELD = /"(tr|en|sms|email|subject|body)"\s*:\s*(?:"((?:[^"\\]|\\.)*)(")?)?/g

export function partialContent(buf) {
  const out = {}
  let lang, channel
  for (const m of buf.matchAll(FIELD)) {
    const [, key, raw] = m
    if (key === 'tr' || key === 'en') { lang = key; channel = undefined; continue }
    if (key === 'sms' || key === 'email') { channel = key; continue }
    if (!lang || !channel || raw === undefined) continue
    out[lang] ??= {}
    out[lang][channel] ??= {}
    out[lang][channel][key] = unescape(raw)
  }
  return out
}

function unescape(s) {
  try {
    return JSON.parse('"' + s.replace(/\\$/, '') + '"')
  } catch {
    return s
  }
}

// partialPair splits a streaming A/B answer {"a": {...}, "b": {"varies": "...", "content": {...}}}.
// Quotes inside copy arrive escaped (\"), so an unescaped "b": key can only be the B object.
const B_KEY = /(?<!\\)"b"\s*:\s*\{/
export function partialPair(buf) {
  const m = B_KEY.exec(buf)
  const head = m ? buf.slice(0, m.index) : buf
  const tail = m ? buf.slice(m.index + m[0].length) : ''
  return {
    a: partialContent(head),
    b: { varies: /"varies"\s*:\s*"([a-z_]*)"/.exec(tail)?.[1] ?? '', content: partialContent(tail) },
  }
}

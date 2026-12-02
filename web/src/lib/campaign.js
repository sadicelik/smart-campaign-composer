// Small helpers shared by the campaign views.
// A campaign's name, or the brief's first line for campaigns made before names.
export const nameOf = (c) => c?.name?.trim() || (c?.brief || '').split('\n')[0].trim() || 'Untitled campaign'
export const deletable = (c) => c.status === 'draft' || c.status === 'done'
export const finishedCount = (t) => (t?.sent ?? 0) + (t?.failed ?? 0) + (t?.skipped ?? 0)
export const totalCount = (t) => Object.values(t ?? {}).reduce((a, b) => a + b, 0)
export const plural = (n, word) => `${n.toLocaleString('en-US')} ${word}${n === 1 ? '' : 's'}`
const day = new Intl.DateTimeFormat('en-GB', { timeZone: 'Europe/Istanbul', day: 'numeric', month: 'short', year: 'numeric' })
export const formatDay = (iso) => (iso ? day.format(new Date(iso)) : '')
// Audience languages, in the order the whitelist in internal/audience/rule.go lists them.
export const LANG_NAME = { tr: 'Turkish', en: 'English', de: 'German' }

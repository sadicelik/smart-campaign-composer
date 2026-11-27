import { describe, expect, it } from 'vitest'
import { encoding, placeholders, expandedLength, partialContent, partialPair } from './sms.js'

describe('encoding mirrors the Go implementation', () => {
  const cases = [
    ['Merhaba', 'GSM-7', 1],
    ['Şule', 'UCS-2', 1],
    ['', 'GSM-7', 0],
    ['a'.repeat(160), 'GSM-7', 1],
    ['a'.repeat(161), 'GSM-7', 2],
    ['a'.repeat(159) + '€', 'GSM-7', 2],
    ['ş'.repeat(70), 'UCS-2', 1],
    ['ş'.repeat(71), 'UCS-2', 2],
    ['ş'.repeat(134), 'UCS-2', 2],
    ['ş'.repeat(135), 'UCS-2', 3],
    ['Hi 🛒', 'UCS-2', 1],
    ['ç is GSM? no: Ç is', 'UCS-2', 1],
    ['Ç ö ü é', 'GSM-7', 1],
  ]
  it.each(cases)('%j', (text, enc, segments) => {
    expect(encoding(text)).toEqual({ enc, segments })
  })
})

describe('placeholders', () => {
  it('finds tokens in order', () => {
    expect(placeholders('Hi {{first_name}} from {{city}}')).toEqual({ names: ['first_name', 'city'], malformed: false })
  })
  it.each(['{{ first_name }}', '{{first_name}', '{first_name}}', '{{}}'])('%s is malformed', (s) => {
    expect(placeholders(s).malformed).toBe(true)
  })
  it('expands with the longest value', () => {
    expect(expandedLength('{{first_name}}!', { first_name: 12 })).toBe(13)
  })
})

describe('partialContent reads fields out of a half-streamed JSON object', () => {
  it('fills what has arrived so far', () => {
    const buf = '{"tr":{"sms":{"body":"Merhaba {{first_name}}, sep'
    expect(partialContent(buf)).toEqual({ tr: { sms: { body: 'Merhaba {{first_name}}, sep' } } })
  })
  it('handles escapes and later languages', () => {
    const buf = '{"tr":{"sms":{"body":"a\\"b"},"email":{"subject":"S","body":"x\\ny"}},"en":{"sms":{"body":"Hi'
    expect(partialContent(buf)).toEqual({
      tr: { sms: { body: 'a"b' }, email: { subject: 'S', body: 'x\ny' } },
      en: { sms: { body: 'Hi' } },
    })
  })
})

describe('partialPair splits a streaming {a, b} answer', () => {
  it('reads A, then B with what it varies', () => {
    const buf = '{"a":{"tr":{"sms":{"body":"A metni"},"email":{"subject":"S","body":"B"}}},"b":{"varies":"sms_body","content":{"tr":{"sms":{"body":"B met'
    expect(partialPair(buf)).toEqual({
      a: { tr: { sms: { body: 'A metni' }, email: { subject: 'S', body: 'B' } } },
      b: { varies: 'sms_body', content: { tr: { sms: { body: 'B met' } } } },
    })
  })
  it('has an empty B while A streams, and ignores an escaped "b" inside copy', () => {
    const buf = '{"a":{"tr":{"sms":{"body":"say \\"b\\": {x}'
    expect(partialPair(buf)).toEqual({ a: { tr: { sms: { body: 'say "b": {x}' } } }, b: { varies: '', content: {} } })
  })
})

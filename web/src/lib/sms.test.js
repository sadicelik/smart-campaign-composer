import { describe, expect, it } from 'vitest'
import { encoding, placeholders, expandedLength, partialContent, partialB, variesLabel } from './sms.js'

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
  it('reads German', () => {
    const buf = '{"tr":{"sms":{"body":"a"}},"de":{"sms":{"body":"Hallo'
    expect(partialContent(buf)).toEqual({ tr: { sms: { body: 'a' } }, de: { sms: { body: 'Hallo' } } })
  })
})

describe('partialB reads a streaming B variant', () => {
  it('reads the elements it varies and the copy so far', () => {
    const buf = '{"varies":["sms_body","email_subject"],"content":{"tr":{"sms":{"body":"B met'
    expect(partialB(buf)).toEqual({ varies: ['sms_body', 'email_subject'], content: { tr: { sms: { body: 'B met' } } } })
  })
  it('keeps only complete element names while the list streams', () => {
    expect(partialB('{"varies":["sms_body","email_sub')).toEqual({ varies: ['sms_body'], content: {} })
  })
})

describe('variesLabel names what B tests', () => {
  it('joins the elements in plain words', () => {
    expect(variesLabel(['sms_body', 'email_subject'])).toBe('SMS text and email subject')
    expect(variesLabel(['email_body'])).toBe('email body')
    expect(variesLabel([])).toBe('')
  })
})

import { describe, expect, it } from 'vitest'
import { parse } from './router.js'

describe('router', () => {
  it('parses every route', () => {
    expect(parse('#/campaigns')).toEqual({ name: 'campaigns', id: null, params: {} })
    expect(parse('#/campaigns/12')).toEqual({ name: 'campaign', id: 12, params: {} })
    expect(parse('#/compose/new')).toEqual({ name: 'compose', id: null, params: {} })
    expect(parse('#/compose/4')).toEqual({ name: 'compose', id: 4, params: {} })
    expect(parse('#/send/5')).toEqual({ name: 'send', id: 5, params: {} })
    expect(parse('#/segments')).toEqual({ name: 'segments', id: null, params: {} })
    expect(parse('#/templates').name).toBe('templates')
    expect(parse('#/settings').name).toBe('settings')
  })

  it('sends old and empty links to the composer', () => {
    expect(parse('')).toEqual({ name: 'compose', id: null, params: {} })
    expect(parse('#/')).toEqual({ name: 'compose', id: null, params: {} })
    expect(parse('#/compose')).toEqual({ name: 'compose', id: null, params: {} })
  })

  it('falls back to campaigns for an unknown hash', () => {
    expect(parse('#/nowhere').name).toBe('campaigns')
  })

  it('reads segment and template from the query', () => {
    expect(parse('#/compose/new?segment=3')).toEqual({ name: 'compose', id: null, params: { segment: 3 } })
    expect(parse('#/compose/new?template=2').params).toEqual({ template: 2 })
  })
})

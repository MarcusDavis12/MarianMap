import { describe, expect, it } from 'vitest'
import { EMPTY_FILTERS } from '../filters/filters'
import { buildSearch, parseSearch, type UrlState } from './urlState'

describe('URL state', () => {
  it('survives a round trip', () => {
    const state: UrlState = {
      filters: { q: 'São & co', from: 1800, to: 1899, countries: ['FR', 'PT'], statuses: ['vatican', 'bishop'] },
      site: 'lourdes-1858',
      view: 'stats',
    }
    expect(parseSearch(buildSearch(state))).toEqual(state)
  })

  it('leaves the plain map without a query string', () => {
    expect(buildSearch({ filters: EMPTY_FILTERS, site: null, view: 'map' })).toBe('')
    expect(parseSearch('')).toEqual({ filters: EMPTY_FILTERS, site: null, view: 'map' })
  })

  it('ignores malformed and unknown values', () => {
    const search = '?from=abc&to=0&country=France&country=fr&country=FR&status=bogus&site=../x&view=admin&utm=1'
    expect(parseSearch(search)).toEqual({
      filters: { ...EMPTY_FILTERS, countries: ['FR'] },
      site: null,
      view: 'map',
    })
    expect(parseSearch(`?q=${'x'.repeat(200)}`).filters.q).toHaveLength(100)
  })
})

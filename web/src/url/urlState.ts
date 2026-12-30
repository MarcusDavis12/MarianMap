import { APPROVAL_STATUSES } from '../api/types'
import type { Filters } from '../filters/filters'

export type View = 'map' | 'stats'

/** Everything a shared link restores. */
export interface UrlState {
  filters: Filters
  /** Slug of the open site. */
  site: string | null
  view: View
}

/** The API's limits, so a hand-edited link cannot cause a rejected request. */
const MAX_QUERY_LENGTH = 100
const MAX_YEAR = 9999

function parseYear(value: string | null): number | null {
  if (value === null || !/^\d{1,4}$/.test(value)) return null
  const year = Number(value)
  return year >= 1 && year <= MAX_YEAR ? year : null
}

/** Reads a query string, ignoring anything unknown or malformed. */
export function parseSearch(search: string): UrlState {
  const params = new URLSearchParams(search)
  const countries = params.getAll('country').map((code) => code.toUpperCase())
  const statuses = params.getAll('status')
  const site = params.get('site')
  return {
    filters: {
      q: (params.get('q') ?? '').slice(0, MAX_QUERY_LENGTH),
      from: parseYear(params.get('from')),
      to: parseYear(params.get('to')),
      countries: [...new Set(countries.filter((code) => /^[A-Z]{2}$/.test(code)))],
      statuses: APPROVAL_STATUSES.filter((status) => statuses.includes(status)),
    },
    site: site !== null && /^[a-z0-9-]+$/.test(site) ? site : null,
    view: params.get('view') === 'stats' ? 'stats' : 'map',
  }
}

/** The query string for a state, `''` for the plain map. Defaults are left out. */
export function buildSearch({ filters, site, view }: UrlState): string {
  const params = new URLSearchParams()
  const q = filters.q.trim()
  if (q) params.set('q', q)
  if (filters.from !== null) params.set('from', String(filters.from))
  if (filters.to !== null) params.set('to', String(filters.to))
  for (const code of [...filters.countries].sort()) params.append('country', code)
  for (const status of APPROVAL_STATUSES) {
    if (filters.statuses.includes(status)) params.append('status', status)
  }
  if (site !== null) params.set('site', site)
  if (view !== 'map') params.set('view', view)
  const search = params.toString()
  return search && `?${search}`
}

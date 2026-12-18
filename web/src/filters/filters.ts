import type { ApparitionQuery, ApprovalStatus } from '../api/types'

/**
 * Everything the user can filter by. Kept as plain, serialisable data so it
 * can later be mirrored into the URL (see `toApparitionQuery`, whose output
 * `buildApparitionsQuery` already turns into a query string).
 */
export interface Filters {
  from: number | null
  to: number | null
  /** ISO 3166-1 alpha-2 country codes. */
  countries: string[]
  statuses: ApprovalStatus[]
  q: string
}

export const EMPTY_FILTERS: Filters = {
  from: null,
  to: null,
  countries: [],
  statuses: [],
  q: '',
}

export function toApparitionQuery(filters: Filters): ApparitionQuery {
  return {
    from: filters.from,
    to: filters.to,
    country: filters.countries,
    status: filters.statuses,
    q: filters.q,
  }
}

export function hasActiveFilters(filters: Filters): boolean {
  return (
    filters.from !== null ||
    filters.to !== null ||
    filters.countries.length > 0 ||
    filters.statuses.length > 0 ||
    filters.q.trim() !== ''
  )
}

export function isYearRangeInverted({ from, to }: Filters): boolean {
  return from !== null && to !== null && from > to
}

/** Adds `value` to `list` if absent, removes it if present. */
export function toggle<T>(list: readonly T[], value: T): T[] {
  return list.includes(value) ? list.filter((item) => item !== value) : [...list, value]
}

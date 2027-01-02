import type { ApparitionProperties, ApparitionQuery, ApprovalStatus } from '../api/types'

/**
 * Everything the user can filter by. Plain, serialisable data, so it can be
 * mirrored into the address (see `url/urlState.ts`).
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

/**
 * The query for everything but the years. Those are applied in the browser
 * (see `isWithinYears`), so the timeline can move without a request per step
 * and can show how many sites lie outside the chosen range.
 */
export function toApparitionQuery(
  filters: Pick<Filters, 'countries' | 'statuses' | 'q'>,
): ApparitionQuery {
  return {
    country: filters.countries,
    status: filters.statuses,
    q: filters.q,
  }
}

/** Same rule as the API's `from`/`to`: the site's own years overlap the range. */
export function isWithinYears(
  { startYear, endYear }: Pick<ApparitionProperties, 'startYear' | 'endYear'>,
  { from, to }: Pick<Filters, 'from' | 'to'>,
): boolean {
  return (from === null || (endYear ?? startYear) >= from) && (to === null || startYear <= to)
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

export function isYearRangeInverted({ from, to }: Pick<Filters, 'from' | 'to'>): boolean {
  return from !== null && to !== null && from > to
}

/** Says what the years are limited to, if anything. */
export function describeYears({ from, to }: Pick<Filters, 'from' | 'to'>): string {
  if (from === null && to === null) return 'Any'
  if (to === null) return `From ${from}`
  if (from === null) return `Until ${to}`
  return from === to ? String(from) : `${from} to ${to}`
}

/** Adds `value` to `list` if absent, removes it if present. */
export function toggle<T>(list: readonly T[], value: T): T[] {
  return list.includes(value) ? list.filter((item) => item !== value) : [...list, value]
}

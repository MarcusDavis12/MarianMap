import { STATUS_META } from '../api/status'
import { APPROVAL_STATUSES, type ApparitionFeature, type ApprovalStatus } from '../api/types'

export interface CenturyCount {
  /** First year of the century: 1200 for 1200–1299. */
  start: number
  count: number
}

export interface StatusCount {
  status: ApprovalStatus
  label: string
  count: number
}

export interface CountryCount {
  country: string
  count: number
}

export interface Stats {
  total: number
  /** Every century from the first with a site to the last, empty ones included. */
  centuries: CenturyCount[]
  /** All statuses in the contract's order, zeros included. */
  statuses: StatusCount[]
  /** Most sites first, then by name. */
  countries: CountryCount[]
}

export function tally<K>(keys: K[]): Map<K, number> {
  const counts = new Map<K, number>()
  for (const key of keys) counts.set(key, (counts.get(key) ?? 0) + 1)
  return counts
}

/**
 * Counts the given sites. Centuries run 1200–1299, not 1201–1300, because the
 * source groups its lists that way. `/api/stats` follows the same rule.
 */
export function computeStats(features: readonly Pick<ApparitionFeature, 'properties'>[]): Stats {
  const sites = features.map((feature) => feature.properties)
  const byCentury = tally(sites.map((site) => Math.floor(site.startYear / 100)))
  const byStatus = tally(sites.map((site) => site.approvalStatus))
  const byCountry = tally(sites.map((site) => site.country))

  const used = [...byCentury.keys()]
  const first = Math.min(...used)
  const length = used.length > 0 ? Math.max(...used) - first + 1 : 0

  return {
    total: sites.length,
    centuries: Array.from({ length }, (_, i) => ({
      start: (first + i) * 100,
      count: byCentury.get(first + i) ?? 0,
    })),
    statuses: APPROVAL_STATUSES.map((status) => ({
      status,
      label: STATUS_META[status].label,
      count: byStatus.get(status) ?? 0,
    })),
    countries: [...byCountry]
      .map(([country, count]) => ({ country, count }))
      .sort((a, b) => b.count - a.count || a.country.localeCompare(b.country)),
  }
}

/** Round axis values from 0 to at least `max`, in whole steps. */
export function axisTicks(max: number): number[] {
  const rough = Math.max(1, max / 4)
  const power = 10 ** Math.floor(Math.log10(rough))
  const step = [1, 2, 5, 10].map((n) => n * power).find((n) => n >= rough)!
  return Array.from({ length: Math.ceil(max / step) + 1 }, (_, i) => i * step)
}

/** "29%", or "<1%" for a share too small to round up. */
export function formatShare(count: number, total: number): string {
  if (count === 0 || total === 0) return '0%'
  const percent = (count / total) * 100
  return percent < 1 ? '<1%' : `${Math.round(percent)}%`
}

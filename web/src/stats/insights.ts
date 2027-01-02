import { APPROVAL_STATUSES, type ApparitionProperties, type ApprovalStatus } from '../api/types'
import { tally } from './stats'

/**
 * The patterns behind the statistics view. Every function takes plain site
 * properties and returns plain data, so the wording and the charts always
 * follow the dataset as loaded.
 */

type Site = ApparitionProperties

function groupBy(sites: readonly Site[], keyOf: (site: Site) => string): Map<string, Site[]> {
  const groups = new Map<string, Site[]>()
  for (const site of sites) {
    const group = groups.get(keyOf(site))
    if (group) group.push(site)
    else groups.set(keyOf(site), [site])
  }
  return groups
}

/**
 * True for a site the source dates only to its century. Such a site starts in
 * the century's first year in the data, which says nothing about the real
 * year or decade.
 */
export function isCenturyOnly({ startYear, endYear }: Pick<Site, 'startYear' | 'endYear'>) {
  return endYear !== null && endYear - startYear >= 99
}

interface Feast {
  name: string
  month: number
  day: number
}

/**
 * Marian feasts of the Roman calendar. The list is settled in advance rather
 * than picked from the busiest days, and leaves out feasts that commemorate an
 * apparition (Lourdes, Fátima, Guadalupe), which would be circular. Before
 * 1969 the Visitation was kept on 2 July, and since then on 31 May.
 */
export const MARIAN_FEASTS: readonly Feast[] = [
  { name: 'Mary, Mother of God', month: 1, day: 1 },
  { name: 'Presentation of the Lord (Candlemas)', month: 2, day: 2 },
  { name: 'Annunciation', month: 3, day: 25 },
  { name: 'Visitation', month: 5, day: 31 },
  { name: 'Visitation (until 1969)', month: 7, day: 2 },
  { name: 'Our Lady of Mount Carmel', month: 7, day: 16 },
  { name: 'Assumption', month: 8, day: 15 },
  { name: 'Queenship of Mary', month: 8, day: 22 },
  { name: 'Nativity of Mary', month: 9, day: 8 },
  { name: 'Our Lady of Sorrows', month: 9, day: 15 },
  { name: 'Our Lady of the Rosary', month: 10, day: 7 },
  { name: 'Presentation of Mary', month: 11, day: 21 },
  { name: 'Immaculate Conception', month: 12, day: 8 },
]

const DAYS_IN_YEAR = 365.25

export interface FeastDays {
  /** Sites whose month and day are both known. */
  dated: number
  /** Every day of a leap year, in order. */
  days: { month: number; day: number; count: number; feast: string | null }[]
  /** Every feast, busiest first. `ratio` compares it with an even spread. */
  feasts: (Feast & { count: number; ratio: number })[]
  onFeasts: number
  /** How many times more sites fall on feasts than an even spread would give. */
  ratio: number
}

export function feastDays(sites: readonly Site[]): FeastDays {
  const key = (month: number, day: number) => month * 100 + day
  const counts = tally(
    sites.flatMap(({ startMonth, startDay }) =>
      startMonth != null && startDay != null ? [key(startMonth, startDay)] : [],
    ),
  )
  const dated = [...counts.values()].reduce((sum, count) => sum + count, 0)
  const even = dated / DAYS_IN_YEAR
  const feasts = MARIAN_FEASTS.map((feast) => {
    const count = counts.get(key(feast.month, feast.day)) ?? 0
    return { ...feast, count, ratio: dated > 0 ? count / even : 0 }
  }).sort((a, b) => b.count - a.count)
  const onFeasts = feasts.reduce((sum, { count }) => sum + count, 0)

  return {
    dated,
    days: Array.from({ length: 366 }, (_, index) => {
      const date = new Date(Date.UTC(2000, 0, index + 1))
      const [month, day] = [date.getUTCMonth() + 1, date.getUTCDate()]
      return {
        month,
        day,
        count: counts.get(key(month, day)) ?? 0,
        feast: MARIAN_FEASTS.find((f) => f.month === month && f.day === day)?.name ?? null,
      }
    }),
    feasts,
    onFeasts,
    ratio: dated > 0 ? onFeasts / (even * MARIAN_FEASTS.length) : 0,
  }
}

export interface Burst {
  country: string
  countryCode: string | null
  year: number
  count: number
  /** Sites that began anywhere that year. */
  yearTotal: number
}

/** The countries and years in which the most sites began, busiest first. */
export function bursts(sites: readonly Site[], { min = 5, limit = 8 } = {}): Burst[] {
  const dated = sites.filter((site) => !isCenturyOnly(site))
  const years = tally(dated.map((site) => site.startYear))
  const found = new Map<string, Burst>()
  for (const { country, countryCode, startYear: year } of dated) {
    const key = `${country}|${year}`
    const burst = found.get(key)
    if (burst) burst.count += 1
    else found.set(key, { country, countryCode, year, count: 1, yearTotal: years.get(year)! })
  }
  return [...found.values()]
    .filter(({ count }) => count >= min)
    .sort((a, b) => b.count - a.count || a.year - b.year || a.country.localeCompare(b.country))
    .slice(0, limit)
}

export interface DecadeCount {
  /** First year of the decade. */
  start: number
  count: number
}

const decadeOf = (year: number) => Math.floor(year / 10) * 10

/** Sites that began in each decade from `from` to the latest, empty ones included. */
export function decades(sites: readonly Site[], from = 1800): DecadeCount[] {
  const starts = sites
    .filter((site) => site.startYear >= from && !isCenturyOnly(site))
    .map((site) => decadeOf(site.startYear))
  if (starts.length === 0) return []
  const counts = tally(starts)
  const last = Math.max(...starts)
  return Array.from({ length: (last - from) / 10 + 1 }, (_, i) => {
    const start = from + i * 10
    return { start, count: counts.get(start) ?? 0 }
  })
}

export interface CountryDecades {
  country: string
  total: number
  /** The same decades for every country, so they can share a scale. */
  decades: DecadeCount[]
  peak: DecadeCount
}

/** How the countries with the most sites since `from` rose and fell. */
export function countryDecades(
  sites: readonly Site[],
  { from = 1800, limit = 5 } = {},
): CountryDecades[] {
  const recent = sites.filter((site) => site.startYear >= from && !isCenturyOnly(site))
  const all = decades(recent, from)
  return [...groupBy(recent, (site) => site.country)]
    .map(([country, own]) => {
      const counts = tally(own.map((site) => decadeOf(site.startYear)))
      const series = all.map(({ start }) => ({ start, count: counts.get(start) ?? 0 }))
      const peak = series.reduce((best, d) => (d.count > best.count ? d : best))
      return { country, total: own.length, decades: series, peak }
    })
    .sort((a, b) => b.total - a.total || a.country.localeCompare(b.country))
    .slice(0, limit)
}

/** The busiest run of two decades in a row; null when there are fewer. */
export function busiestPair(series: readonly DecadeCount[]): DecadeCount | null {
  return series.slice(1).reduce<DecadeCount | null>((best, { count }, index) => {
    const pair = { start: series[index].start, count: series[index].count + count }
    return best === null || pair.count > best.count ? pair : best
  }, null)
}

/** The statuses by which the Catholic Church has approved a site in some form. */
export const APPROVED: readonly ApprovalStatus[] = ['vatican', 'bishop', 'faith_expression']

export interface Outcomes {
  total: number
  approved: number
  negative: number
  undecided: number
}

export function outcomes(sites: readonly Site[]): Outcomes {
  const counts = tally(sites.map((site) => site.approvalStatus))
  return {
    total: sites.length,
    approved: APPROVED.reduce((sum, status) => sum + (counts.get(status) ?? 0), 0),
    negative: counts.get('negative') ?? 0,
    undecided: counts.get('no_decision') ?? 0,
  }
}

export interface Period {
  label: string
  /** Null for the open start of the first period. */
  from: number | null
  to: number
  kind: 'century' | 'decade'
}

export interface CountryPeriods {
  periods: Period[]
  rows: { country: string; countryCode: string | null; total: number; counts: number[] }[]
  /** The largest single cell, which tops the colour scale. */
  most: number
}

/**
 * Sites of the busiest countries by period: everything before 1000, then
 * centuries, then decades from 1900, when reports become frequent. Sites known
 * only to the century are counted there but never in a decade.
 */
export function countryPeriods(sites: readonly Site[], limit = 12): CountryPeriods {
  const lastYear = sites.reduce((last, site) => Math.max(last, site.startYear), 0)
  const firstYear = sites.reduce((first, site) => Math.min(first, site.startYear), Infinity)
  const all: Period[] = [{ label: 'Before 1000', from: null, to: 999, kind: 'century' }]
  for (let from = 1000; from < 1900; from += 100) {
    all.push({ label: `${from}–${from + 99}`, from, to: from + 99, kind: 'century' })
  }
  for (let from = 1900; from <= lastYear; from += 10) {
    all.push({ label: `${from}s`, from, to: from + 9, kind: 'decade' })
  }
  const periods = all.filter(({ from, to }) => to >= firstYear && (from ?? 0) <= lastYear)

  const rows = [...groupBy(sites, (site) => site.country)]
    .map(([country, own]) => ({
      country,
      countryCode: own[0].countryCode,
      total: own.length,
      counts: periods.map(
        ({ from, to, kind }) =>
          own.filter(
            (site) =>
              site.startYear >= (from ?? 0) &&
              site.startYear <= to &&
              !(kind === 'decade' && isCenturyOnly(site)),
          ).length,
      ),
    }))
    .sort((a, b) => b.total - a.total || a.country.localeCompare(b.country))
    .slice(0, limit)
  return { periods, rows, most: Math.max(0, ...rows.flatMap((row) => row.counts)) }
}

export interface CountryStatuses {
  country: string
  total: number
  /** In the contract's order, zeros included. */
  counts: { status: ApprovalStatus; count: number }[]
}

/** How the sites of the busiest countries divide by approval status. */
export function countryStatuses(sites: readonly Site[], limit = 10): CountryStatuses[] {
  return [...groupBy(sites, (site) => site.country)]
    .map(([country, own]) => {
      const counts = tally(own.map((site) => site.approvalStatus))
      return {
        country,
        total: own.length,
        counts: APPROVAL_STATUSES.map((status) => ({ status, count: counts.get(status) ?? 0 })),
      }
    })
    .sort((a, b) => b.total - a.total || a.country.localeCompare(b.country))
    .slice(0, limit)
}

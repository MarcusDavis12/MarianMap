import { describe, expect, it } from 'vitest'
import type { ApparitionProperties } from '../api/types'
import {
  bursts,
  busiestPair,
  countryDecades,
  countryPeriods,
  countryStatuses,
  decades,
  feastDays,
  isCenturyOnly,
  outcomes,
} from './insights'

const site = (startYear: number, country = 'Italy', rest: Partial<ApparitionProperties> = {}) =>
  ({
    startYear,
    endYear: null,
    country,
    countryCode: country.slice(0, 2).toUpperCase(),
    approvalStatus: 'no_decision',
    ...rest,
  }) as ApparitionProperties
const times = (count: number, make: () => ApparitionProperties) => Array.from({ length: count }, make)
const centuryOnly = (start: number) => site(start, 'Italy', { endYear: start + 99 })

describe('isCenturyOnly', () => {
  it('tells an undated site from a long-lasting one', () => {
    expect(isCenturyOnly(centuryOnly(1200))).toBe(true)
    expect(isCenturyOnly({ startYear: 1664, endYear: 1718 })).toBe(false)
    expect(isCenturyOnly({ startYear: 1858, endYear: null })).toBe(false)
  })
})

describe('feastDays', () => {
  it('compares feasts with an even spread, using only exact dates', () => {
    const on = (startMonth: number, startDay: number | null) =>
      site(1900, 'Italy', { startMonth, startDay })
    const result = feastDays([on(8, 15), on(8, 15), on(3, 4), on(2, 29), on(8, null), site(1900)])

    expect(result.dated).toBe(4)
    expect(result.days).toHaveLength(366)
    expect(result.days[59]).toEqual({ month: 2, day: 29, count: 1, feast: null })
    expect(result.feasts[0]).toMatchObject({ name: 'Assumption', count: 2, ratio: 365.25 / 2 })
    expect(result.onFeasts).toBe(2)
    expect(result.ratio).toBeCloseTo(365.25 / 2 / 13)
  })
})

describe('bursts', () => {
  it('ranks countries and years, leaving out undated sites', () => {
    const sites = [
      ...times(6, () => site(1954)),
      ...times(5, () => site(1933, 'Belgium')),
      ...times(4, () => site(1954, 'France')),
      ...times(9, () => centuryOnly(1200)),
    ]
    expect(bursts(sites)).toEqual([
      { country: 'Italy', countryCode: 'IT', year: 1954, count: 6, yearTotal: 10 },
      { country: 'Belgium', countryCode: 'BE', year: 1933, count: 5, yearTotal: 5 },
    ])
  })
})

describe('decades', () => {
  it('fills gaps, and skips earlier and undated sites', () => {
    const series = decades([site(1799), centuryOnly(1800), site(1805), site(1829), site(1821)])
    expect(series).toEqual([
      { start: 1800, count: 1 },
      { start: 1810, count: 0 },
      { start: 1820, count: 2 },
    ])
    expect(busiestPair(series)).toEqual({ start: 1810, count: 2 })
  })

  it('finds the peak decade of each country on shared decades', () => {
    const [france, italy] = countryDecades([
      ...times(6, () => site(1871, 'France')),
      ...times(2, () => site(1872)),
      ...times(3, () => site(1893)),
    ])
    expect(france).toMatchObject({ country: 'France', total: 6, peak: { start: 1870, count: 6 } })
    expect(italy).toMatchObject({ country: 'Italy', total: 5, peak: { start: 1890, count: 3 } })
    expect(france.decades).toHaveLength(italy.decades.length)
  })
})

describe('outcomes', () => {
  it('counts only the three approvals as approved', () => {
    const sites = (['vatican', 'bishop', 'faith_expression', 'coptic', 'negative'] as const).map(
      (approvalStatus) => site(1900, 'Italy', { approvalStatus }),
    )
    expect(outcomes([...sites, site(1900)])).toEqual({
      total: 6,
      approved: 3,
      negative: 1,
      undecided: 1,
    })
  })
})

describe('countryPeriods', () => {
  it('uses centuries, then decades, and keeps undated sites out of decades', () => {
    const { periods, rows, most } = countryPeriods([
      site(1850),
      centuryOnly(1800),
      centuryOnly(1900),
      site(1905),
      site(1912, 'France'),
    ])
    expect(periods.map((p) => p.label)).toEqual(['1800–1899', '1900s', '1910s'])
    expect(rows.map((row) => [row.country, row.total, row.counts])).toEqual([
      ['Italy', 4, [2, 1, 0]],
      ['France', 1, [0, 0, 1]],
    ])
    expect(most).toBe(2)
  })
})

it('splits each country by status', () => {
  const [italy] = countryStatuses([site(1900), site(1901, 'Italy', { approvalStatus: 'vatican' })])
  expect(italy.counts).toHaveLength(7)
  expect(italy.counts[0]).toEqual({ status: 'vatican', count: 1 })
})

it('copes with no sites', () => {
  expect(feastDays([])).toMatchObject({ dated: 0, onFeasts: 0, ratio: 0 })
  expect(bursts([])).toEqual([])
  expect(decades([])).toEqual([])
  expect(busiestPair([])).toBeNull()
  expect(countryDecades([])).toEqual([])
  expect(outcomes([])).toEqual({ total: 0, approved: 0, negative: 0, undecided: 0 })
  expect(countryPeriods([])).toMatchObject({ rows: [], most: 0 })
  expect(countryStatuses([])).toEqual([])
})

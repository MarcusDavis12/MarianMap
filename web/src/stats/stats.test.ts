import { describe, expect, it } from 'vitest'
import type { ApparitionFeature } from '../api/types'
import { axisTicks, computeStats, formatShare } from './stats'

const site = (startYear: number, country: string, approvalStatus = 'no_decision') =>
  ({ properties: { startYear, country, approvalStatus } }) as ApparitionFeature

describe('computeStats', () => {
  it('counts centuries by their hundreds and keeps empty ones', () => {
    const { centuries } = computeStats([site(1200, 'Italy'), site(1299, 'Italy'), site(1400, 'Spain')])
    expect(centuries).toEqual([
      { start: 1200, count: 2 },
      { start: 1300, count: 0 },
      { start: 1400, count: 1 },
    ])
  })

  it('ranks countries and lists every status', () => {
    const { countries, statuses } = computeStats([
      site(1900, 'Spain'),
      site(1900, 'France', 'vatican'),
      site(1900, 'Italy'),
      site(1900, 'Italy'),
    ])
    expect(countries.map((c) => c.country)).toEqual(['Italy', 'France', 'Spain'])
    expect(statuses).toHaveLength(7)
    expect(statuses[0]).toMatchObject({ status: 'vatican', count: 1 })
  })

  it('handles no sites', () => {
    expect(computeStats([])).toMatchObject({ total: 0, centuries: [], countries: [] })
  })
})

describe('axis and share formatting', () => {
  it('uses round steps that reach the maximum', () => {
    expect(axisTicks(766)).toEqual([0, 200, 400, 600, 800])
    expect(axisTicks(1)).toEqual([0, 1])
    expect(axisTicks(7)).toEqual([0, 2, 4, 6, 8])
  })

  it('never rounds a real count down to 0%', () => {
    expect(formatShare(7, 1541)).toBe('<1%')
    expect(formatShare(0, 1541)).toBe('0%')
    expect(formatShare(446, 1541)).toBe('29%')
  })
})

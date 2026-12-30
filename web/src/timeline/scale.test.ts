import { describe, expect, it } from 'vitest'
import { countByPeriod, periodEdges, yearToPosition } from './scale'

const edges = periodEdges(2026)

describe('timeline scale', () => {
  it('uses shorter periods towards the present', () => {
    expect(edges.slice(0, 3)).toEqual([0, 100, 200])
    expect(edges).toEqual(expect.arrayContaining([1500, 1525, 1900, 1910]))
    expect(edges.at(-1)).toBe(2030)
    expect(periodEdges(2030).at(-1)).toBe(2040)
  })

  it('places years between the edges of their period', () => {
    expect(yearToPosition(150, edges)).toBe(1.5)
    expect(yearToPosition(1525, edges)).toBe(16)
    expect(yearToPosition(-5, edges)).toBe(0)
    expect(yearToPosition(3000, edges)).toBe(edges.length - 1)
  })

  it('counts every year in exactly one period', () => {
    const counts = countByPeriod([40, 99, 100, 1899, 1900, 2026], edges)
    expect(counts.reduce((a, b) => a + b)).toBe(6)
    expect([counts[0], counts[1], counts.at(-1)]).toEqual([2, 1, 1])
  })
})

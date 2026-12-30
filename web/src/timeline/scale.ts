/**
 * The timeline's scale. Most recorded apparitions are recent, so an even
 * scale would squeeze them into a sliver: periods get shorter towards the
 * present, and each takes the same width.
 */

function range(from: number, to: number, step: number): number[] {
  return Array.from({ length: Math.ceil((to - from) / step) }, (_, i) => from + i * step)
}

/**
 * First year of each period, plus the year after the last one: centuries to
 * 1500, quarter centuries to 1900, then decades up to the one holding
 * `lastYear`. Positions on the scale are indexes into this list.
 */
export function periodEdges(lastYear: number): number[] {
  const end = Math.max(1910, (Math.floor(lastYear / 10) + 1) * 10)
  return [...range(0, 1500, 100), ...range(1500, 1900, 25), ...range(1900, end, 10), end]
}

/** Position of the start of `year`; fractional inside a period. */
export function yearToPosition(year: number, edges: readonly number[]): number {
  const last = edges.length - 1
  if (year <= edges[0]) return 0
  if (year >= edges[last]) return last
  const next = edges.findIndex((edge) => edge > year)
  const start = edges[next - 1]
  return next - 1 + (year - start) / (edges[next] - start)
}

/** How many of `years` fall in each period. */
export function countByPeriod(years: readonly number[], edges: readonly number[]): number[] {
  const counts = new Array<number>(edges.length - 1).fill(0)
  for (const year of years) {
    const index = Math.min(Math.floor(yearToPosition(year, edges)), counts.length - 1)
    counts[index] += 1
  }
  return counts
}

/** The heights the phone sheet rests at, lowest first. */
export const SHEET_STOPS = ['peek', 'half', 'full'] as const
export type SheetStop = (typeof SHEET_STOPS)[number]

/** Share of the map the sheet covers when it opens; the map keeps sites above it. */
export const SHEET_HALF = 0.55

/** In CSS, as a share of the map's height. Peek fits the buttons and the title. */
export const SHEET_HEIGHT: Record<SheetStop, string> = {
  peek: 'min(9rem, 40%)',
  half: `${Math.round(SHEET_HALF * 100)}%`,
  full: 'calc(100% - 0.5rem)',
}

/** The stop `by` places up or down from this one, ending at the last. */
export function stepStop(stop: SheetStop, by: 1 | -1): SheetStop {
  return SHEET_STOPS[SHEET_STOPS.indexOf(stop) + by] ?? stop
}

/** How far ahead a flick carries the sheet, in milliseconds of its speed. */
const FLICK_MS = 150

/**
 * Where a dragged sheet comes to rest: the stop nearest to where it was
 * heading. Heights are in pixels; `speed` is pixels per millisecond, up
 * being positive.
 */
export function settle(height: number, speed: number, mapHeight: number): SheetStop {
  const heading = height + speed * FLICK_MS
  // The same heights as SHEET_HEIGHT.
  const heights: Record<SheetStop, number> = {
    peek: Math.min(144, mapHeight * 0.4),
    half: mapHeight * SHEET_HALF,
    full: mapHeight - 8,
  }
  const distance = (stop: SheetStop) => Math.abs(heights[stop] - heading)
  return SHEET_STOPS.reduce((best, stop) => (distance(stop) < distance(best) ? stop : best))
}

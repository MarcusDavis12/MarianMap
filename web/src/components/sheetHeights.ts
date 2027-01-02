/** The heights the phone sheet rests at, lowest first. */
export const SHEET_STOPS = ['peek', 'half', 'full'] as const
export type SheetStop = (typeof SHEET_STOPS)[number]

/** Share of the map the sheet covers when it opens; the map keeps sites above it. */
export const SHEET_HALF = 0.55

/** In CSS, as a share of the map's height. Peek fits the buttons and the title. */
export const SHEET_HEIGHT: Record<SheetStop, string> = {
  peek: 'min(9rem, 40%)',
  half: `${SHEET_HALF * 100}%`,
  full: 'calc(100% - 0.5rem)',
}

/** The stop `by` places up or down from this one, ending at the last. */
export function stepStop(stop: SheetStop, by: 1 | -1): SheetStop {
  return SHEET_STOPS[SHEET_STOPS.indexOf(stop) + by] ?? stop
}

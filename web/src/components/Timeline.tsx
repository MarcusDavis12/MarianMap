import { useMemo, type KeyboardEvent } from 'react'
import type { ApparitionFeature } from '../api/types'
import { countByPeriod, periodEdges, yearToPosition } from '../timeline/scale'
import { usePlayback, type YearRange } from '../timeline/usePlayback'
import './Timeline.css'

/** How long playback rests on each period. */
const STEP_MS = 450
/** Ends the scale until the dataset's own last year is known. */
const DEFAULT_LAST_YEAR = new Date().getFullYear()
/** Years marked under the bars; the minor ones are dropped on narrow screens. */
const TICKS = [500, 1000, 1500, 1600, 1700, 1800, 1900, 1950, 2000]
const MINOR_TICKS = new Set([1600, 1800, 1950])

interface TimelineProps {
  /** Every site matching the other filters, whatever its year. */
  features: ApparitionFeature[]
  /** Last year in the dataset; undefined until it is known. */
  lastYear: number | undefined
  range: YearRange
  onChange: (range: YearRange) => void
}

function describe({ from, to }: YearRange): string {
  if (from === null && to === null) return 'All years'
  if (from === null) return `Up to ${to}`
  if (to === null) return `From ${from}`
  return from === to ? String(from) : `${from}–${to}`
}

/** Histogram of sites over time with a two-ended year slider and playback. */
export function Timeline({
  features,
  lastYear = DEFAULT_LAST_YEAR,
  range,
  onChange,
}: TimelineProps) {
  const edges = useMemo(() => periodEdges(lastYear), [lastYear])
  const counts = useMemo(
    () =>
      countByPeriod(
        features.map((feature) => feature.properties.startYear),
        edges,
      ),
    [features, edges],
  )
  const { playing, canPlay, toggle } = usePlayback({
    range,
    edges,
    counts,
    onChange,
    stepMs: STEP_MS,
  })

  const last = edges.length - 1
  const start = range.from === null ? 0 : yearToPosition(range.from, edges)
  const end = Math.max(start, range.to === null ? last : yearToPosition(range.to + 1, edges))
  const highest = Math.max(1, ...counts)
  const percent = (position: number) => `${(position / last) * 100}%`

  // Handles rest on period boundaries, always at least one period apart.
  function moveStart(position: number) {
    const edge = Math.max(0, Math.min(position, Math.ceil(end) - 1))
    onChange({ from: edge === 0 ? null : edges[edge], to: range.to })
  }
  function moveEnd(position: number) {
    const edge = Math.min(last, Math.max(position, Math.floor(start) + 1))
    onChange({ from: range.from, to: edge === last ? null : edges[edge] - 1 })
  }

  function handleKeys(position: number, move: (position: number) => void) {
    return (event: KeyboardEvent) => {
      const targets: Record<string, number> = {
        ArrowLeft: Math.ceil(position) - 1,
        ArrowDown: Math.ceil(position) - 1,
        ArrowRight: Math.floor(position) + 1,
        ArrowUp: Math.floor(position) + 1,
        PageDown: Math.ceil(position) - 5,
        PageUp: Math.floor(position) + 5,
        Home: 0,
        End: last,
      }
      if (!(event.key in targets)) return
      event.preventDefault()
      move(targets[event.key])
    }
  }

  const bars = counts.map((count, index) => (
    <span key={edges[index]} style={{ height: `${(count / highest) * 100}%` }} />
  ))

  return (
    <section className="timeline" aria-label="Timeline">
      <button
        type="button"
        className="timeline__play"
        disabled={!canPlay}
        aria-label={playing ? 'Pause timeline' : 'Play timeline'}
        onClick={toggle}
      >
        <svg viewBox="0 0 16 16" aria-hidden="true">
          <path d={playing ? 'M4 3h3v10H4zM9 3h3v10H9z' : 'M5 2.5v11l8.5-5.5z'} />
        </svg>
      </button>
      <p className="timeline__range">{describe(range)}</p>

      <div className="timeline__plot">
        <div className="timeline__bars" aria-hidden="true">
          {bars}
        </div>
        <div
          className="timeline__bars timeline__bars--chosen"
          style={{ clipPath: `inset(0 ${percent(last - end)} 0 ${percent(start)})` }}
          aria-hidden="true"
        >
          {bars}
        </div>
        <div className="timeline__track" aria-hidden="true">
          <span style={{ left: percent(start), right: percent(last - end) }} />
        </div>
        <input
          type="range"
          aria-label="Start of timeline"
          aria-valuetext={range.from === null ? 'Earliest' : String(range.from)}
          min={0}
          max={last}
          step="any"
          value={start}
          onChange={(event) => moveStart(Math.round(event.target.valueAsNumber))}
          onKeyDown={handleKeys(start, moveStart)}
        />
        <input
          type="range"
          aria-label="End of timeline"
          aria-valuetext={range.to === null ? 'Latest' : String(range.to)}
          min={0}
          max={last}
          step="any"
          value={end}
          onChange={(event) => moveEnd(Math.round(event.target.valueAsNumber))}
          onKeyDown={handleKeys(end, moveEnd)}
        />
        <div className="timeline__ticks" aria-hidden="true">
          {TICKS.map((year) => (
            <span
              key={year}
              data-minor={MINOR_TICKS.has(year)}
              style={{ left: percent(yearToPosition(year, edges)) }}
            >
              {year}
            </span>
          ))}
        </div>
      </div>
    </section>
  )
}

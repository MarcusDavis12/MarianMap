import { useEffect, useRef, useState } from 'react'
import { yearToPosition } from './scale'

export interface YearRange {
  from: number | null
  to: number | null
}

interface Playback extends YearRange {
  /** The end the user had chosen, restored when playback gets there. */
  target: number | null
  running: boolean
}

interface PlaybackOptions {
  range: YearRange
  edges: readonly number[]
  /** Sites per period, used to skip the empty periods before the first one. */
  counts: readonly number[]
  onChange: (range: YearRange) => void
  stepMs: number
}

/**
 * Plays the chosen range by moving its end forward one period at a time, so
 * sites build up on the map. If the range is changed from outside, playback
 * is dropped and the new range stands.
 */
export function usePlayback({ range, edges, counts, onChange, stepMs }: PlaybackOptions) {
  const [stored, setStored] = useState<Playback | null>(null)
  const playback =
    stored && stored.from === range.from && stored.to === range.to ? stored : null

  const start = range.from === null ? 0 : Math.floor(yearToPosition(range.from, edges))
  const endOf = (to: number | null) =>
    to === null ? edges.length - 1 : yearToPosition(to + 1, edges)
  const firstUsed = counts.findIndex((count, index) => index >= start && count > 0)
  const canPlay = playback !== null || (firstUsed >= 0 && firstUsed + 1 < endOf(range.to))

  function moveTo(position: number, target: number | null) {
    const to = edges[position] - 1
    setStored({ from: range.from, to, target, running: true })
    onChange({ from: range.from, to })
  }

  function toggle() {
    if (playback) setStored({ ...playback, running: !playback.running })
    else if (canPlay) moveTo(firstUsed + 1, range.to)
  }

  function advance() {
    if (!playback) return
    const next = Math.floor(endOf(playback.to)) + 1
    if (next >= endOf(playback.target)) {
      setStored(null)
      onChange({ from: playback.from, to: playback.target })
    } else {
      moveTo(next, playback.target)
    }
  }

  // The timer restarts only when playback itself moves, so that unrelated
  // renders cannot slow it down; the ref gives it the latest `advance`.
  const latestAdvance = useRef(advance)
  useEffect(() => {
    latestAdvance.current = advance
  })
  useEffect(() => {
    if (!playback?.running) return
    const timer = setTimeout(() => latestAdvance.current(), stepMs)
    return () => clearTimeout(timer)
  }, [playback, stepMs])

  return { playing: playback?.running ?? false, canPlay, toggle }
}

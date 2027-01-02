import { useState, type CSSProperties, type KeyboardEvent, type ReactNode } from 'react'
import { axisTicks } from '../../stats/stats'
import { number } from './format'

export interface Column {
  key: number
  count: number
  /** Written under the column; `minor` ones are dropped on narrow screens. */
  tick?: string
  minor?: boolean
  /** Dimmed beside the columns the chart is about. */
  quiet?: boolean
}

interface ColumnChartProps<T extends Column> {
  columns: T[]
  /** Accessible name; how to read the chart is added to it. */
  label: string
  /** What one column says, shown above the chart. */
  describe: (column: T) => ReactNode
  /** The column read out until another is pointed at. */
  initial: T
  heading?: ReactNode
  /** Columns touch, for charts with hundreds of them. */
  dense?: boolean
}

/** Columns over time. Pointing at one, or the arrow keys, reads it out. */
export function ColumnChart<T extends Column>({
  columns,
  label,
  describe,
  initial,
  heading,
  dense = false,
}: ColumnChartProps<T>) {
  const [activeKey, setActiveKey] = useState<number | null>(null)
  const active = columns.find((column) => column.key === activeKey)
  const read = active ?? initial

  const ticks = axisTicks(Math.max(...columns.map((column) => column.count)))
  const top = ticks[ticks.length - 1]

  function handleKeyDown(event: KeyboardEvent) {
    const step = { ArrowLeft: -1, ArrowRight: 1 }[event.key]
    if (!step) return
    event.preventDefault()
    // In a dense chart most columns are empty or alike, so stop at marked ones.
    const stops = dense ? columns.filter((column) => !column.quiet) : columns
    const next = stops[stops.findIndex((column) => column.key === read.key) + step]
    if (next) setActiveKey(next.key)
  }

  return (
    <>
      <div className="stats__chart-head">
        {heading}
        <p aria-live="polite">{describe(read)}</p>
      </div>
      <div
        className="column-chart"
        data-dense={dense}
        role="group"
        aria-label={`${label}. Use the left and right arrow keys to read each one.`}
        tabIndex={0}
        onKeyDown={handleKeyDown}
        onBlur={() => setActiveKey(null)}
        onPointerLeave={() => setActiveKey(null)}
      >
        {ticks.map((tick) => (
          <span
            key={tick}
            className="column-chart__tick"
            style={{ '--at': tick / top } as CSSProperties}
            aria-hidden="true"
          >
            {number(tick)}
          </span>
        ))}
        <div className="column-chart__columns" aria-hidden="true">
          {columns.map(({ key, count, tick, minor, quiet }) => (
            <div
              key={key}
              className="column-chart__column"
              data-active={key === active?.key}
              data-quiet={quiet}
              onPointerEnter={() => setActiveKey(key)}
              onPointerDown={() => setActiveKey(key)}
            >
              <span style={{ height: `${(count / top) * 100}%` }} data-empty={count === 0} />
              {tick && <small data-major={!minor}>{tick}</small>}
            </div>
          ))}
        </div>
      </div>
    </>
  )
}

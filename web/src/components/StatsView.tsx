import { useId, useMemo, useState, type CSSProperties, type KeyboardEvent, type ReactNode } from 'react'
import { STATUS_META } from '../api/status'
import type { ApparitionFeature } from '../api/types'
import { axisTicks, computeStats, formatShare, type CenturyCount } from '../stats/stats'
import './StatsView.css'

/** Countries listed before "Show all". */
const TOP_COUNTRIES = 10

const number = (value: number) => value.toLocaleString('en')
const centuryName = (start: number) => `${start}–${start + 99}`

interface StatsViewProps {
  /** The sites matching every filter, as shown on the map. */
  features: ApparitionFeature[]
}

/** Counts of the matching sites by century, approval status and country. */
export function StatsView({ features }: StatsViewProps) {
  const headingId = useId()
  const stats = useMemo(() => computeStats(features), [features])
  const [allCountries, setAllCountries] = useState(false)

  const { total, centuries, statuses, countries } = stats
  const busiest = centuries.reduce<CenturyCount | null>(
    (best, century) => (best === null || century.count > best.count ? century : best),
    null,
  )

  return (
    <section className="stats" aria-labelledby={headingId}>
      <div className="stats__inner">
        <h2 id={headingId}>Statistics</h2>
        <p className="stats__intro">
          Counts of the sites that match your filters and the timeline below.
        </p>

        {busiest === null ? (
          <p>No sites to count. Try widening the filters or the years.</p>
        ) : (
          <>
            <dl className="stats__figures">
              <div>
                <dt>{total === 1 ? 'Apparition' : 'Apparitions'}</dt>
                <dd>{number(total)}</dd>
              </div>
              <div>
                <dt>{countries.length === 1 ? 'Country' : 'Countries'}</dt>
                <dd>{number(countries.length)}</dd>
              </div>
              <div>
                <dt>Busiest century</dt>
                <dd>{centuryName(busiest.start)}</dd>
              </div>
            </dl>

            <CenturyChart centuries={centuries} busiest={busiest} total={total} />

            <div className="stats__pair">
              <BarTable
                title="By approval status"
                nameHeading="Status"
                total={total}
                rows={statuses.map(({ status, label, count }) => ({
                  key: status,
                  count,
                  name: (
                    <>
                      <span
                        className="swatch"
                        style={{ backgroundColor: STATUS_META[status].color }}
                        aria-hidden="true"
                      />
                      {label}
                    </>
                  ),
                }))}
              />
              <BarTable
                title="By country"
                nameHeading="Country"
                total={total}
                rows={(allCountries ? countries : countries.slice(0, TOP_COUNTRIES)).map(
                  ({ country, count }) => ({ key: country, name: country, count }),
                )}
              >
                {countries.length > TOP_COUNTRIES && (
                  <button
                    type="button"
                    className="link-button"
                    onClick={() => setAllCountries((all) => !all)}
                  >
                    {allCountries
                      ? `Show only the top ${TOP_COUNTRIES}`
                      : `Show all ${countries.length} countries`}
                  </button>
                )}
              </BarTable>
            </div>
          </>
        )}
      </div>
    </section>
  )
}

interface CenturyChartProps {
  centuries: CenturyCount[]
  busiest: CenturyCount
  total: number
}

/** Columns per century. Pointing at one, or the arrow keys, reads it out. */
function CenturyChart({ centuries, busiest, total }: CenturyChartProps) {
  const headingId = useId()
  const [activeStart, setActiveStart] = useState<number | null>(null)
  const active = centuries.find((century) => century.start === activeStart)
  const read = active ?? busiest

  const ticks = axisTicks(busiest.count)
  const top = ticks[ticks.length - 1]

  function handleKeyDown(event: KeyboardEvent) {
    const step = { ArrowLeft: -1, ArrowRight: 1 }[event.key]
    if (!step) return
    event.preventDefault()
    const next = centuries[centuries.indexOf(read) + step]
    if (next) setActiveStart(next.start)
  }

  return (
    <section className="stats__block" aria-labelledby={headingId}>
      <div className="stats__chart-head">
        <h3 id={headingId}>By century</h3>
        <p aria-live="polite">
          <strong>{number(read.count)}</strong> in {centuryName(read.start)} (
          {formatShare(read.count, total)})
        </p>
      </div>
      <div
        className="century-chart"
        role="group"
        aria-label="Apparitions by century. Use the left and right arrow keys to read each one."
        tabIndex={0}
        onKeyDown={handleKeyDown}
        onBlur={() => setActiveStart(null)}
        onPointerLeave={() => setActiveStart(null)}
      >
        {ticks.map((tick) => (
          <span
            key={tick}
            className="century-chart__tick"
            style={{ '--at': tick / top } as CSSProperties}
            aria-hidden="true"
          >
            {number(tick)}
          </span>
        ))}
        <div className="century-chart__columns" aria-hidden="true">
          {centuries.map(({ start, count }) => (
            <div
              key={start}
              className="century-chart__column"
              data-active={start === active?.start}
              onPointerEnter={() => setActiveStart(start)}
              onPointerDown={() => setActiveStart(start)}
            >
              <span style={{ height: `${(count / top) * 100}%` }} data-empty={count === 0} />
              <small data-major={centuries.length <= 7 || start % 500 === 0}>{start}</small>
            </div>
          ))}
        </div>
      </div>
      <details className="stats__table">
        <summary>Show as a table</summary>
        <table>
          <thead>
            <tr>
              <th scope="col">Years</th>
              <th scope="col">Apparitions</th>
              <th scope="col">Share</th>
            </tr>
          </thead>
          <tbody>
            {centuries.map(({ start, count }) => (
              <tr key={start}>
                <th scope="row">{centuryName(start)}</th>
                <td>{number(count)}</td>
                <td>{formatShare(count, total)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </details>
    </section>
  )
}

interface BarTableProps {
  title: string
  nameHeading: string
  rows: { key: string; name: ReactNode; count: number }[]
  total: number
  children?: ReactNode
}

/** A table whose rows carry a bar, so the chart is also its own table view. */
function BarTable({ title, nameHeading, rows, total, children }: BarTableProps) {
  const headingId = useId()
  const most = Math.max(1, ...rows.map((row) => row.count))
  return (
    <section className="stats__block">
      <h3 id={headingId}>{title}</h3>
      <table className="bar-table" aria-labelledby={headingId}>
        <thead className="visually-hidden">
          <tr>
            <th scope="col">{nameHeading}</th>
            <th scope="col">Apparitions</th>
            <th scope="col">Share</th>
          </tr>
        </thead>
        <tbody>
          {rows.map(({ key, name, count }) => (
            <tr key={key}>
              <th scope="row">
                <span className="bar-table__name">{name}</span>
                <span
                  className="bar-table__bar"
                  style={{ width: `${(count / most) * 100}%` }}
                  data-empty={count === 0}
                  aria-hidden="true"
                />
              </th>
              <td>{number(count)}</td>
              <td>{formatShare(count, total)}</td>
            </tr>
          ))}
        </tbody>
      </table>
      {children}
    </section>
  )
}

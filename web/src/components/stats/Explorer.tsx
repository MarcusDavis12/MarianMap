import { useId, useMemo, useState } from 'react'
import type { ApparitionProperties } from '../../api/types'
import type { Filters } from '../../filters/filters'
import { countryPeriods, countryStatuses, type Period } from '../../stats/insights'
import { computeStats, formatShare } from '../../stats/stats'
import { BarTable } from './BarTable'
import { ColumnChart } from './ColumnChart'
import { CountryGrid } from './CountryGrid'
import { CountryStatusChart } from './CountryStatusChart'
import { DataTable } from './DataTable'
import { number } from './format'

/** Countries listed before "Show all". */
const TOP_COUNTRIES = 10

const centuryName = (start: number) => `${start}–${start + 99}`

interface ExplorerProps {
  /** The sites matching every filter, as shown on the map. */
  sites: ApparitionProperties[]
  filters: Filters
  onExplore: (filters: Filters) => void
}

/** Counts of the matching sites by century, status, country and period. */
export function Explorer({ sites, filters, onExplore }: ExplorerProps) {
  const headingId = useId()
  const stats = useMemo(() => computeStats(sites.map((properties) => ({ properties }))), [sites])
  const grid = useMemo(() => countryPeriods(sites), [sites])
  const byStatus = useMemo(() => countryStatuses(sites), [sites])
  const [allCountries, setAllCountries] = useState(false)
  const { total, centuries, statuses, countries } = stats

  // Keeps the other filters, and stays inside any years already chosen.
  function openCell(countryCode: string, { from, to }: Period) {
    onExplore({
      ...filters,
      countries: [countryCode],
      from: from === null ? filters.from : Math.max(from, filters.from ?? from),
      to: Math.min(to, filters.to ?? to),
    })
  }

  const columns = centuries.map(({ start, count }) => ({
    key: start,
    count,
    tick: String(start),
    minor: centuries.length > 7 && start % 500 !== 0,
  }))

  const busiest = columns.reduce(
    (best, column) => (column.count > best.count ? column : best),
    columns[0],
  )

  return (
    <section className="explorer" aria-labelledby={headingId}>
      <h3 id={headingId} tabIndex={-1}>
        Explore the numbers
      </h3>
      <p className="stats__intro">
        Counts of the sites that match your filters and the timeline below.
      </p>

      {total === 0 ? (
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
              <dd>{centuryName(busiest.key)}</dd>
            </div>
          </dl>

          <section className="stats__block">
            <ColumnChart
              columns={columns}
              label="Apparitions by century"
              heading={<h4>By century</h4>}
              initial={busiest}
              describe={({ key, count }) => (
                <>
                  <strong>{number(count)}</strong> in {centuryName(key)} ({formatShare(count, total)}
                  )
                </>
              )}
            />
            <DataTable
              headings={['Years', 'Apparitions', 'Share']}
              rows={centuries.map(({ start, count }) => [
                centuryName(start),
                number(count),
                formatShare(count, total),
              ])}
            />
          </section>

          <CountryGrid grid={grid} onSelect={openCell} />

          <div className="stats__pair">
            <BarTable
              title="By approval status"
              nameHeading="Status"
              rows={statuses.map(({ status, label, count }) => ({
                key: status,
                name: label,
                count,
                share: formatShare(count, total),
              }))}
            />
            <BarTable
              title="By country"
              nameHeading="Country"
              rows={(allCountries ? countries : countries.slice(0, TOP_COUNTRIES)).map(
                ({ country, count }) => ({
                  key: country,
                  name: country,
                  count,
                  share: formatShare(count, total),
                }),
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

          <CountryStatusChart countries={byStatus} />
        </>
      )}
    </section>
  )
}

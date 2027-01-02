import { useId } from 'react'
import { STATUS_META, statusFill } from '../../api/status'
import type { CountryStatuses } from '../../stats/insights'
import { formatShare } from '../../stats/stats'
import { DataTable } from './DataTable'
import { StatusKey } from './StatusKey'

/** One full-width bar per country, split by approval status. */
export function CountryStatusChart({ countries }: { countries: CountryStatuses[] }) {
  const headingId = useId()
  const used = countries[0].counts
    .map(({ status }) => status)
    .filter((status) =>
      countries.some(({ counts }) => counts.some((c) => c.status === status && c.count > 0)),
    )
  return (
    <section className="stats__block" aria-labelledby={headingId}>
      <h4 id={headingId}>Approval status within each country</h4>
      <p className="stats__note">
        The source gives no status for most reports before 1900, so “no decision” often means “not
        recorded”.
      </p>
      <StatusKey statuses={used.map((status) => ({ status }))} />
      <div className="status-bars" aria-hidden="true">
        {countries.map(({ country, total, counts }) => (
          <div key={country} className="status-bars__row">
            <span>{country}</span>
            <div>
              {counts.map(
                ({ status, count }) =>
                  count > 0 && (
                    <span
                      key={status}
                      style={{ flexGrow: count, background: statusFill(status) }}
                      title={`${STATUS_META[status].label}: ${count} (${formatShare(count, total)})`}
                    />
                  ),
              )}
            </div>
          </div>
        ))}
      </div>
      <DataTable
        headings={['Country', ...used.map((status) => STATUS_META[status].label)]}
        rows={countries.map(({ country, counts }) => [
          country,
          ...used.map((status) => counts.find((c) => c.status === status)!.count),
        ])}
      />
    </section>
  )
}

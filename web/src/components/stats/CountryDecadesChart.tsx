import type { CountryDecades } from '../../stats/insights'
import { DataTable } from './DataTable'
import { number } from './format'

/** One small chart per country, all on the same scale, with its peak marked. */
export function CountryDecadesChart({ countries }: { countries: CountryDecades[] }) {
  const most = Math.max(...countries.map(({ peak }) => peak.count))
  const decades = countries[0].decades
  return (
    <>
      <div className="multiples" aria-hidden="true">
        {countries.map(({ country, decades, peak }) => (
          <div key={country} className="multiples__row">
            <p>
              <strong>{country}</strong>
              {number(peak.count)} in the {peak.start}s
            </p>
            <div className="multiples__plot">
              {decades.map(({ start, count }) => (
                <span
                  key={start}
                  style={{ height: `${(count / most) * 100}%` }}
                  data-peak={start === peak.start}
                />
              ))}
            </div>
          </div>
        ))}
        <div className="multiples__row multiples__axis">
          <span />
          <div className="multiples__plot">
            {decades.map(({ start }) => (
              <small key={start}>{start % 50 === 0 && start}</small>
            ))}
          </div>
        </div>
      </div>
      <DataTable
        headings={['Decade', ...countries.map(({ country }) => country)]}
        rows={decades.map(({ start }, index) => [
          `${start}s`,
          ...countries.map((country) => country.decades[index].count),
        ])}
      />
    </>
  )
}

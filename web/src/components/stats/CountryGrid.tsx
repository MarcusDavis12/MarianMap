import { useId, type CSSProperties } from 'react'
import type { CountryPeriods, Period } from '../../stats/insights'
import { useColorScheme } from '../../theme'
import { number } from './format'

interface CountryGridProps {
  grid: CountryPeriods
  onSelect: (countryCode: string, period: Period) => void
}

/** Share of full colour above which a cell's text reads better in the contrast colour. */
const STRONG = { light: 0.7, dark: 0.6 } as const

/** Countries against periods, shaded by count. A cell opens its sites on the map. */
export function CountryGrid({ grid: { periods, rows, most }, onSelect }: CountryGridProps) {
  const headingId = useId()
  const strong = STRONG[useColorScheme()]
  // A square-root scale, so one huge cell does not flatten all the others.
  const shade = (count: number) => 0.1 + 0.9 * Math.sqrt(count / most)
  return (
    <section className="stats__block" aria-labelledby={headingId}>
      <div className="stats__chart-head">
        <h4 id={headingId}>Where and when</h4>
        <p className="country-grid__scale" aria-hidden="true">
          1 <span /> {number(most)} reports
        </p>
      </div>
      <p className="stats__note">
        Periods shorten to decades from 1900. Choose a cell to see its sites on the map.
      </p>
      <div className="stats__scroll">
        <table className="country-grid" aria-labelledby={headingId}>
          <thead>
            <tr>
              <th scope="col">Country</th>
              {periods.map(({ label, from, kind }) => (
                <th key={label} scope="col" data-kind={kind} title={label}>
                  <span aria-hidden="true">{from ?? '<1000'}</span>
                  <span className="visually-hidden">{label}</span>
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {rows.map(({ country, countryCode, counts }) => (
              <tr key={country}>
                <th scope="row">{country}</th>
                {counts.map((count, index) => {
                  const period = periods[index]
                  const style = { '--shade': `${shade(count) * 100}%` } as CSSProperties
                  return (
                    <td key={period.label} data-kind={period.kind}>
                      {count > 0 &&
                        (countryCode ? (
                          <button
                            type="button"
                            style={style}
                            data-strong={shade(count) > strong}
                            title={`${country}, ${period.label}: ${number(count)}`}
                            aria-label={`${country}, ${period.label}: ${number(count)}. See on the map`}
                            onClick={() => onSelect(countryCode, period)}
                          >
                            {count}
                          </button>
                        ) : (
                          <span style={style} data-strong={shade(count) > strong}>
                            {count}
                          </span>
                        ))}
                    </td>
                  )
                })}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </section>
  )
}

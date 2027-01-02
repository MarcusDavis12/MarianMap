import { useId, type ReactNode } from 'react'
import { number } from './format'

interface BarTableProps {
  title: string
  nameHeading: string
  shareHeading?: string
  rows: {
    key: string
    name: string
    count: number
    share: string
    /** Makes the name a button. */
    onSelect?: () => void
  }[]
  children?: ReactNode
}

/** A table whose rows carry a bar, so the chart is also its own table view. */
export function BarTable({
  title,
  nameHeading,
  shareHeading,
  rows,
  children,
}: BarTableProps) {
  const headingId = useId()
  const most = Math.max(1, ...rows.map((row) => row.count))
  return (
    <section className="stats__block">
      <h4 id={headingId}>{title}</h4>
      <table className="bar-table" aria-labelledby={headingId}>
        <thead className={shareHeading ? undefined : 'visually-hidden'}>
          <tr>
            <th scope="col">{nameHeading}</th>
            <th scope="col">Reports</th>
            <th scope="col">{shareHeading ?? 'Share'}</th>
          </tr>
        </thead>
        <tbody>
          {rows.map(({ key, name, count, share, onSelect }) => (
            <tr key={key}>
              <th scope="row">
                <span className="bar-table__name">
                  {onSelect ? (
                    <button type="button" className="link-button" onClick={onSelect}>
                      {name}
                      <span className="visually-hidden">: see on the map</span>
                    </button>
                  ) : (
                    name
                  )}
                </span>
                <span
                  className="bar-table__bar"
                  style={{ width: `${(count / most) * 100}%` }}
                  data-empty={count === 0}
                  aria-hidden="true"
                />
              </th>
              <td>{number(count)}</td>
              <td>{share}</td>
            </tr>
          ))}
        </tbody>
      </table>
      {children}
    </section>
  )
}

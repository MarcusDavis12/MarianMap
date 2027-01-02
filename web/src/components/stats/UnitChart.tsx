import { statusFill } from '../../api/status'
import type { StatusCount } from '../../stats/stats'
import { StatusKey } from './StatusKey'

const PER_ROW = 60
/** Each site is a square this wide in a cell of 1. */
const SIZE = 0.78

/** One square per site, coloured by approval status. The key has the numbers. */
export function UnitChart({ statuses }: { statuses: StatusCount[] }) {
  const used = statuses.filter(({ count }) => count > 0)
  const total = used.reduce((sum, { count }) => sum + count, 0)
  const starts = used.map((_, index) =>
    used.slice(0, index).reduce((sum, { count }) => sum + count, 0),
  )
  return (
    <>
      <svg
        className="unit-chart"
        viewBox={`0 0 ${PER_ROW} ${Math.ceil(total / PER_ROW)}`}
        aria-hidden="true"
      >
        {used.map(({ status, count }, index) => (
          <path
            key={status}
            style={{ fill: statusFill(status) }}
            d={Array.from({ length: count }, (_, i) => {
              const at = starts[index] + i
              return `M${at % PER_ROW} ${Math.floor(at / PER_ROW)}h${SIZE}v${SIZE}h-${SIZE}z`
            }).join('')}
          />
        ))}
      </svg>
      <StatusKey statuses={used} />
    </>
  )
}

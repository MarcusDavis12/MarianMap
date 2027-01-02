import { STATUS_META, statusFill } from '../../api/status'
import type { ApprovalStatus } from '../../api/types'
import { number } from './format'

interface StatusKeyProps {
  statuses: { status: ApprovalStatus; count?: number }[]
}

/** Names the status colours of a chart, with their counts when given. */
export function StatusKey({ statuses }: StatusKeyProps) {
  return (
    <ul className="status-key">
      {statuses.map(({ status, count }) => (
        <li key={status}>
          <span style={{ background: statusFill(status) }} aria-hidden="true" />
          {STATUS_META[status].label}
          {count !== undefined && <strong>{number(count)}</strong>}
        </li>
      ))}
    </ul>
  )
}

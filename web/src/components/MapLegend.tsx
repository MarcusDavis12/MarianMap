import { useState } from 'react'
import { STATUS_META } from '../api/status'
import { APPROVAL_STATUSES } from '../api/types'
import './MapLegend.css'

/** Matches the layout breakpoint in App.css. */
const NARROW_SCREEN = '(max-width: 48rem)'

/** Key for the point colours. Clusters are explained by their count label. */
export function MapLegend() {
  // Start collapsed on phones, where the map has little room to spare.
  const [initiallyOpen] = useState(() => !window.matchMedia?.(NARROW_SCREEN).matches)

  return (
    <details className="map-legend" open={initiallyOpen}>
      <summary>Approval status</summary>
      <ul>
        {APPROVAL_STATUSES.map((status) => (
          <li key={status}>
            <span
              className="swatch"
              style={{ backgroundColor: STATUS_META[status].color }}
              aria-hidden="true"
            />
            {STATUS_META[status].label}
          </li>
        ))}
        <li>
          <span className="swatch map-legend__approximate" aria-hidden="true" />
          Faded: approximate location
        </li>
      </ul>
    </details>
  )
}

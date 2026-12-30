import { STATUS_META } from '../api/status'
import { APPROVAL_STATUSES } from '../api/types'
import './MapLegend.css'

interface MapLegendProps {
  /**
   * Shows the key on wide screens too. Normally the sidebar's status filter
   * serves as the key there, so this one appears only on narrow screens.
   */
  always?: boolean
}

/** Key for the point colours. Clusters are explained by their count label. */
export function MapLegend({ always = false }: MapLegendProps) {
  return (
    <details className="map-legend" data-always={always}>
      <summary>Key</summary>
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
          <span className="swatch swatch--approximate" aria-hidden="true" />
          Faded: approximate location
        </li>
      </ul>
    </details>
  )
}

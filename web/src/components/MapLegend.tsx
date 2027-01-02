import { useState } from 'react'
import { STATUS_META, statusSwatch } from '../api/status'
import { APPROVAL_STATUSES } from '../api/types'
import { DENSITY_COLORS } from './mapLayers'
import './MapLegend.css'

const SCALE = DENSITY_COLORS.light
  .map((light, index) => `light-dark(${light}, ${DENSITY_COLORS.dark[index]})`)
  .join(', ')

interface MapLegendProps {
  /** Whether the map shows the density now, rather than rings and points. */
  density: boolean
}

/** Explains what the map shows now: the density, or the status colours. */
export function MapLegend({ density }: MapLegendProps) {
  // Room enough on a wide map; on a phone it would cover the sites.
  const [startsOpen] = useState(() => window.innerWidth > 768)
  return (
    <details className="map-legend" open={startsOpen}>
      <summary>Key</summary>
      {density ? (
        <>
          <p className="map-legend__scale">
            Fewer
            <span
              style={{ background: `linear-gradient(to right, transparent, ${SCALE})` }}
              aria-hidden="true"
            />
            more reports
          </p>
          <p>Zoom in to see approval status.</p>
        </>
      ) : (
        <ul>
          {APPROVAL_STATUSES.map((status) => (
            <li key={status}>
              <span
                className="swatch"
                style={{ backgroundColor: statusSwatch(status) }}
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
      )}
    </details>
  )
}

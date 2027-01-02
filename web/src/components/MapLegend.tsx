import { useState } from 'react'
import { STATUS_META, statusSwatch } from '../api/status'
import { APPROVAL_STATUSES } from '../api/types'
import { DENSITY_COLORS } from './mapLayers'
import './MapLegend.css'

const SCALE = DENSITY_COLORS.light
  .map((light, index) => `light-dark(${light}, ${DENSITY_COLORS.dark[index]})`)
  .join(', ')

interface MapLegendProps {
  /** Whether the density surface is drawn at far zooms. */
  density: boolean
  /**
   * Lists the statuses on wide screens too. Normally the sidebar's status
   * filter serves as their key there.
   */
  always?: boolean
}

/** Explains the density, the rings and the point colours. */
export function MapLegend({ density, always = false }: MapLegendProps) {
  // Room enough on a wide map; on a phone it would cover the sites.
  const [startsOpen] = useState(() => window.innerWidth > 768)
  return (
    <details className="map-legend" data-always={always} open={startsOpen}>
      <summary>Key</summary>
      {density && (
        <p className="map-legend__scale">
          Fewer
          <span
            style={{ background: `linear-gradient(to right, transparent, ${SCALE})` }}
            aria-hidden="true"
          />
          more reports
        </p>
      )}
      <p>
        {density ? 'Zoom in for rings, which' : 'Rings'} split each group of sites by approval status.
      </p>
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
    </details>
  )
}

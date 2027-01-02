import { STATUS_META, statusSwatch } from '../api/status'
import { APPROVAL_STATUSES } from '../api/types'
import './MapHoverCard.css'

export interface HoveredFeature {
  /** Pixels from the top left of the map. */
  x: number
  y: number
  properties: Record<string, unknown>
}

interface MapHoverCardProps extends HoveredFeature {
  mapWidth: number
}

/** Half the card's greatest width, to keep it inside the map. */
const HALF_WIDTH = 140
const FLIP_BELOW_PX = 230

/** What a ring or a point stands for. Pointer only: clicking gives the same facts. */
export function MapHoverCard({ x, y, properties, mapWidth }: MapHoverCardProps) {
  const isCluster = 'point_count' in properties
  const title = isCluster
    ? `${Number(properties.point_count).toLocaleString('en')} sites`
    : String(properties.title)
  return (
    <div
      className="hover-card"
      style={{ left: Math.max(HALF_WIDTH, Math.min(x, mapWidth - HALF_WIDTH)), top: y }}
      data-below={y < FLIP_BELOW_PX}
      aria-hidden="true"
    >
      <strong>{title}</strong>
      {isCluster ? (
        <ul>
          {APPROVAL_STATUSES.filter((status) => Number(properties[status]) > 0).map((status) => (
            <li key={status}>
              <span className="swatch" style={{ backgroundColor: statusSwatch(status) }} />
              {STATUS_META[status].label}
              <b>{Number(properties[status]).toLocaleString('en')}</b>
            </li>
          ))}
        </ul>
      ) : (
        <>
          {String(properties.place)}, {String(properties.country)} · {String(properties.startYear)}
        </>
      )}
    </div>
  )
}

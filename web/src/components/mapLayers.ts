import type { ExpressionSpecification } from 'maplibre-gl'
import type { LayerProps } from 'react-map-gl/maplibre'
import { FALLBACK_STATUS_COLOR, STATUS_META } from '../api/status'
import { APPROVAL_STATUSES } from '../api/types'

export const SOURCE_ID = 'apparitions'
export const CLUSTER_LAYER_ID = 'apparition-clusters'
export const POINT_LAYER_ID = 'apparition-points'

/**
 * `match` expression colouring each point by its approval status, generated
 * from STATUS_META so the map and legend cannot drift apart. MapLibre's tuple
 * type cannot describe a spread of label/value pairs, hence the cast.
 */
const statusColor = [
  'match',
  ['get', 'approvalStatus'],
  ...APPROVAL_STATUSES.flatMap((status) => [status, STATUS_META[status].color]),
  FALLBACK_STATUS_COLOR,
] as unknown as ExpressionSpecification

export const clusterLayer: LayerProps = {
  id: CLUSTER_LAYER_ID,
  type: 'circle',
  filter: ['has', 'point_count'],
  paint: {
    'circle-color': ['step', ['get', 'point_count'], '#8b5cf6', 10, '#6d28d9', 50, '#4c1d95'],
    'circle-radius': ['step', ['get', 'point_count'], 16, 10, 22, 50, 30],
    'circle-stroke-width': 2,
    'circle-stroke-color': '#ffffff',
    'circle-opacity': 0.9,
  },
}

export const clusterCountLayer: LayerProps = {
  id: 'apparition-cluster-count',
  type: 'symbol',
  filter: ['has', 'point_count'],
  layout: {
    'text-field': '{point_count_abbreviated}',
    'text-font': ['Noto Sans Bold'],
    'text-size': 13,
    'text-allow-overlap': true,
  },
  paint: { 'text-color': '#ffffff' },
}

export const pointLayer: LayerProps = {
  id: POINT_LAYER_ID,
  type: 'circle',
  filter: ['!', ['has', 'point_count']],
  paint: {
    'circle-color': statusColor,
    'circle-radius': 7,
    'circle-stroke-width': 2,
    'circle-stroke-color': '#ffffff',
  },
}

/** A ring drawn around the currently selected site. */
export function selectedPointLayer(slug: string | null): LayerProps {
  return {
    id: 'apparition-selected',
    type: 'circle',
    filter: ['all', ['!', ['has', 'point_count']], ['==', ['get', 'slug'], slug ?? '']],
    paint: {
      'circle-radius': 12,
      'circle-color': 'rgba(0, 0, 0, 0)',
      'circle-stroke-width': 3,
      'circle-stroke-color': '#14121a',
    },
  }
}

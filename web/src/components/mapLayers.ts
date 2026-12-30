import type { ExpressionSpecification } from 'maplibre-gl'
import type { LayerProps } from 'react-map-gl/maplibre'
import { FALLBACK_STATUS_COLOR, STATUS_META } from '../api/status'
import { APPROVAL_STATUSES } from '../api/types'

export const SOURCE_ID = 'apparitions'
/** Holds only the selected site, unclustered, so its ring always shows. */
export const SELECTED_SOURCE_ID = 'selected-apparition'
export const CLUSTER_LAYER_ID = 'apparition-clusters'
export const POINT_LAYER_ID = 'apparition-points'

/**
 * Both the map's zoom limit and the last zoom that clusters. Keeping them
 * equal means sites sharing a point never stack: they stay a cluster, which
 * opens a list of its sites.
 */
export const MAX_ZOOM = 14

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

/** Dark blue-grey for clusters and the selection halo; no status uses it. */
const INK = '#13243d'

/** At least twice the largest cluster radius, so clusters rarely overlap. */
export const CLUSTER_RADIUS = 58

/** Clusters are all one dark neutral: the other colours mean approval status. */
export const clusterLayer: LayerProps = {
  id: CLUSTER_LAYER_ID,
  type: 'circle',
  filter: ['has', 'point_count'],
  paint: {
    'circle-color': INK,
    'circle-radius': ['step', ['get', 'point_count'], 14, 10, 17, 50, 21, 250, 27],
    'circle-stroke-width': 2,
    'circle-stroke-color': '#ffffff',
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
    'circle-opacity': ['case', ['==', ['get', 'approximate'], true], 0.45, 1],
    'circle-stroke-width': 2,
    'circle-stroke-color': '#ffffff',
  },
}

/**
 * The selected site, drawn above everything else: a halo, then its own point.
 * The point is filled in so it cannot be mistaken for a cluster.
 */
export const selectedHaloLayer: LayerProps = {
  id: 'apparition-selected-halo',
  type: 'circle',
  paint: {
    'circle-radius': 13,
    'circle-color': '#ffffff',
    'circle-stroke-width': 3,
    'circle-stroke-color': INK,
  },
}

export const selectedPointLayer: LayerProps = {
  id: 'apparition-selected',
  type: 'circle',
  paint: { 'circle-radius': 8, 'circle-color': statusColor },
}

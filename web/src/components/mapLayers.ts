import type { ExpressionSpecification } from 'maplibre-gl'
import type { LayerProps } from 'react-map-gl/maplibre'
import { FALLBACK_STATUS_COLOR, STATUS_META } from '../api/status'
import { APPROVAL_STATUSES, type ApparitionFeature } from '../api/types'
import { ringImage } from '../map/rings'

export const SOURCE_ID = 'apparitions'
/** The same sites unclustered, for the density surface. */
export const DENSITY_SOURCE_ID = 'apparition-density'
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

/** Dark blue-grey for cluster counts and the selection halo; no status uses it. */
const INK = '#13243d'

/** At least twice the largest ring's radius, so rings rarely overlap. */
export const CLUSTER_RADIUS = 58

/** With fewer sites than this a density surface is only blobs, so rings show at every zoom. */
const MIN_DENSITY_SITES = 60

/**
 * The sites that make up the density surface; none when there are too few.
 * Sites placed only by country or region share that area's centre, which
 * would look like a hotspot, so they are left out.
 */
export function densitySites(features: ApparitionFeature[]): ApparitionFeature[] {
  const exact = features.filter((feature) => !feature.properties.approximate)
  return exact.length >= MIN_DENSITY_SITES ? exact : []
}

/** Zooms over which the density gives way to the rings. */
const RINGS_FROM = 2.6
const RINGS_FULL = 2.9
const DENSITY_GONE = 4.2

/** One gold hue, light to dark; no status and no sea colour is near it. */
export const DENSITY_COLORS = ['#d9a514', '#b5800a', '#8f5d05', '#673f04'] as const

/** Where reports are concentrated, for the far zooms. Takes unclustered, exact points. */
export const densityLayer: LayerProps = {
  id: 'apparition-density',
  type: 'heatmap',
  maxzoom: DENSITY_GONE,
  paint: {
    'heatmap-radius': ['interpolate', ['exponential', 1.6], ['zoom'], 0, 7, 3, 20, 6, 60],
    'heatmap-intensity': ['interpolate', ['linear'], ['zoom'], 0, 0.05, 3, 0.16, 6, 0.6],
    'heatmap-opacity': ['interpolate', ['linear'], ['zoom'], RINGS_FROM, 0.85, DENSITY_GONE, 0],
    // Steps bunch up at the low end: a lone report must show, while western
    // Europe, a hundred times denser, must not turn into one flat blob.
    'heatmap-color': [
      'interpolate',
      ['linear'],
      ['heatmap-density'],
      0,
      'rgba(217, 165, 20, 0)',
      0.02,
      'rgba(217, 165, 20, 0.45)',
      0.12,
      DENSITY_COLORS[0],
      0.35,
      DENSITY_COLORS[1],
      0.65,
      DENSITY_COLORS[2],
      1,
      DENSITY_COLORS[3],
    ],
  },
}

/**
 * Clusters as rings split by status. Over the density only their counts show,
 * which keeps every cluster there to be read and clicked.
 */
export function clusterLayer(overDensity: boolean): LayerProps {
  return {
    id: CLUSTER_LAYER_ID,
    type: 'symbol',
    filter: ['has', 'point_count'],
    layout: {
      'icon-image': ringImage,
      'icon-allow-overlap': true,
      'text-field': '{point_count_abbreviated}',
      'text-font': ['Noto Sans Bold'],
      'text-size': 13,
      'text-allow-overlap': true,
    },
    paint: {
      'text-color': INK,
      'text-halo-color': '#ffffff',
      'text-halo-width': 1.5,
      'icon-opacity': overDensity
        ? ['interpolate', ['linear'], ['zoom'], RINGS_FROM, 0, RINGS_FULL, 1]
        : 1,
    },
  }
}

export const pointLayer: LayerProps = {
  id: POINT_LAYER_ID,
  type: 'circle',
  filter: ['!', ['has', 'point_count']],
  paint: {
    'circle-color': statusColor,
    'circle-radius': ['interpolate', ['linear'], ['zoom'], 1, 4, 4, 7],
    'circle-opacity': ['case', ['==', ['get', 'approximate'], true], 0.45, 1],
    'circle-stroke-width': ['interpolate', ['linear'], ['zoom'], 1, 1, 4, 2],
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

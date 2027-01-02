import type { ExpressionSpecification } from 'maplibre-gl'
import type { LayerProps } from 'react-map-gl/maplibre'
import { statusColor } from '../api/status'
import { APPROVAL_STATUSES, type ApparitionFeature } from '../api/types'
import type { ColorScheme } from '../hooks/useColorScheme'
import { RING_GROUND, ringImage } from '../map/rings'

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
 * from `statusColor` so the map and legend cannot drift apart. MapLibre's tuple
 * type cannot describe a spread of label/value pairs, hence the cast.
 */
const pointColor = (scheme: ColorScheme) => [
  'match',
  ['get', 'approvalStatus'],
  ...APPROVAL_STATUSES.flatMap((status) => [status, statusColor(status, scheme)]),
  statusColor('no_decision', scheme),
] as unknown as ExpressionSpecification

/** For cluster counts and the selection halo; no status uses it. */
const INK = { light: '#13243d', dark: '#e9ecf8' } as const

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

/**
 * One gold hue, from few reports to many; no status and no sea colour is near
 * it. On the light map more is darker, on the dark one it glows brighter.
 */
export const DENSITY_COLORS = {
  light: ['#d9a514', '#b5800a', '#8f5d05', '#673f04'],
  dark: ['#7a5310', '#a87718', '#d9a63a', '#ffe9a8'],
} as const

/** Where reports are concentrated, for the far zooms. Takes unclustered, exact points. */
export function densityLayer(scheme: ColorScheme): LayerProps {
  const colors = DENSITY_COLORS[scheme]
  return {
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
        `${colors[0]}00`,
        0.02,
        `${colors[0]}73`,
        0.12,
        colors[0],
        0.35,
        colors[1],
        0.65,
        colors[2],
        1,
        colors[3],
      ],
    },
  }
}

/**
 * Clusters as rings split by status. Over the density only their counts show,
 * which keeps every cluster there to be read and clicked.
 */
export function clusterLayer(scheme: ColorScheme, overDensity: boolean): LayerProps {
  return {
    id: CLUSTER_LAYER_ID,
    type: 'symbol',
    filter: ['has', 'point_count'],
    layout: {
      'icon-image': ringImage(scheme) as unknown as ExpressionSpecification,
      'icon-allow-overlap': true,
      'text-field': '{point_count_abbreviated}',
      'text-font': ['Noto Sans Bold'],
      'text-size': 13,
      'text-allow-overlap': true,
    },
    paint: {
      'text-color': INK[scheme],
      'text-halo-color': RING_GROUND[scheme],
      'text-halo-width': 1.5,
      'icon-opacity': overDensity
        ? ['interpolate', ['linear'], ['zoom'], RINGS_FROM, 0, RINGS_FULL, 1]
        : 1,
    },
  }
}

export const pointLayer = (scheme: ColorScheme): LayerProps => ({
  id: POINT_LAYER_ID,
  type: 'circle',
  filter: ['!', ['has', 'point_count']],
  paint: {
    'circle-color': pointColor(scheme),
    'circle-radius': ['interpolate', ['linear'], ['zoom'], 1, 4, 4, 7],
    'circle-opacity': ['case', ['==', ['get', 'approximate'], true], 0.45, 1],
    'circle-stroke-width': ['interpolate', ['linear'], ['zoom'], 1, 1, 4, 2],
    'circle-stroke-color': RING_GROUND[scheme],
  },
})

/**
 * The selected site, drawn above everything else: a halo, then its own point.
 * The point is filled in so it cannot be mistaken for a cluster.
 */
export const selectedHaloLayer = (scheme: ColorScheme): LayerProps => ({
  id: 'apparition-selected-halo',
  type: 'circle',
  paint: {
    'circle-radius': 13,
    'circle-color': RING_GROUND[scheme],
    'circle-stroke-width': 3,
    'circle-stroke-color': INK[scheme],
  },
})

export const selectedPointLayer = (scheme: ColorScheme): LayerProps => ({
  id: 'apparition-selected',
  type: 'circle',
  paint: { 'circle-radius': 8, 'circle-color': pointColor(scheme) },
})

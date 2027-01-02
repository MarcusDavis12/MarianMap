import type { LayerSpecification, Map as MapLibreMap } from 'maplibre-gl'
import type { ColorScheme } from '../hooks/useColorScheme'

/**
 * Colours for the base map's own layers, so that it belongs to the page in
 * both themes. One style serves both: switching styles would drop the sites.
 */

type Paint = Record<string, unknown>
type BaseLayer = Pick<LayerSpecification, 'id' | 'type'>

/** Changes to the light style, which is otherwise used as it comes. */
const LIGHT: Record<string, Paint> = {
  background: { 'background-color': '#f4f6f8' },
  water: { 'fill-color': '#c9d9ea' },
}

const SEA = '#0a1230'
const LAND = '#151f42'
const LABEL_HALO = 'rgba(10, 18, 48, 0.85)'

/** First match wins, so the particular come before the general. */
const DARK: [id: RegExp, type: BaseLayer['type'], paint: Paint][] = [
  [/./, 'background', { 'background-color': LAND }],
  [/^water$/, 'fill', { 'fill-color': SEA }],
  [/building/, 'fill', { 'fill-color': '#202c5a', 'fill-outline-color': '#2a3767' }],
  [/pier/, 'fill', { 'fill-color': LAND }],
  [/./, 'fill', { 'fill-color': '#19244b' }],
  [/^waterway/, 'line', { 'line-color': SEA }],
  [/pier/, 'line', { 'line-color': LAND }],
  [/^boundary/, 'line', { 'line-color': '#4c5a94' }],
  [/casing|dashline/, 'line', { 'line-color': '#111a3a' }],
  [/./, 'line', { 'line-color': '#2a3767' }],
  [/water/, 'symbol', { 'text-color': '#7080bb', 'text-halo-color': LABEL_HALO }],
  [/country|capital/, 'symbol', { 'text-color': '#c9d0ea', 'text-halo-color': LABEL_HALO }],
  // Shields are light pictures with dark numbers.
  [/shield/, 'symbol', { 'icon-opacity': 0.55 }],
  [
    /./,
    'symbol',
    { 'text-color': '#9aa6d3', 'text-halo-color': LABEL_HALO, 'icon-opacity': 0.6 },
  ],
]

/** What to change in a layer of the base style; empty when nothing. */
export function basePaint({ id, type }: BaseLayer, scheme: ColorScheme): Paint {
  if (scheme === 'light') return LIGHT[id] ?? {}
  return DARK.find(([pattern, kind]) => kind === type && pattern.test(id))?.[2] ?? {}
}

/** Each map's base layers and their own paint, kept to return to light. */
const originals = new WeakMap<MapLibreMap, { layer: BaseLayer; paint: Paint }[]>()
const applied = new WeakMap<MapLibreMap, ColorScheme>()

/** Paints the base map for a theme. Call it once the style has loaded. */
export function paintBaseMap(map: MapLibreMap, scheme: ColorScheme) {
  // Painting reports a style change, which calls this again.
  if (applied.get(map) === scheme) return
  applied.set(map, scheme)

  let layers = originals.get(map)
  if (!layers) {
    layers = map
      .getStyle()
      .layers.filter((layer) => 'source' in layer ? layer.source === 'openmaptiles' : true)
      .map((layer) => ({ layer, paint: (layer.paint ?? {}) as Paint }))
    originals.set(map, layers)
  }
  for (const { layer, paint } of layers) {
    const wanted = basePaint(layer, scheme)
    const changed = new Set([...Object.keys(wanted), ...Object.keys(basePaint(layer, 'dark'))])
    for (const property of changed) {
      // At once, or a dark page would open on a light map that fades.
      set(map, layer.id, `${property}-transition`, { duration: 0, delay: 0 })
      set(map, layer.id, property, wanted[property] ?? paint[property])
    }
  }
}

/** Property names are only known here as strings, which MapLibre's types reject. */
function set(map: MapLibreMap, layer: string, property: string, value: unknown) {
  type Set = (layer: string, property: string, value: unknown) => void
  ;(map.setPaintProperty as unknown as Set).call(map, layer, property, value)
}

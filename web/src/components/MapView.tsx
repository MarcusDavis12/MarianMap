import 'maplibre-gl/dist/maplibre-gl.css'
import maplibreWorkerUrl from 'maplibre-gl/dist/maplibre-gl-worker.mjs?url'
import type { GeoJSONSource } from 'maplibre-gl'
import { useEffect, useMemo, useRef, useState } from 'react'
import Map, {
  AttributionControl,
  Layer,
  NavigationControl,
  Source,
  type MapLayerMouseEvent,
  type MapRef,
  type MapStyleDataEvent,
} from 'react-map-gl/maplibre'
import type { ApparitionCollection } from '../api/types'
import { useColorScheme } from '../theme'
import { paintBaseMap } from '../map/baseMap'
import { provideRings, ringClusterProperties } from '../map/rings'
import './MapView.css'
import { MapHoverCard, type HoveredFeature } from './MapHoverCard'
import {
  CLUSTER_LAYER_ID,
  CLUSTER_RADIUS,
  DENSITY_SOURCE_ID,
  MAX_ZOOM,
  POINT_LAYER_ID,
  RINGS_FULL,
  SELECTED_SOURCE_ID,
  SOURCE_ID,
  clusterLayer,
  densityLayer,
  densitySites,
  pointLayer,
  selectedHaloLayer,
  selectedPointLayer,
} from './mapLayers'

/**
 * MapLibre v6 loads its web worker from a file next to its own module, which
 * does not survive bundling. Point it at the copy Vite emits as an asset, and
 * keep the library itself lazily loaded.
 */
const maplibre = import('maplibre-gl').then((lib) => {
  lib.setWorkerUrl(maplibreWorkerUrl)
  return lib
})

/** Free OpenStreetMap-based vector style; no API key required. */
const MAP_STYLE = 'https://tiles.openfreemap.org/styles/positron'

/** Matches the layout breakpoint in App.css. */
const NARROW_SCREEN_PX = 768
/** Width the details panel takes on the right of a wide map, with its margins. */
const PANEL_WIDTH_PX = 408
/** Share of a narrow map that the details sheet can cover, from the bottom. */
const SHEET_SHARE = 0.7

const INITIAL_VIEW = { longitude: 10, latitude: 25, zoom: 1.4 }
const FOCUS_ZOOM = 5
/** Keeps a lone site's surroundings in view when fitting the map to it. */
const FIT_MAX_ZOOM = 7

/** False on touch screens, where a tap would flash the card. */
const CAN_HOVER = window.matchMedia?.('(hover: hover)').matches ?? true

const EMPTY_COLLECTION: ApparitionCollection = { type: 'FeatureCollection', features: [] }

interface MapViewProps {
  data: ApparitionCollection | undefined
  selectedSlug: string | null
  /** Moves the map to fit its sites each time this rises; 0 asks for nothing. */
  fitRequest?: number
  onSelect: (slug: string) => void
  /** Says whether the map is near enough for the rings to replace the density. */
  onNearChange?: (near: boolean) => void
  /** Called with the sites of a cluster that zooming in cannot separate. */
  onSelectGroup: (slugs: string[]) => void
}

export function MapView({
  data = EMPTY_COLLECTION,
  selectedSlug,
  fitRequest = 0,
  onSelect,
  onNearChange,
  onSelectGroup,
}: MapViewProps) {
  const mapRef = useRef<MapRef>(null)
  const [hovered, setHovered] = useState<HoveredFeature & { mapWidth: number }>()
  const [firstLabel, setFirstLabel] = useState<string>()
  const [loaded, setLoaded] = useState(false)
  const scheme = useColorScheme()
  // The first paint is made as the style arrives; this follows later changes.
  useEffect(() => {
    const map = mapRef.current?.getMap()
    if (firstLabel && map) paintBaseMap(map, scheme)
  }, [firstLabel, scheme])

  const selected = useMemo<ApparitionCollection>(
    () => ({
      type: 'FeatureCollection',
      features: data.features.filter((f) => f.properties.slug === selectedSlug),
    }),
    [data, selectedSlug],
  )

  const dense = useMemo<ApparitionCollection>(
    () => ({ type: 'FeatureCollection', features: densitySites(data.features) }),
    [data],
  )
  const showDensity = dense.features.length > 0
  const layers = useMemo(
    () => ({
      density: densityLayer(scheme),
      clusters: clusterLayer(scheme, showDensity),
      points: pointLayer(scheme),
      halo: selectedHaloLayer(scheme),
      selected: selectedPointLayer(scheme),
    }),
    [scheme, showDensity],
  )

  const focusedSlug = useRef<string | null>(null)
  // A site named in the address when the page opened, to zoom in on.
  const openedWith = useRef(selectedSlug)

  // When the selected site is off screen or would sit under the details panel,
  // move it into the part of the map that stays visible. Once per selection:
  // later data changes (timeline playback) must not pull the map back.
  useEffect(() => {
    if (focusedSlug.current === selectedSlug) return
    if (selectedSlug === null) focusedSlug.current = null
    if (!loaded) return
    const map = mapRef.current
    const feature = data.features.find((f) => f.properties.slug === selectedSlug)
    if (!map || !feature) return
    focusedSlug.current = selectedSlug

    const [longitude, latitude] = feature.geometry.coordinates
    const { clientWidth: width, clientHeight: height } = map.getContainer()
    const narrow = window.innerWidth <= NARROW_SCREEN_PX
    const offset: [number, number] = narrow
      ? [0, (-height * SHEET_SHARE) / 2]
      : [-PANEL_WIDTH_PX / 2, 0]

    const opening = openedWith.current === selectedSlug
    openedWith.current = null
    if (opening || !map.getBounds().contains([longitude, latitude])) {
      const zoom = Math.max(map.getZoom(), FOCUS_ZOOM)
      map.flyTo({ center: [longitude, latitude], zoom, offset })
      return
    }
    const { x, y } = map.project([longitude, latitude])
    if (narrow ? y > height * (1 - SHEET_SHARE) : x > width - PANEL_WIDTH_PX) {
      map.easeTo({ center: [longitude, latitude], offset })
    }
  }, [data, selectedSlug, loaded])

  const fitted = useRef(0)
  useEffect(() => {
    const map = mapRef.current
    if (!loaded || !map || fitRequest <= fitted.current) return
    fitted.current = fitRequest
    if (data.features.length === 0) return
    const lons = data.features.map((f) => f.geometry.coordinates[0])
    const lats = data.features.map((f) => f.geometry.coordinates[1])
    map.fitBounds(
      [
        [Math.min(...lons), Math.min(...lats)],
        [Math.max(...lons), Math.max(...lats)],
      ],
      { padding: 60, maxZoom: FIT_MAX_ZOOM },
    )
  }, [data, fitRequest, loaded])

  async function handleClick(event: MapLayerMouseEvent) {
    const feature = event.features?.[0]
    if (!feature || feature.geometry.type !== 'Point') return

    const [longitude, latitude] = feature.geometry.coordinates
    if (feature.layer.id === CLUSTER_LAYER_ID) {
      const map = mapRef.current
      const source = map?.getSource<GeoJSONSource>(SOURCE_ID)
      if (!map || !source) return
      const { cluster_id: clusterId, point_count: count } = feature.properties
      const zoom = await source.getClusterExpansionZoom(clusterId)
      if (zoom > MAX_ZOOM) {
        const leaves = await source.getClusterLeaves(clusterId, count, 0)
        onSelectGroup(leaves.map((leaf) => String(leaf.properties?.slug)))
        return
      }
      map.easeTo({ center: [longitude, latitude], zoom })
    } else if (feature.layer.id === POINT_LAYER_ID) {
      onSelect(String(feature.properties.slug))
    }
  }

  function handleHover({ features, target: map }: MapLayerMouseEvent) {
    const feature = features?.[0]
    if (!feature || feature.geometry.type !== 'Point') return setHovered(undefined)
    const { x, y } = map.project(feature.geometry.coordinates as [number, number])
    setHovered((current) =>
      current?.x === x && current.y === y
        ? current
        : { x, y, properties: feature.properties, mapWidth: map.getContainer().clientWidth },
    )
  }

  function prepareStyle({ target: map }: MapStyleDataEvent) {
    provideRings(map)
    paintBaseMap(map, scheme)
    // Not left to the load event, which waits for every tile to arrive.
    if (!firstLabel) {
      setFirstLabel(map.getLayersOrder().find((id) => map.getLayer(id)?.type === 'symbol'))
    }
  }

  return (
    <Map
      ref={mapRef}
      mapLib={maplibre}
      initialViewState={INITIAL_VIEW}
      maxZoom={MAX_ZOOM}
      mapStyle={MAP_STYLE}
      style={{ width: '100%', height: '100%' }}
      interactiveLayerIds={[CLUSTER_LAYER_ID, POINT_LAYER_ID]}
      cursor={hovered && 'pointer'}
      onMouseMove={handleHover}
      onMouseOut={() => setHovered(undefined)}
      onMoveStart={() => setHovered(undefined)}
      onClick={(event) => void handleClick(event)}
      onLoad={() => setLoaded(true)}
      onZoom={({ viewState }) => onNearChange?.(viewState.zoom >= RINGS_FULL)}
      onStyleData={prepareStyle}
      attributionControl={false}
    >
      <NavigationControl position="top-left" />
      <AttributionControl
        position="bottom-right"
        compact
        customAttribution='Apparition data: <a href="https://miraclehunter.com/" target="_blank" rel="noopener">The Miracle Hunter</a>'
      />
      {firstLabel && showDensity && (
        <Source id={DENSITY_SOURCE_ID} type="geojson" data={dense}>
          <Layer {...layers.density} beforeId={firstLabel} />
        </Source>
      )}
      <Source
        id={SOURCE_ID}
        type="geojson"
        data={data}
        cluster
        clusterMaxZoom={MAX_ZOOM}
        clusterRadius={CLUSTER_RADIUS}
        clusterProperties={ringClusterProperties}
      >
        <Layer {...layers.clusters} />
        <Layer {...layers.points} />
      </Source>
      <Source id={SELECTED_SOURCE_ID} type="geojson" data={selected}>
        <Layer {...layers.halo} />
        <Layer {...layers.selected} />
      </Source>
      {hovered && CAN_HOVER && <MapHoverCard {...hovered} />}
    </Map>
  )
}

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
} from 'react-map-gl/maplibre'
import type { ApparitionCollection } from '../api/types'
import {
  CLUSTER_LAYER_ID,
  MAX_ZOOM,
  POINT_LAYER_ID,
  SELECTED_SOURCE_ID,
  SOURCE_ID,
  clusterCountLayer,
  clusterLayer,
  pointLayer,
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
const MAP_STYLE = 'https://tiles.openfreemap.org/styles/liberty'

const INITIAL_VIEW = { longitude: 10, latitude: 25, zoom: 1.4 }
const FOCUS_ZOOM = 5

const EMPTY_COLLECTION: ApparitionCollection = { type: 'FeatureCollection', features: [] }

interface MapViewProps {
  data: ApparitionCollection | undefined
  selectedSlug: string | null
  onSelect: (slug: string) => void
  /** Called with the sites of a cluster that zooming in cannot separate. */
  onSelectGroup: (slugs: string[]) => void
}

export function MapView({ data = EMPTY_COLLECTION, selectedSlug, onSelect, onSelectGroup }: MapViewProps) {
  const mapRef = useRef<MapRef>(null)
  const [cursor, setCursor] = useState<string>()

  const selected = useMemo<ApparitionCollection>(
    () => ({
      type: 'FeatureCollection',
      features: data.features.filter((f) => f.properties.slug === selectedSlug),
    }),
    [data, selectedSlug],
  )

  // When a site is selected from outside the map (e.g. the results list) and
  // it is off screen, bring it into view.
  useEffect(() => {
    const map = mapRef.current
    const feature = data.features.find((f) => f.properties.slug === selectedSlug)
    if (!map || !feature) return

    const [longitude, latitude] = feature.geometry.coordinates
    if (!map.getBounds().contains([longitude, latitude])) {
      map.flyTo({ center: [longitude, latitude], zoom: Math.max(map.getZoom(), FOCUS_ZOOM) })
    }
  }, [data, selectedSlug])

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

  return (
    <Map
      ref={mapRef}
      mapLib={maplibre}
      initialViewState={INITIAL_VIEW}
      maxZoom={MAX_ZOOM}
      mapStyle={MAP_STYLE}
      style={{ width: '100%', height: '100%' }}
      interactiveLayerIds={[CLUSTER_LAYER_ID, POINT_LAYER_ID]}
      cursor={cursor}
      onMouseEnter={() => setCursor('pointer')}
      onMouseLeave={() => setCursor(undefined)}
      onClick={(event) => void handleClick(event)}
      attributionControl={false}
    >
      <NavigationControl position="top-right" />
      <AttributionControl
        position="bottom-right"
        compact
        customAttribution='Apparition data: <a href="https://miraclehunter.com/" target="_blank" rel="noopener">The Miracle Hunter</a>'
      />
      <Source
        id={SOURCE_ID}
        type="geojson"
        data={data}
        cluster
        clusterMaxZoom={MAX_ZOOM}
        clusterRadius={45}
      >
        <Layer {...clusterLayer} />
        <Layer {...clusterCountLayer} />
        <Layer {...pointLayer} />
      </Source>
      <Source id={SELECTED_SOURCE_ID} type="geojson" data={selected}>
        <Layer {...selectedPointLayer} />
      </Source>
    </Map>
  )
}

import 'maplibre-gl/dist/maplibre-gl.css'
import maplibreWorkerUrl from 'maplibre-gl/dist/maplibre-gl-worker.mjs?url'
import type { GeoJSONSource } from 'maplibre-gl'
import { useEffect, useRef, useState } from 'react'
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
  POINT_LAYER_ID,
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
}

export function MapView({ data = EMPTY_COLLECTION, selectedSlug, onSelect }: MapViewProps) {
  const mapRef = useRef<MapRef>(null)
  const [cursor, setCursor] = useState<string>()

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
      const zoom = await source.getClusterExpansionZoom(feature.properties.cluster_id)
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
        clusterMaxZoom={12}
        clusterRadius={45}
      >
        <Layer {...clusterLayer} />
        <Layer {...clusterCountLayer} />
        <Layer {...pointLayer} />
        <Layer {...selectedPointLayer(selectedSlug)} />
      </Source>
    </Map>
  )
}

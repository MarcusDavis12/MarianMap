import type { Map as MapLibreMap } from 'maplibre-gl'
import { expect, it } from 'vitest'
import { paintBaseMap } from './baseMap'

it('paints the base map dark, leaves the sites alone, and restores light', () => {
  const layers = [
    { id: 'background', type: 'background', paint: { 'background-color': 'white' } },
    { id: 'water', type: 'fill', source: 'openmaptiles', paint: { 'fill-color': 'grey' } },
    { id: 'highway_minor', type: 'line', source: 'openmaptiles', paint: { 'line-color': 'silver' } },
    { id: 'apparition-points', type: 'circle', source: 'apparitions', paint: {} },
  ]
  const painted: Record<string, unknown> = {}
  const map = {
    getStyle: () => ({ layers }),
    setPaintProperty: (id: string, property: string, value: unknown) => {
      if (!property.endsWith('-transition')) painted[`${id} ${property}`] = value
    },
  } as unknown as MapLibreMap

  paintBaseMap(map, 'dark')
  expect(painted).toEqual({
    'background background-color': '#151f42',
    'water fill-color': '#0a1230',
    'highway_minor line-color': '#2a3767',
  })
  paintBaseMap(map, 'light')
  expect(painted).toEqual({
    'background background-color': '#f4f6f8',
    'water fill-color': '#c9d9ea',
    'highway_minor line-color': 'silver',
  })
})

import { describe, expect, it } from 'vitest'
import type { ApparitionFeature } from '../api/types'
import { describeDistance, distanceKm, sitesByDistance } from './nearby'

function site(slug: string, coordinates: [number, number], approximate = false) {
  return {
    type: 'Feature',
    id: slug,
    geometry: { type: 'Point', coordinates },
    properties: { slug, approximate },
  } as ApparitionFeature
}

const slugs = (sites: ApparitionFeature[], from: string) =>
  sitesByDistance(sites, from).map(({ feature }) => feature.properties.slug)

describe('sitesByDistance', () => {
  const sites = [
    site('far', [20, 0]),
    site('country-centre', [0.1, 0], true),
    site('near', [1, 0]),
    site('start', [0, 0]),
  ]

  it('starts at the site and goes outwards, without approximate sites', () => {
    expect(slugs(sites, 'start')).toEqual(['start', 'near', 'far'])
  })

  it('is empty from an approximate or unknown site', () => {
    expect(slugs(sites, 'country-centre')).toEqual([])
    expect(slugs(sites, 'nowhere')).toEqual([])
  })
})

it('measures along the globe, also across the date line', () => {
  // Lourdes to Fatima.
  expect(distanceKm([-0.0458, 43.0947], [-8.6731, 39.6317])).toBeCloseTo(812, -1)
  expect(distanceKm([179.5, 0], [-179.5, 0])).toBeCloseTo(111, 0)
})

it('puts a distance in words', () => {
  expect(describeDistance(0.2, 'Lourdes')).toBe('Same place as Lourdes')
  expect(describeDistance(1250.4, 'Lourdes')).toBe('1,250 km from Lourdes')
})

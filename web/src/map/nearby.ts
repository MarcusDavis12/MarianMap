import type { ApparitionFeature, PointGeometry } from '../api/types'

const EARTH_RADIUS_KM = 6371
const RADIANS = Math.PI / 180

type Position = PointGeometry['coordinates']

/** Great-circle distance between two `[longitude, latitude]` positions. */
export function distanceKm([lonA, latA]: Position, [lonB, latB]: Position): number {
  const a =
    Math.sin(((latB - latA) * RADIANS) / 2) ** 2 +
    Math.cos(latA * RADIANS) *
      Math.cos(latB * RADIANS) *
      Math.sin(((lonB - lonA) * RADIANS) / 2) ** 2
  return 2 * EARTH_RADIUS_KM * Math.asin(Math.min(1, Math.sqrt(a)))
}

export interface NearbySite {
  feature: ApparitionFeature
  /** From the site the walk starts at. */
  km: number
}

/**
 * The site called `slug`, then every other by distance from it. Sites known
 * only by region or country are left out, as their distance means nothing; a
 * walk cannot start at one either, and is then empty.
 */
export function sitesByDistance(sites: ApparitionFeature[], slug: string): NearbySite[] {
  const start = sites.find((site) => site.properties.slug === slug)
  if (!start || start.properties.approximate) return []
  const others = sites
    .filter((site) => site !== start && !site.properties.approximate)
    .map((feature) => ({
      feature,
      km: distanceKm(start.geometry.coordinates, feature.geometry.coordinates),
    }))
    .sort((a, b) => a.km - b.km)
  return [{ feature: start, km: 0 }, ...others]
}

/** "Same place as Lourdes", "4 km from Lourdes", "1,250 km from Lourdes". */
export function describeDistance(km: number, place: string): string {
  if (km < 0.5) return `Same place as ${place}`
  return `${Math.round(km).toLocaleString('en')} km from ${place}`
}

import { ApiError, type ApiClient } from '../client'
import type {
  ApparitionDetail,
  ApparitionFeature,
  ApparitionQuery,
  CountryOption,
  FilterOptions,
  StatusOption,
} from '../types'
import { FIXTURE_APPARITIONS, type FixtureApparition } from './fixtures'

/** Applies the same filter semantics the contract defines for the real API. */
export function matchesQuery(site: FixtureApparition, query: ApparitionQuery): boolean {
  const endYear = site.endYear ?? site.startYear
  if (query.from != null && endYear < query.from) return false
  if (query.to != null && site.startYear > query.to) return false

  if (query.country?.length && !query.country.includes(site.countryCode ?? '')) return false
  if (query.status?.length && !query.status.includes(site.approvalStatus)) return false

  if (query.bbox) {
    const [minLon, minLat, maxLon, maxLat] = query.bbox
    if (site.lon < minLon || site.lon > maxLon || site.lat < minLat || site.lat > maxLat) {
      return false
    }
  }

  const q = query.q?.trim().toLowerCase()
  if (q) {
    const haystack = [site.title, site.place, site.region, site.country]
    if (!haystack.some((field) => field?.toLowerCase().includes(q))) return false
  }

  return true
}

function toFeature(site: FixtureApparition): ApparitionFeature {
  return {
    type: 'Feature',
    id: site.slug,
    geometry: { type: 'Point', coordinates: [site.lon, site.lat] },
    properties: {
      slug: site.slug,
      title: site.title,
      startYear: site.startYear,
      endYear: site.endYear,
      startMonth: site.startMonth ?? null,
      startDay: site.startDay ?? null,
      place: site.place,
      country: site.country,
      countryCode: site.countryCode,
      approvalStatus: site.approvalStatus,
      approximate: site.approximate,
    },
  }
}

function buildFilterOptions(sites: ApparitionDetail[]): FilterOptions {
  const countries = new Map<string, CountryOption>()
  const statuses = new Map<string, StatusOption>()

  for (const site of sites) {
    if (site.countryCode) {
      const country = countries.get(site.countryCode) ?? {
        code: site.countryCode,
        name: site.country,
        count: 0,
      }
      country.count += 1
      countries.set(site.countryCode, country)
    }

    const status = statuses.get(site.approvalStatus) ?? {
      value: site.approvalStatus,
      label: site.approvalStatusLabel,
      count: 0,
    }
    status.count += 1
    statuses.set(site.approvalStatus, status)
  }

  const years = sites.flatMap((site) => [site.startYear, site.endYear ?? site.startYear])
  return {
    countries: [...countries.values()].sort((a, b) => a.name.localeCompare(b.name)),
    statuses: [...statuses.values()],
    yearRange: years.length ? { min: Math.min(...years), max: Math.max(...years) } : null,
  }
}

/** An in-memory `ApiClient` backed by fixtures, used when `VITE_USE_MOCKS=true`. */
export function createMockClient(sites: FixtureApparition[] = FIXTURE_APPARITIONS): ApiClient {
  return {
    async getApparitions(query) {
      return {
        type: 'FeatureCollection',
        features: sites.filter((site) => matchesQuery(site, query)).map(toFeature),
      }
    },
    async getApparition(slug) {
      const site = sites.find((candidate) => candidate.slug === slug)
      if (!site) throw new ApiError('apparition not found', 404)
      return site
    },
    async getFilters() {
      return buildFilterOptions(sites)
    },
  }
}

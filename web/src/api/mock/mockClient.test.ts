import { describe, expect, it } from 'vitest'
import { FIXTURE_APPARITIONS } from './fixtures'
import { createMockClient, matchesQuery } from './mockClient'

const laus = FIXTURE_APPARITIONS.find((site) => site.slug === 'laus-1664')!

describe('matchesQuery', () => {
  it('matches year ranges by overlap with [startYear, endYear]', () => {
    expect(matchesQuery(laus, { from: 1700, to: 1750 })).toBe(true)
    expect(matchesQuery(laus, { from: 1719 })).toBe(false)
    expect(matchesQuery(laus, { to: 1663 })).toBe(false)
  })

  it('matches search text case-insensitively against title, place, region and country', () => {
    expect(matchesQuery(laus, { q: 'hautes-alpes' })).toBe(true)
    expect(matchesQuery(laus, { q: 'FRANCE' })).toBe(true)
    expect(matchesQuery(laus, { q: 'portugal' })).toBe(false)
  })

  it('matches any of the selected countries and statuses', () => {
    expect(matchesQuery(laus, { country: ['PT', 'FR'] })).toBe(true)
    expect(matchesQuery(laus, { status: ['vatican'] })).toBe(false)
  })
})

describe('createMockClient', () => {
  it('returns filtered GeoJSON features', async () => {
    const result = await createMockClient().getApparitions({ country: ['FR'] })
    expect(result.features.map((f) => f.id).sort()).toEqual(['laus-1664', 'lourdes-1858'])
    expect(result.features[0].geometry.type).toBe('Point')
  })

  it('derives filter options from the fixtures', async () => {
    const options = await createMockClient().getFilters()
    expect(options.yearRange).toEqual({ min: 1531, max: 1989 })
    expect(options.countries.find((c) => c.code === 'FR')?.count).toBe(2)
  })

  it('rejects unknown slugs with a 404', async () => {
    await expect(createMockClient().getApparition('nowhere')).rejects.toMatchObject({ status: 404 })
  })
})

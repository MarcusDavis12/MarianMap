import { describe, expect, it, vi } from 'vitest'
import { ApiError, buildApparitionsQuery, createHttpClient } from './client'

function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

describe('buildApparitionsQuery', () => {
  it('returns an empty query when no filters are set', () => {
    expect(buildApparitionsQuery({}).toString()).toBe('')
  })

  it('omits empty and null values', () => {
    const params = buildApparitionsQuery({ from: null, to: null, country: [], status: [], q: '   ' })
    expect(params.toString()).toBe('')
  })

  it('serialises every filter, repeating country and status', () => {
    const params = buildApparitionsQuery({
      bbox: [-10, 35, 5, 45],
      from: 1800,
      to: 1900,
      country: ['FR', 'PT'],
      status: ['vatican', 'bishop'],
      q: ' Our Lady ',
    })

    expect(params.get('bbox')).toBe('-10,35,5,45')
    expect(params.get('from')).toBe('1800')
    expect(params.get('to')).toBe('1900')
    expect(params.getAll('country')).toEqual(['FR', 'PT'])
    expect(params.getAll('status')).toEqual(['vatican', 'bishop'])
    expect(params.get('q')).toBe('Our Lady')
    expect(params.toString()).toBe(
      'bbox=-10%2C35%2C5%2C45&from=1800&to=1900&country=FR&country=PT&status=vatican&status=bishop&q=Our+Lady',
    )
  })

  it('keeps a year of 0 rather than dropping it as falsy', () => {
    expect(buildApparitionsQuery({ from: 0 }).get('from')).toBe('0')
  })
})

describe('createHttpClient', () => {
  it('requests apparitions with the filter query string', async () => {
    const collection = { type: 'FeatureCollection', features: [] }
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse(collection))
    const client = createHttpClient('http://api.test/', fetchMock)

    await expect(client.getApparitions({ country: ['FR'], q: 'lourdes' })).resolves.toEqual(
      collection,
    )
    expect(fetchMock).toHaveBeenCalledWith(
      'http://api.test/api/apparitions?country=FR&q=lourdes',
      expect.objectContaining({ signal: undefined }),
    )
  })

  it('omits the "?" when there are no filters', async () => {
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse({ type: 'FeatureCollection', features: [] }))
    await createHttpClient('http://api.test', fetchMock).getApparitions({})
    expect(fetchMock.mock.calls[0][0]).toBe('http://api.test/api/apparitions')
  })

  it('encodes the slug when fetching one apparition', async () => {
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse({ slug: 'a b' }))
    await createHttpClient('http://api.test', fetchMock).getApparition('a b')
    expect(fetchMock.mock.calls[0][0]).toBe('http://api.test/api/apparitions/a%20b')
  })

  it('fetches filter options', async () => {
    const options = { countries: [], statuses: [], yearRange: { min: 1531, max: 2024 } }
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse(options))
    await expect(createHttpClient('http://api.test', fetchMock).getFilters()).resolves.toEqual(
      options,
    )
    expect(fetchMock.mock.calls[0][0]).toBe('http://api.test/api/filters')
  })

  it('throws an ApiError carrying the API error message and status', async () => {
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse({ error: 'apparition not found' }, 404))
    const error = await createHttpClient('http://api.test', fetchMock)
      .getApparition('nowhere')
      .catch((e: unknown) => e)

    expect(error).toBeInstanceOf(ApiError)
    expect(error).toMatchObject({ message: 'apparition not found', status: 404, isNotFound: true })
  })

  it('falls back to a generic message when the error body is not JSON', async () => {
    const fetchMock = vi.fn().mockResolvedValue(new Response('<h1>Bad gateway</h1>', { status: 502 }))
    await expect(createHttpClient('http://api.test', fetchMock).getFilters()).rejects.toMatchObject({
      message: 'Request failed with status 502',
      status: 502,
    })
  })

  it('reports an unreachable server as a network error', async () => {
    const fetchMock = vi.fn().mockRejectedValue(new TypeError('Failed to fetch'))
    const error = await createHttpClient('http://api.test', fetchMock)
      .getFilters()
      .catch((e: unknown) => e)

    expect(error).toBeInstanceOf(ApiError)
    expect(error).toMatchObject({ status: 0, isNetworkError: true })
  })

  it('lets aborts propagate unchanged', async () => {
    const controller = new AbortController()
    controller.abort()
    const abortError = new DOMException('Aborted', 'AbortError')
    const fetchMock = vi.fn().mockRejectedValue(abortError)

    await expect(
      createHttpClient('http://api.test', fetchMock).getFilters(controller.signal),
    ).rejects.toBe(abortError)
  })
})

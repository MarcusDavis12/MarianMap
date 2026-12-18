import type {
  ApiErrorBody,
  ApparitionCollection,
  ApparitionDetail,
  ApparitionQuery,
  FilterOptions,
} from './types'

/** The operations the UI needs from the backend. */
export interface ApiClient {
  getApparitions(query: ApparitionQuery, signal?: AbortSignal): Promise<ApparitionCollection>
  getApparition(slug: string, signal?: AbortSignal): Promise<ApparitionDetail>
  getFilters(signal?: AbortSignal): Promise<FilterOptions>
}

/**
 * Raised for any failed request. `status` is the HTTP status, or `0` when the
 * server could not be reached at all.
 */
export class ApiError extends Error {
  readonly status: number

  constructor(message: string, status: number) {
    super(message)
    this.name = 'ApiError'
    this.status = status
  }

  get isNotFound(): boolean {
    return this.status === 404
  }

  get isNetworkError(): boolean {
    return this.status === 0
  }
}

/**
 * Serialises filters into the query string `GET /api/apparitions` expects.
 * Empty values are omitted; `country` and `status` repeat once per value.
 */
export function buildApparitionsQuery(query: ApparitionQuery): URLSearchParams {
  const params = new URLSearchParams()

  if (query.bbox) params.set('bbox', query.bbox.join(','))
  if (query.from != null) params.set('from', String(query.from))
  if (query.to != null) params.set('to', String(query.to))
  for (const code of query.country ?? []) params.append('country', code)
  for (const status of query.status ?? []) params.append('status', status)

  const q = query.q?.trim()
  if (q) params.set('q', q)

  return params
}

function isErrorBody(value: unknown): value is ApiErrorBody {
  return (
    typeof value === 'object' &&
    value !== null &&
    typeof (value as ApiErrorBody).error === 'string'
  )
}

async function errorFromResponse(response: Response): Promise<ApiError> {
  let message = `Request failed with status ${response.status}`
  try {
    const body: unknown = await response.json()
    if (isErrorBody(body)) message = body.error
  } catch {
    // Not JSON (e.g. a proxy error page): keep the generic message.
  }
  return new ApiError(message, response.status)
}

export function createHttpClient(
  baseUrl: string,
  fetchImpl: typeof fetch = (...args) => fetch(...args),
): ApiClient {
  const root = baseUrl.replace(/\/+$/, '')

  async function getJson<T>(path: string, signal?: AbortSignal): Promise<T> {
    let response: Response
    try {
      response = await fetchImpl(`${root}${path}`, {
        headers: { Accept: 'application/json, application/geo+json' },
        signal,
      })
    } catch (error) {
      // Let aborts propagate untouched so TanStack Query can recognise them.
      if (signal?.aborted) throw error
      throw new ApiError('Could not reach the MarianMap API.', 0)
    }

    if (!response.ok) throw await errorFromResponse(response)
    return (await response.json()) as T
  }

  return {
    getApparitions(query, signal) {
      const search = buildApparitionsQuery(query).toString()
      return getJson(`/api/apparitions${search ? `?${search}` : ''}`, signal)
    },
    getApparition(slug, signal) {
      return getJson(`/api/apparitions/${encodeURIComponent(slug)}`, signal)
    },
    getFilters(signal) {
      return getJson('/api/filters', signal)
    },
  }
}

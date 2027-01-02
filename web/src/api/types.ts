// Types mirroring docs/contract.md. Keep these in step with the contract:
// field names and nullability match the JSON the API sends.

export const APPROVAL_STATUSES = [
  'vatican',
  'bishop',
  'faith_expression',
  'coptic',
  'traditional',
  'negative',
  'no_decision',
] as const

export type ApprovalStatus = (typeof APPROVAL_STATUSES)[number]

/** Properties of one feature in `GET /api/apparitions`. */
export interface ApparitionProperties {
  slug: string
  title: string
  startYear: number
  endYear: number | null
  /** 1–12. Null, or absent from an older API, when the month is unknown. */
  startMonth?: number | null
  /** Never set without `startMonth`. */
  startDay?: number | null
  place: string
  country: string
  countryCode: string | null
  approvalStatus: ApprovalStatus
  /** True when only the region or country could be located. */
  approximate: boolean
}

export interface PointGeometry {
  type: 'Point'
  /** `[longitude, latitude]` */
  coordinates: [number, number]
}

export interface ApparitionFeature {
  type: 'Feature'
  id: string
  geometry: PointGeometry
  properties: ApparitionProperties
}

export interface ApparitionCollection {
  type: 'FeatureCollection'
  features: ApparitionFeature[]
}

/** `GET /api/apparitions/{slug}` */
export interface ApparitionDetail {
  slug: string
  title: string
  startYear: number
  endYear: number | null
  dateText: string | null
  place: string
  region: string | null
  country: string
  countryCode: string | null
  /** Null until the site has been geocoded (such sites never reach the map). */
  lat: number | null
  lon: number | null
  /** True when only the region or country could be located. */
  approximate: boolean
  visionaries: string[]
  approvalStatus: ApprovalStatus
  approvalStatusLabel: string
  approvalNote: string | null
  summary: string | null
  sourceUrl: string
}

export interface CountryOption {
  code: string
  name: string
  count: number
}

export interface StatusOption {
  value: ApprovalStatus
  label: string
  count: number
}

/** `GET /api/filters` */
export interface FilterOptions {
  countries: CountryOption[]
  statuses: StatusOption[]
  /** Null when no apparition has been geocoded yet. */
  yearRange: { min: number; max: number } | null
}

/** Query parameters accepted by `GET /api/apparitions`. All are optional. */
export interface ApparitionQuery {
  /** `[minLon, minLat, maxLon, maxLat]` */
  bbox?: [number, number, number, number]
  from?: number | null
  to?: number | null
  /** ISO 3166-1 alpha-2 codes. */
  country?: readonly string[]
  status?: readonly ApprovalStatus[]
  q?: string
}

/** Error body the API sends with any 4xx/5xx response. */
export interface ApiErrorBody {
  error: string
}

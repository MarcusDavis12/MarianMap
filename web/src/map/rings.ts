import type { ExpressionSpecification, Map as MapLibreMap } from 'maplibre-gl'
import { STATUS_META } from '../api/status'
import { APPROVAL_STATUSES, type ApprovalStatus } from '../api/types'

/**
 * Cluster rings: donuts split by approval status. Each is an image drawn the
 * first time the map asks for it, and its id says what to draw:
 * `ring/<outer radius>/<parts per status>`. Shares are rounded to PARTS, so
 * clusters that look alike share one image.
 */

const PREFIX = 'ring'
const PARTS = 24
const WIDTH = 6
/** White edge that separates a ring from the map and from other rings. */
const EDGE = 2
const GAP_RADIANS = 0.07
const TURN = Math.PI * 2

/** Sums each status over a cluster, under the status's own name. */
export const ringClusterProperties = Object.fromEntries(
  APPROVAL_STATUSES.map((status) => [
    status,
    ['+', ['case', ['==', ['get', 'approvalStatus'], status], 1, 0]],
  ]),
)

/** Outer radius by cluster size. At most half of CLUSTER_RADIUS in mapLayers. */
export const RING_RADIUS = [
  'step',
  ['get', 'point_count'],
  15,
  10,
  18,
  50,
  22,
  250,
  27,
] as unknown as ExpressionSpecification

/** The image id for a cluster. A status that is present gets at least one part. */
export const ringImage = [
  'concat',
  `${PREFIX}/`,
  RING_RADIUS,
  '/',
  ...APPROVAL_STATUSES.flatMap((status, index) => [
    index === 0 ? '' : ',',
    [
      'case',
      ['>', ['get', status], 0],
      ['max', 1, ['round', ['*', PARTS, ['/', ['get', status], ['get', 'point_count']]]]],
      0,
    ],
  ]),
] as unknown as ExpressionSpecification

export interface Ring {
  radius: number
  slices: { status: ApprovalStatus; from: number; to: number }[]
}

/** Reads an image id back; null when it is not a ring's. Angles are in radians. */
export function parseRing(id: string): Ring | null {
  const [prefix, radius, list] = id.split('/')
  if (prefix !== PREFIX || !list) return null
  const parts = list.split(',').map(Number)
  const total = parts.reduce((sum, part) => sum + part, 0)
  if (!(Number(radius) > 0) || !(total > 0) || parts.length !== APPROVAL_STATUSES.length) return null

  let at = 0
  const slices = APPROVAL_STATUSES.flatMap((status, index) => {
    const from = at
    at += (parts[index] / total) * TURN
    return parts[index] > 0 ? [{ status, from, to: at }] : []
  })
  return { radius: Number(radius), slices }
}

function drawRing({ radius, slices }: Ring, pixelRatio: number): ImageData | null {
  const size = Math.ceil((radius + EDGE) * 2 * pixelRatio)
  const canvas = document.createElement('canvas')
  canvas.width = canvas.height = size
  const context = canvas.getContext('2d')
  if (!context) return null
  context.scale(pixelRatio, pixelRatio)
  context.translate(size / pixelRatio / 2, size / pixelRatio / 2)

  context.beginPath()
  context.arc(0, 0, radius + EDGE, 0, TURN)
  context.fillStyle = '#ffffff'
  context.fill()

  const gap = slices.length > 1 ? GAP_RADIANS / 2 : 0
  context.lineWidth = WIDTH
  for (const { status, from, to } of slices) {
    context.beginPath()
    // Starts at twelve o'clock.
    context.arc(0, 0, radius - WIDTH / 2, from + gap - TURN / 4, to - gap - TURN / 4)
    context.strokeStyle = STATUS_META[status].color
    context.stroke()
  }
  return context.getImageData(0, 0, size, size)
}

/** Lets the map draw rings as it needs them. */
export function provideRings(map: MapLibreMap) {
  const pixelRatio = Math.max(2, window.devicePixelRatio)
  map.setMissingStyleImageResolver((id) => {
    const ring = parseRing(id)
    const image = ring && !map.hasImage(id) && drawRing(ring, pixelRatio)
    if (image) map.addImage(id, image, { pixelRatio })
  })
}

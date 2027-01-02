import type { ApprovalStatus } from './types'

interface StatusMeta {
  label: string
  color: string
}

/**
 * Display metadata for each approval status. Labels match the contract so the
 * legend can render before (or without) `/api/filters`; colours are used by
 * both the map layer and the legend so they always agree.
 *
 * The colours sit side by side in the map's rings and the statistics bars, so
 * in this order each differs from the next for colour-blind readers too. Check
 * any change with a colour-vision simulator. Grey is for "not known".
 */
export const STATUS_META: Record<ApprovalStatus, StatusMeta> = {
  vatican: { label: 'Vatican approved', color: '#5b21b6' },
  bishop: { label: 'Approved by local bishop', color: '#2f7fe6' },
  faith_expression: { label: 'Approved for faith expression', color: '#008a6e' },
  coptic: { label: 'Approved by Coptic Orthodox Church', color: '#d946a6' },
  traditional: { label: 'Traditionally recognized', color: '#b07d00' },
  negative: { label: 'Negative decision', color: '#c81e1e' },
  no_decision: { label: 'No decision / unknown', color: '#6b7280' },
}

export const FALLBACK_STATUS_COLOR = STATUS_META.no_decision.color

import type { ApprovalStatus } from './types'

interface StatusMeta {
  label: string
  color: string
}

/**
 * Display metadata for each approval status. Labels match the contract so the
 * legend can render before (or without) `/api/filters`; colours are used by
 * both the map layer and the legend so they always agree.
 */
export const STATUS_META: Record<ApprovalStatus, StatusMeta> = {
  vatican: { label: 'Vatican approved', color: '#6d28d9' },
  bishop: { label: 'Approved by local bishop', color: '#2563eb' },
  faith_expression: { label: 'Approved for faith expression', color: '#0f766e' },
  coptic: { label: 'Approved by Coptic Orthodox Church', color: '#c2410c' },
  traditional: { label: 'Traditionally recognized', color: '#a16207' },
  negative: { label: 'Negative decision', color: '#dc2626' },
  no_decision: { label: 'No decision / unknown', color: '#6b7280' },
}

export const FALLBACK_STATUS_COLOR = STATUS_META.no_decision.color

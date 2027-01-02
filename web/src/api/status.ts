import type { ColorScheme } from '../hooks/useColorScheme'
import type { ApprovalStatus } from './types'

interface StatusMeta {
  label: string
  /** In the light theme. */
  color: string
  /** The same hue, stepped for the dark theme. */
  darkColor: string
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
  vatican: { label: 'Vatican approved', color: '#5b21b6', darkColor: '#7c4dea' },
  bishop: { label: 'Approved by local bishop', color: '#2f7fe6', darkColor: '#4aa3f7' },
  faith_expression: { label: 'Approved for faith expression', color: '#008a6e', darkColor: '#009a78' },
  coptic: { label: 'Approved by Coptic Orthodox Church', color: '#d946a6', darkColor: '#e066b5' },
  traditional: { label: 'Traditionally recognized', color: '#b07d00', darkColor: '#c99212' },
  negative: { label: 'Negative decision', color: '#c81e1e', darkColor: '#d93636' },
  no_decision: { label: 'No decision / unknown', color: '#6b7280', darkColor: '#8692a3' },
}

/** A status's colour where CSS cannot reach, as on the map. */
export function statusColor(status: ApprovalStatus, scheme: ColorScheme): string {
  const { color, darkColor } = STATUS_META[status] ?? STATUS_META.no_decision
  return scheme === 'dark' ? darkColor : color
}

/** The same colour in CSS, where it follows the theme by itself. */
export function statusSwatch(status: ApprovalStatus): string {
  return `light-dark(${statusColor(status, 'light')}, ${statusColor(status, 'dark')})`
}

/** Quiet fill for "no decision" in charts, where it is most of every total. */
const NO_DECISION_FILL = 'light-dark(#c3cad4, #47548a)'

/** CSS colour of a status in a chart, for the light and the dark theme. */
export function statusFill(status: ApprovalStatus): string {
  if (status === 'no_decision') return NO_DECISION_FILL
  return statusSwatch(status)
}

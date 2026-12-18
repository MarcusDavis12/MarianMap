/** "1858", or "1664–1718" for multi-year apparitions. */
export function formatYears(startYear: number, endYear: number | null): string {
  return endYear === null || endYear === startYear ? String(startYear) : `${startYear}–${endYear}`
}

/** Joins the non-empty parts of a location, e.g. "Lourdes, Hautes-Pyrénées, France". */
export function formatLocation(...parts: Array<string | null | undefined>): string {
  return parts.filter((part): part is string => Boolean(part?.trim())).join(', ')
}

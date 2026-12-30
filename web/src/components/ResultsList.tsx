import { memo } from 'react'
import type { ApparitionFeature } from '../api/types'
import { formatYears } from '../format'
import './ResultsList.css'

interface SiteListProps {
  features: ApparitionFeature[]
  selectedSlug: string | null
  onSelect: (slug: string) => void
}

/** Sites as buttons, oldest first. */
export function SiteList({ features, selectedSlug, onSelect }: SiteListProps) {
  const sorted = [...features].sort(
    (a, b) =>
      a.properties.startYear - b.properties.startYear ||
      a.properties.title.localeCompare(b.properties.title),
  )

  return (
    <ul className="site-list">
      {sorted.map(({ properties: site }) => (
        <li key={site.slug}>
          <button
            type="button"
            aria-current={site.slug === selectedSlug || undefined}
            onClick={() => onSelect(site.slug)}
          >
            <span className="site-list__title">{site.title}</span>
            <span className="site-list__meta">
              {site.place}, {site.country} · {formatYears(site.startYear, site.endYear)}
            </span>
          </button>
        </li>
      ))}
    </ul>
  )
}

/**
 * The matching sites as a plain list: a keyboard- and screen-reader-friendly
 * way to reach every site the map shows. Memoized because the full dataset
 * makes it long.
 */
export const ResultsList = memo(function ResultsList(props: SiteListProps) {
  const count = props.features.length
  return (
    <details className="results-list">
      <summary>
        {count} {count === 1 ? 'site' : 'sites'} match
      </summary>
      {count > 0 && <SiteList {...props} />}
    </details>
  )
})

import type { ApparitionFeature } from '../api/types'
import { formatYears } from '../format'
import './ResultsList.css'

interface ResultsListProps {
  features: ApparitionFeature[]
  selectedSlug: string | null
  onSelect: (slug: string) => void
}

/**
 * The matching sites as a plain list: a keyboard- and screen-reader-friendly
 * way to reach every site the map shows.
 */
export function ResultsList({ features, selectedSlug, onSelect }: ResultsListProps) {
  const sorted = [...features].sort(
    (a, b) =>
      a.properties.startYear - b.properties.startYear ||
      a.properties.title.localeCompare(b.properties.title),
  )

  return (
    <details className="results-list">
      <summary>
        {features.length} {features.length === 1 ? 'site' : 'sites'} match
      </summary>
      {sorted.length > 0 && (
        <ul>
          {sorted.map(({ properties: site }) => (
            <li key={site.slug}>
              <button
                type="button"
                aria-current={site.slug === selectedSlug || undefined}
                onClick={() => onSelect(site.slug)}
              >
                <span className="results-list__title">{site.title}</span>
                <span className="results-list__meta">
                  {site.place}, {site.country} · {formatYears(site.startYear, site.endYear)}
                </span>
              </button>
            </li>
          ))}
        </ul>
      )}
    </details>
  )
}

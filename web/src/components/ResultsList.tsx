import { memo, useId, useState } from 'react'
import { STATUS_META, statusSwatch } from '../api/status'
import type { ApparitionFeature } from '../api/types'
import { CopyLinkButton } from './CopyLinkButton'
import { formatYears } from '../format'
import './ResultsList.css'

/** How many sites are listed at first, and added by each "Show more". */
const PAGE_SIZE = 100

interface SiteListProps {
  features: ApparitionFeature[]
  selectedSlug: string | null
  onSelect: (slug: string) => void
}

/** Sites as buttons, oldest first, a page at a time. */
export function SiteList({ features, selectedSlug, onSelect }: SiteListProps) {
  // A new set of sites starts again from the first page.
  const [page, setPage] = useState({ features, shown: PAGE_SIZE })
  const shown = page.features === features ? page.shown : PAGE_SIZE

  const sorted = [...features].sort(
    (a, b) =>
      a.properties.startYear - b.properties.startYear ||
      a.properties.title.localeCompare(b.properties.title),
  )
  const remaining = sorted.length - shown

  return (
    <>
      <ul className="site-list">
        {sorted.slice(0, shown).map(({ properties: site }) => (
          <li key={site.slug}>
            <button
              type="button"
              aria-current={site.slug === selectedSlug || undefined}
              onClick={() => onSelect(site.slug)}
            >
              <span className="site-list__years">{formatYears(site.startYear, site.endYear)}</span>
              <span className="site-list__site">
                <span className="site-list__title">{site.title}</span>
                <span className="site-list__meta">
                  {site.title === site.place ? site.country : `${site.place}, ${site.country}`}
                </span>
              </span>
              <span
                className="swatch"
                style={{ backgroundColor: statusSwatch(site.approvalStatus) }}
                aria-hidden="true"
              />
              <span className="visually-hidden">{STATUS_META[site.approvalStatus]?.label}</span>
            </button>
          </li>
        ))}
      </ul>
      {remaining > 0 && (
        <button
          type="button"
          className="button button--secondary site-list__more"
          onClick={() => setPage({ features, shown: shown + PAGE_SIZE })}
        >
          Show {Math.min(PAGE_SIZE, remaining)} more
        </button>
      )}
    </>
  )
}

interface ResultsListProps extends SiteListProps {
  /** Query string of a link to these results, from `buildSearch`. */
  shareSearch: string
  /** Stands in for the count while there is nothing to count yet. */
  placeholder?: string
}

/**
 * The matching sites as a plain list: a keyboard- and screen-reader-friendly
 * way to reach every site the map shows. Memoized because it can be long.
 */
export const ResultsList = memo(function ResultsList({
  shareSearch,
  placeholder,
  ...props
}: ResultsListProps) {
  const headingId = useId()
  const count = props.features.length
  return (
    <section className="results-list" aria-labelledby={headingId}>
      <div className="results-list__head">
        <h2 id={headingId}>
          {placeholder ?? `${count.toLocaleString('en')} ${count === 1 ? 'site' : 'sites'}`}
        </h2>
        {!placeholder && (
          <CopyLinkButton search={shareSearch}>Copy link to this view</CopyLinkButton>
        )}
      </div>
      {count > 0 && <SiteList {...props} />}
    </section>
  )
})

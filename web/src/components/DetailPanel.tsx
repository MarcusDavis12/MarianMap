import { useEffect, useId, useRef } from 'react'
import { ApiError } from '../api/client'
import { useApparition } from '../api/queries'
import { STATUS_META } from '../api/status'
import type { ApparitionDetail } from '../api/types'
import { formatLocation, formatYears } from '../format'
import { EMPTY_FILTERS } from '../filters/filters'
import { buildSearch } from '../url/urlState'
import { CopyLinkButton } from './CopyLinkButton'
import './DetailPanel.css'

interface DetailPanelProps {
  slug: string
  onClose: () => void
}

/** Side drawer showing one apparition. Fetches its details by slug. */
export function DetailPanel({ slug, onClose }: DetailPanelProps) {
  const headingId = useId()
  const { data, error, isPending, refetch } = useApparition(slug)

  useEffect(() => {
    function onKeyDown(event: KeyboardEvent) {
      if (event.key === 'Escape') onClose()
    }
    document.addEventListener('keydown', onKeyDown)
    return () => document.removeEventListener('keydown', onKeyDown)
  }, [onClose])

  return (
    <aside className="detail-panel" aria-labelledby={headingId}>
      <button type="button" className="detail-panel__close" onClick={onClose}>
        <span aria-hidden="true">×</span>
        <span className="visually-hidden">Close details</span>
      </button>

      {isPending ? (
        <p id={headingId} className="detail-panel__message" role="status">
          Loading site details…
        </p>
      ) : error ? (
        <div className="detail-panel__message" role="alert">
          <p id={headingId}>
            {error instanceof ApiError && error.isNotFound
              ? 'This site could not be found.'
              : 'Could not load this site. Please try again.'}
          </p>
          {!(error instanceof ApiError && error.isNotFound) && (
            <button type="button" className="button" onClick={() => void refetch()}>
              Retry
            </button>
          )}
        </div>
      ) : (
        <ApparitionDetails apparition={data} headingId={headingId} />
      )}
    </aside>
  )
}

interface ApparitionDetailsProps {
  apparition: ApparitionDetail
  headingId: string
}

export function ApparitionDetails({ apparition, headingId }: ApparitionDetailsProps) {
  const headingRef = useRef<HTMLHeadingElement>(null)

  // Move focus into the drawer when a new site opens, so keyboard and screen
  // reader users land on its title.
  useEffect(() => {
    headingRef.current?.focus()
  }, [apparition.slug])

  // Names the site in the tab, bookmarks and the browser history.
  useEffect(() => {
    const before = document.title
    document.title = `${apparition.title} (${apparition.startYear}) – MarianMap`
    return () => {
      document.title = before
    }
  }, [apparition.title, apparition.startYear])

  const statusColor = STATUS_META[apparition.approvalStatus]?.color

  return (
    <article className="detail-panel__body">
      <h2 id={headingId} ref={headingRef} tabIndex={-1}>
        {apparition.title}
      </h2>

      <dl className="detail-panel__facts">
        <dt>Date</dt>
        <dd>{apparition.dateText ?? formatYears(apparition.startYear, apparition.endYear)}</dd>

        <dt>Location</dt>
        <dd>
          {formatLocation(apparition.place, apparition.region, apparition.country)}
          {apparition.approximate && (
            <span className="detail-panel__note">
              Approximate location: the map shows only the region or country
            </span>
          )}
        </dd>

        {apparition.visionaries.length > 0 && (
          <>
            <dt>{apparition.visionaries.length === 1 ? 'Visionary' : 'Visionaries'}</dt>
            <dd>
              <ul className="detail-panel__visionaries">
                {apparition.visionaries.map((name) => (
                  <li key={name}>{name}</li>
                ))}
              </ul>
            </dd>
          </>
        )}

        <dt>Approval status</dt>
        <dd>
          <span className="detail-panel__status">
            <span className="swatch" style={{ backgroundColor: statusColor }} aria-hidden="true" />
            {apparition.approvalStatusLabel}
          </span>
          {apparition.approvalNote && (
            <span className="detail-panel__note">{apparition.approvalNote}</span>
          )}
        </dd>
      </dl>

      {apparition.summary && <p className="detail-panel__summary">{apparition.summary}</p>}

      <a
        className="button detail-panel__source"
        href={apparition.sourceUrl}
        target="_blank"
        rel="noopener noreferrer"
      >
        Read more at The Miracle Hunter
        <span className="visually-hidden"> (opens in a new tab)</span>
      </a>
      <CopyLinkButton
        className="detail-panel__share"
        search={buildSearch({ filters: EMPTY_FILTERS, site: apparition.slug, view: 'map' })}
      >
        Copy link to this site
      </CopyLinkButton>
    </article>
  )
}

import { useEffect, useId, useRef, type CSSProperties } from 'react'
import { ApiError } from '../api/client'
import { useApparition } from '../api/queries'
import { STATUS_META, statusSwatch } from '../api/status'
import type { ApparitionDetail, ApparitionFeature, ApparitionProperties } from '../api/types'
import { EMPTY_FILTERS } from '../filters/filters'
import { formatLocation, formatYears } from '../format'
import { buildSearch } from '../url/urlState'
import { CopyLinkButton } from './CopyLinkButton'
import { NearbyNav } from './NearbyNav'
import { Sheet } from './Sheet'
import './DetailPanel.css'

interface DetailPanelProps {
  slug: string
  onClose: () => void
  /** The sites on the map, to step through by distance. */
  sites?: ApparitionFeature[]
  onSelect?: (slug: string) => void
}

/** Side drawer showing one apparition. Fetches its details by slug. */
export function DetailPanel({ slug, onClose, sites, onSelect }: DetailPanelProps) {
  const headingId = useId()
  const { data, error, refetch } = useApparition(slug)
  const known = sites?.find((site) => site.properties.slug === slug)?.properties
  const apparition = data ?? (known && previewOf(known))
  const notFound = error instanceof ApiError && error.isNotFound

  const progress = error ? (
    <div className="detail-panel__message" role="alert">
      <p id={apparition ? undefined : headingId}>
        {notFound
          ? 'This site could not be found.'
          : `Could not load ${apparition ? 'the rest of ' : ''}this site. Please try again.`}
      </p>
      {!notFound && (
        <button type="button" className="button" onClick={() => void refetch()}>
          Retry
        </button>
      )}
    </div>
  ) : (
    <p
      id={apparition ? undefined : headingId}
      className="detail-panel__message detail-panel__message--late"
      role="status"
    >
      Loading site details…
    </p>
  )

  return (
    <Sheet labelledBy={headingId} closeLabel="Close details" onClose={onClose}>
      {sites && onSelect && <NearbyNav slug={slug} sites={sites} onSelect={onSelect} />}
      {apparition && <ApparitionDetails apparition={apparition} headingId={headingId} />}
      {!data && progress}
    </Sheet>
  )
}

/** What the map already knows of a site, to show while the rest loads. */
function previewOf(site: ApparitionProperties): SiteDetails {
  return {
    ...site,
    dateText: null,
    region: null,
    visionaries: [],
    approvalStatusLabel: STATUS_META[site.approvalStatus].label,
    approvalNote: null,
    summary: null,
    sourceUrl: null,
  }
}

/** A site's details; the source is unknown until they have loaded. */
type SiteDetails = Omit<ApparitionDetail, 'lat' | 'lon' | 'sourceUrl'> & {
  sourceUrl: string | null
}

interface ApparitionDetailsProps {
  apparition: SiteDetails
  headingId: string
}

function ApparitionDetails({ apparition, headingId }: ApparitionDetailsProps) {
  const headingRef = useRef<HTMLHeadingElement>(null)

  // Move focus into the drawer when a new site opens, so keyboard and screen
  // reader users land on its title. Not while they step through nearby sites,
  // where the next press needs the same button.
  useEffect(() => {
    if (document.activeElement?.closest('.nearby-nav')) return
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

  return (
    <article className="detail-panel__body">
      <h2 id={headingId} ref={headingRef} tabIndex={-1}>
        {apparition.title}
      </h2>

      <div className="detail-panel__lead">
        <p>{apparition.dateText ?? formatYears(apparition.startYear, apparition.endYear)}</p>
        <p>{formatLocation(apparition.place, apparition.region, apparition.country)}</p>
        {apparition.approximate && (
          <p className="detail-panel__note">
            Approximate location: the map shows only the region or country
          </p>
        )}
      </div>

      <div
        className="detail-panel__status"
        style={{ '--status': statusSwatch(apparition.approvalStatus) } as CSSProperties}
      >
        <p className="detail-panel__status-label">
          <span className="swatch" aria-hidden="true" />
          <span className="visually-hidden">Approval status: </span>
          <span>{apparition.approvalStatusLabel}</span>
        </p>
        {apparition.approvalNote && <p>{apparition.approvalNote}</p>}
      </div>

      {apparition.visionaries.length > 0 && (
        <dl className="detail-panel__facts">
          <dt>{apparition.visionaries.length === 1 ? 'Visionary' : 'Visionaries'}</dt>
          <dd>
            <ul className="detail-panel__visionaries">
              {apparition.visionaries.map((name) => (
                <li key={name}>{name}</li>
              ))}
            </ul>
          </dd>
        </dl>
      )}

      {apparition.summary && <p className="detail-panel__summary">{apparition.summary}</p>}

      {apparition.sourceUrl && (
        <>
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
        </>
      )}
    </article>
  )
}

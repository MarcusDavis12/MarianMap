import { useEffect, useId, useRef } from 'react'
import type { ApparitionFeature } from '../api/types'
import { useEscapeKey } from '../hooks/useEscapeKey'
import { SiteList } from './ResultsList'

interface SitePickerProps {
  features: ApparitionFeature[]
  onSelect: (slug: string) => void
  onClose: () => void
}

/** Lists the sites that share one spot on the map, so each can be opened. */
export function SitePicker({ features, onSelect, onClose }: SitePickerProps) {
  const headingId = useId()
  const headingRef = useRef<HTMLHeadingElement>(null)

  useEscapeKey(onClose)

  useEffect(() => {
    headingRef.current?.focus()
  }, [features])

  return (
    <aside className="detail-panel" aria-labelledby={headingId}>
      <button type="button" className="detail-panel__close" onClick={onClose}>
        <span aria-hidden="true">×</span>
        <span className="visually-hidden">Close list</span>
      </button>
      <div className="detail-panel__body">
        <h2 id={headingId} ref={headingRef} tabIndex={-1}>
          {features.length} sites at this spot
        </h2>
        <SiteList features={features} selectedSlug={null} onSelect={onSelect} />
      </div>
    </aside>
  )
}

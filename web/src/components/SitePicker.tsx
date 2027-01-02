import { useEffect, useId, useRef } from 'react'
import type { ApparitionFeature } from '../api/types'
import { SiteList } from './ResultsList'
import { Sheet } from './Sheet'

interface SitePickerProps {
  features: ApparitionFeature[]
  onSelect: (slug: string) => void
  onClose: () => void
}

/** Lists the sites that share one spot on the map, so each can be opened. */
export function SitePicker({ features, onSelect, onClose }: SitePickerProps) {
  const headingId = useId()
  const headingRef = useRef<HTMLHeadingElement>(null)

  useEffect(() => {
    headingRef.current?.focus()
  }, [features])

  return (
    <Sheet labelledBy={headingId} closeLabel="Close list" onClose={onClose}>
      <div className="detail-panel__body">
        <h2 id={headingId} ref={headingRef} tabIndex={-1}>
          {features.length} sites at this spot
        </h2>
        <SiteList features={features} selectedSlug={null} onSelect={onSelect} />
      </div>
    </Sheet>
  )
}

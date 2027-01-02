import { useMemo, useState } from 'react'
import type { ApparitionFeature } from '../api/types'
import { describeDistance, sitesByDistance } from '../map/nearby'
import './NearbyNav.css'

interface NearbyNavProps {
  slug: string
  /** The sites on the map, so that stepping keeps to the filters. */
  sites: ApparitionFeature[]
  onSelect: (slug: string) => void
}

/**
 * Steps outwards from the site that was opened, nearest first. Measuring from
 * there, not from each site in turn, keeps it from going back and forth
 * between two neighbours.
 */
export function NearbyNav({ slug, sites, onSelect }: NearbyNavProps) {
  const [walk, setWalk] = useState({ start: slug, at: slug })
  // Opened some other way than by these buttons: a new walk starts there.
  if (walk.at !== slug) setWalk({ start: slug, at: slug })

  const nearby = useMemo(() => sitesByDistance(sites, walk.start), [sites, walk.start])
  const index = nearby.findIndex(({ feature }) => feature.properties.slug === slug)
  if (index === -1 || nearby.length < 2) return null

  function step(by: 1 | -1) {
    const target = nearby[index + by]?.feature.properties.slug
    if (!target) return
    setWalk({ start: walk.start, at: target })
    onSelect(target)
  }

  const { feature, km } = nearby[index]
  const describe = (label: string, by: 1 | -1) => {
    const title = nearby[index + by]?.feature.properties.title
    return title ? `${label}: ${title}` : label
  }

  return (
    <nav className="nearby-nav" aria-label="Nearby sites">
      {/* Not `disabled`, which would drop the keyboard focus at either end. */}
      <button
        type="button"
        aria-label={describe('Previous', -1)}
        aria-disabled={index === 0}
        onClick={() => step(-1)}
      >
        <span className="nearby-nav__arrow" aria-hidden="true" />
      </button>
      <button
        type="button"
        aria-label={describe('Next nearest', 1)}
        aria-disabled={index === nearby.length - 1}
        onClick={() => step(1)}
      >
        Next nearest
        <span className="nearby-nav__arrow nearby-nav__arrow--next" aria-hidden="true" />
      </button>
      <p className="nearby-nav__distance" role="status">
        {index > 0 && (
          <>
            <span className="visually-hidden">{feature.properties.title}, </span>
            {describeDistance(km, nearby[0].feature.properties.place)}
          </>
        )}
      </p>
    </nav>
  )
}

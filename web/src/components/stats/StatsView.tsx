import { useId, useMemo, useRef } from 'react'
import type { ApparitionFeature } from '../../api/types'
import type { Filters } from '../../filters/filters'
import { Explorer } from './Explorer'
import { Findings } from './Findings'
import './StatsView.css'

interface StatsViewProps {
  /** The sites matching every filter, as shown on the map. */
  features: ApparitionFeature[]
  /** Every site in the dataset; undefined until loaded. */
  everything: ApparitionFeature[] | undefined
  loadingEverything?: boolean
  filters: Filters
  /** Applies filters and shows their sites on the map. */
  onExplore: (filters: Filters) => void
}

const NO_FEATURES: ApparitionFeature[] = []

/** What the whole dataset shows, then counts that follow the filters. */
export function StatsView({
  features,
  everything = NO_FEATURES,
  loadingEverything = false,
  filters,
  onExplore,
}: StatsViewProps) {
  const headingId = useId()
  const explorer = useRef<HTMLDivElement>(null)
  const sites = useMemo(() => features.map((feature) => feature.properties), [features])
  const allSites = useMemo(() => everything.map((feature) => feature.properties), [everything])

  function jumpToExplorer() {
    explorer.current?.scrollIntoView()
    explorer.current?.querySelector<HTMLElement>('h3')?.focus({ preventScroll: true })
  }

  return (
    <section className="stats" aria-labelledby={headingId}>
      <div className="stats__inner">
        <header className="stats__head">
          <h2 id={headingId}>Statistics</h2>
          <button type="button" className="link-button" onClick={jumpToExplorer}>
            Skip to the numbers for your filters
          </button>
        </header>
        {loadingEverything && (
          <p className="stats__intro" role="status">
            Loading what the records show…
          </p>
        )}
        <Findings sites={allSites} onExplore={onExplore} />
        <div ref={explorer}>
          <Explorer sites={sites} filters={filters} onExplore={onExplore} />
        </div>
      </div>
    </section>
  )
}

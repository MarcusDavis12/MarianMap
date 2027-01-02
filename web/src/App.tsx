import { useCallback, useMemo, useState } from 'react'
import { API_URL, USE_MOCKS } from './api/defaultClient'
import { useApparitions, useFilterOptions } from './api/queries'
import type { ApparitionCollection, ApparitionFeature } from './api/types'
import { Credits } from './components/Credits'
import { DetailPanel } from './components/DetailPanel'
import { FilterPanel } from './components/FilterPanel'
import { MapLegend } from './components/MapLegend'
import { MapStatus } from './components/MapStatus'
import { densitySites } from './components/mapLayers'
import { MapView } from './components/MapView'
import { ResultsList } from './components/ResultsList'
import { SitePicker } from './components/SitePicker'
import { StatsView } from './components/stats/StatsView'
import { ThemeSwitch } from './components/ThemeSwitch'
import { Timeline } from './components/Timeline'
import {
  EMPTY_FILTERS,
  hasActiveFilters,
  isWithinYears,
  isYearRangeInverted,
  toApparitionQuery,
  type Filters,
} from './filters/filters'
import { useDebouncedValue } from './hooks/useDebouncedValue'
import type { YearRange } from './timeline/usePlayback'
import { buildSearch, parseSearch, type UrlState, type View } from './url/urlState'
import { useUrlSync } from './url/useUrlSync'
import './App.css'

const NO_FEATURES: ApparitionFeature[] = []
/** The same query as an unfiltered map, so the two share one request. */
const EVERYTHING = toApparitionQuery(EMPTY_FILTERS)

/** How long filter edits (typing a search or a year) settle before they apply. */
const FILTER_DEBOUNCE_MS = 300

function App() {
  const [initial] = useState(() => parseSearch(window.location.search))
  const [filters, setFilters] = useState<Filters>(initial.filters)
  const [selectedSlug, setSelectedSlug] = useState(initial.site)
  // Sites sharing one map spot, listed until one is chosen elsewhere or closed.
  const [groupSlugs, setGroupSlugs] = useState<string[]>([])
  const [sidebarOpen, setSidebarOpen] = useState(false)
  const [near, setNear] = useState(false)
  const [view, setView] = useState<View>(initial.view)
  // Raised to have the map move to the sites on it once they have loaded.
  const [fitRequest, setFitRequest] = useState(0)

  // Years typed in the form wait for the rest of the number; years set by the
  // timeline or a link apply at once.
  const [yearsFromTimeline, setYearsFromTimeline] = useState(false)

  const { from, to, countries, statuses, q } = filters
  const wantedQuery = useMemo(
    () => toApparitionQuery({ countries, statuses, q }),
    [countries, statuses, q],
  )
  const query = useDebouncedValue(wantedQuery, FILTER_DEBOUNCE_MS)

  // The address always describes what is on screen, so it can be shared.
  const restore = useCallback((state: UrlState) => {
    setYearsFromTimeline(true)
    setFilters(state.filters)
    setSelectedSlug(state.site)
    setView(state.view)
    setGroupSlugs([])
    setSidebarOpen(false)
  }, [])
  useUrlSync({ filters, site: selectedSlug, view }, restore)

  const typedYears = useMemo(() => ({ from, to }), [from, to])
  const settledYears = useDebouncedValue(typedYears, FILTER_DEBOUNCE_MS)
  const years = yearsFromTimeline ? typedYears : settledYears

  const apparitions = useApparitions(query)
  const upToDate = query === wantedQuery && apparitions.isSuccess && !apparitions.isPlaceholderData
  const filterOptions = useFilterOptions()
  // The findings describe the whole dataset, so filters must not touch them.
  const everything = useApparitions(EVERYTHING, { enabled: view === 'stats' })

  // Sites of every year feed the timeline; the map and list get the chosen ones.
  const allFeatures = apparitions.data?.features ?? NO_FEATURES
  const shown = useMemo<ApparitionCollection>(
    () => ({
      type: 'FeatureCollection',
      features: isYearRangeInverted(years)
        ? NO_FEATURES
        : allFeatures.filter((f) => isWithinYears(f.properties, years)),
    }),
    [allFeatures, years],
  )
  const features = shown.features
  const dense = useMemo(() => densitySites(features).length > 0, [features])
  const group = useMemo(
    () => features.filter((f) => groupSlugs.includes(f.properties.slug)),
    [features, groupSlugs],
  )

  const changeFilters = useCallback((next: Filters) => {
    setYearsFromTimeline(false)
    setFilters(next)
  }, [])
  const changeYears = useCallback((range: YearRange) => {
    setYearsFromTimeline(true)
    setFilters((current) => ({ ...current, ...range }))
  }, [])
  const explore = useCallback((next: Filters) => {
    setYearsFromTimeline(true)
    setFilters(next)
    setSelectedSlug(null)
    setGroupSlugs([])
    setFitRequest((count) => count + 1)
    setView('map')
  }, [])
  const closeGroup = useCallback(() => setGroupSlugs([]), [])
  const selectFromMap = useCallback((slug: string) => {
    setGroupSlugs([])
    setSelectedSlug(slug)
  }, [])
  const openGroup = useCallback((slugs: string[]) => {
    setSelectedSlug(null)
    setGroupSlugs(slugs)
  }, [])
  const closeDetails = useCallback(() => setSelectedSlug(null), [])
  const selectFromList = useCallback((slug: string) => {
    setGroupSlugs([])
    setSelectedSlug(slug)
    setSidebarOpen(false)
    setView('map')
  }, [])

  return (
    <div className="app">
      <header className="app-header">
        <h1>MarianMap</h1>
        <p className="app-header__tagline">Marian apparitions through the centuries</p>
        {USE_MOCKS && <span className="app-header__badge">Demo data</span>}
        <nav className="app-header__views" aria-label="Views">
          {(['map', 'stats'] as const).map((name) => (
            <button
              key={name}
              type="button"
              aria-current={view === name ? 'page' : undefined}
              onClick={() => {
                setView(name)
                setSidebarOpen(false)
              }}
            >
              {name === 'map' ? 'Map' : 'Stats'}
            </button>
          ))}
        </nav>
        <ThemeSwitch />
        <button
          type="button"
          className="button app-header__toggle"
          aria-expanded={sidebarOpen}
          aria-controls="sidebar"
          onClick={() => setSidebarOpen((open) => !open)}
        >
          {sidebarOpen ? 'Done' : 'Filters'}
        </button>
      </header>

      <aside
        id="sidebar"
        className="sidebar"
        data-open={sidebarOpen}
        aria-label="Filters and results"
      >
        <FilterPanel
          filters={filters}
          onChange={changeFilters}
          options={filterOptions.data}
          optionsError={filterOptions.isError}
        />
        <ResultsList
          features={features}
          selectedSlug={selectedSlug}
          onSelect={selectFromList}
          shareSearch={buildSearch({ filters, site: null, view })}
          placeholder={
            apparitions.data ? undefined : apparitions.isError ? 'Sites not loaded' : 'Loading sites…'
          }
        />
        <Credits />
      </aside>

      <main className="map-column">
        <div className="map-area">
          {/* The map stays mounted behind the statistics to keep its position. */}
          <div className="map-layer" inert={view !== 'map'}>
            <MapView
              data={shown}
              selectedSlug={selectedSlug}
              fitRequest={upToDate ? fitRequest : 0}
              onSelect={selectFromMap}
              onSelectGroup={openGroup}
              onNearChange={setNear}
            />
            {apparitions.data && <MapLegend density={dense && !near} />}
            {selectedSlug ? (
              <DetailPanel
                slug={selectedSlug}
                onClose={closeDetails}
                sites={features}
                onSelect={setSelectedSlug}
              />
            ) : (
              group.length > 0 && (
                <SitePicker features={group} onSelect={setSelectedSlug} onClose={closeGroup} />
              )
            )}
          </div>
          {view === 'stats' && apparitions.data && (
            <StatsView
              features={features}
              everything={everything.data?.features}
              loadingEverything={everything.isPending}
              filters={filters}
              onExplore={explore}
            />
          )}
          <MapStatus
            isPending={apparitions.isPending}
            isFetching={apparitions.isFetching}
            error={apparitions.error}
            resultCount={apparitions.data && features.length}
            apiUrl={API_URL}
            onRetry={() => void apparitions.refetch()}
            onReset={hasActiveFilters(filters) ? () => changeFilters(EMPTY_FILTERS) : undefined}
          />
        </div>
        <Timeline
          features={allFeatures}
          lastYear={filterOptions.data?.yearRange?.max}
          range={typedYears}
          onChange={changeYears}
        />
      </main>
    </div>
  )
}

export default App

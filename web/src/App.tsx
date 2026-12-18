import { useCallback, useMemo, useState } from 'react'
import { API_URL, USE_MOCKS } from './api/defaultClient'
import { useApparitions, useFilterOptions } from './api/queries'
import { Credits } from './components/Credits'
import { DetailPanel } from './components/DetailPanel'
import { FilterPanel } from './components/FilterPanel'
import { MapLegend } from './components/MapLegend'
import { MapStatus } from './components/MapStatus'
import { MapView } from './components/MapView'
import { ResultsList } from './components/ResultsList'
import { EMPTY_FILTERS, toApparitionQuery, type Filters } from './filters/filters'
import { useDebouncedValue } from './hooks/useDebouncedValue'
import './App.css'

/** How long filter edits (typing a search or a year) settle before refetching. */
const FILTER_DEBOUNCE_MS = 300

function App() {
  const [filters, setFilters] = useState<Filters>(EMPTY_FILTERS)
  const [selectedSlug, setSelectedSlug] = useState<string | null>(null)
  const [sidebarOpen, setSidebarOpen] = useState(false)

  const debouncedFilters = useDebouncedValue(filters, FILTER_DEBOUNCE_MS)
  const query = useMemo(() => toApparitionQuery(debouncedFilters), [debouncedFilters])

  const apparitions = useApparitions(query)
  const filterOptions = useFilterOptions()

  const closeDetails = useCallback(() => setSelectedSlug(null), [])
  const selectFromList = useCallback((slug: string) => {
    setSelectedSlug(slug)
    setSidebarOpen(false)
  }, [])

  return (
    <div className="app">
      <header className="app-header">
        <h1>MarianMap</h1>
        <p className="app-header__tagline">Five centuries of Marian apparitions</p>
        {USE_MOCKS && <span className="app-header__badge">Demo data</span>}
        <button
          type="button"
          className="button app-header__toggle"
          aria-expanded={sidebarOpen}
          aria-controls="sidebar"
          onClick={() => setSidebarOpen((open) => !open)}
        >
          {sidebarOpen ? 'Show map' : 'Filters'}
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
          onChange={setFilters}
          options={filterOptions.data}
          optionsError={filterOptions.isError}
        />
        <ResultsList
          features={apparitions.data?.features ?? []}
          selectedSlug={selectedSlug}
          onSelect={selectFromList}
        />
        <Credits />
      </aside>

      <main className="map-area">
        <MapView data={apparitions.data} selectedSlug={selectedSlug} onSelect={setSelectedSlug} />
        <MapLegend />
        <MapStatus
          isPending={apparitions.isPending}
          isFetching={apparitions.isFetching}
          error={apparitions.error}
          resultCount={apparitions.data?.features.length}
          apiUrl={API_URL}
          onRetry={() => void apparitions.refetch()}
        />
        {selectedSlug && <DetailPanel slug={selectedSlug} onClose={closeDetails} />}
      </main>
    </div>
  )
}

export default App

import { useId, useState, type ChangeEvent, type ReactNode } from 'react'
import { statusSwatch } from '../api/status'
import { APPROVAL_STATUSES, type FilterOptions } from '../api/types'
import {
  EMPTY_FILTERS,
  hasActiveFilters,
  isYearRangeInverted,
  toggle,
  type Filters,
} from '../filters/filters'
import './FilterPanel.css'

interface FilterPanelProps {
  filters: Filters
  onChange: (filters: Filters) => void
  /** Choices from `/api/filters`; undefined while loading or on error. */
  options: FilterOptions | undefined
  optionsError?: boolean
}

function parseYear(event: ChangeEvent<HTMLInputElement>): number | null {
  const { value, valueAsNumber } = event.target
  return value === '' || Number.isNaN(valueAsNumber) ? null : Math.trunc(valueAsNumber)
}

/** Lower-cases and strips accents, so "cote" finds "Côte d'Ivoire". */
function foldText(text: string): string {
  return text.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase()
}

/** Says what the years are limited to, if anything. */
function describeYears({ from, to }: Pick<Filters, 'from' | 'to'>): string {
  if (from === null && to === null) return 'Any'
  if (to === null) return `From ${from}`
  if (from === null) return `Until ${to}`
  return from === to ? String(from) : `${from} to ${to}`
}

interface FilterGroupProps {
  title: string
  /** What is chosen, readable while the group is closed. */
  value: string
  children: ReactNode
}

/** One filter, closed to a single line so the results stay in reach. */
function FilterGroup({ title, value, children }: FilterGroupProps) {
  return (
    <details className="filter-panel__group">
      <summary>
        <span className="filter-panel__summary-title">{title}</span>
        <span className="filter-panel__summary-value">{value}</span>
      </summary>
      <div role="group" aria-label={title}>
        {children}
      </div>
    </details>
  )
}

export function FilterPanel({ filters, onChange, options, optionsError = false }: FilterPanelProps) {
  const id = useId()
  const update = (patch: Partial<Filters>) => onChange({ ...filters, ...patch })

  const [countryText, setCountryText] = useState('')

  const yearRange = options?.yearRange
  const yearsInverted = isYearRangeInverted(filters)
  const statuses = [...(options?.statuses ?? [])].sort(
    (a, b) => APPROVAL_STATUSES.indexOf(a.value) - APPROVAL_STATUSES.indexOf(b.value),
  )

  const countries = options?.countries ?? []
  const needle = foldText(countryText.trim())
  const shownCountries = countries.filter((country) => foldText(country.name).includes(needle))
  const chosenStatuses = statuses
    .filter((status) => filters.statuses.includes(status.value))
    .map((status) => status.label)
  const chosenCountries = countries
    .filter((country) => filters.countries.includes(country.code))
    .map((country) => country.name)

  return (
    <form className="filter-panel" role="search" onSubmit={(event) => event.preventDefault()}>
      <div className="filter-panel__field">
        <div className="filter-panel__head">
          <label htmlFor={`${id}-q`}>Search</label>
          <button
            type="button"
            className="link-button"
            disabled={!hasActiveFilters(filters)}
            onClick={() => {
              setCountryText('')
              onChange(EMPTY_FILTERS)
            }}
          >
            Reset filters
          </button>
        </div>
        <input
          id={`${id}-q`}
          type="search"
          placeholder="Site, place or country"
          value={filters.q}
          onChange={(event) => update({ q: event.target.value })}
        />
      </div>

      <div className="filter-panel__groups">
        <FilterGroup title="Years" value={describeYears(filters)}>
          <div className="filter-panel__years">
            <label>
              From
              <input
                type="number"
                inputMode="numeric"
                min={yearRange?.min}
                max={yearRange?.max}
                placeholder={yearRange ? String(yearRange.min) : undefined}
                value={filters.from ?? ''}
                aria-invalid={yearsInverted || undefined}
                aria-describedby={yearsInverted ? `${id}-years-error` : undefined}
                onChange={(event) => update({ from: parseYear(event) })}
              />
            </label>
            <label>
              To
              <input
                type="number"
                inputMode="numeric"
                min={yearRange?.min}
                max={yearRange?.max}
                placeholder={yearRange ? String(yearRange.max) : undefined}
                value={filters.to ?? ''}
                aria-invalid={yearsInverted || undefined}
                aria-describedby={yearsInverted ? `${id}-years-error` : undefined}
                onChange={(event) => update({ to: parseYear(event) })}
              />
            </label>
          </div>
        </FilterGroup>
        {yearsInverted && (
          <p id={`${id}-years-error`} className="filter-panel__error" role="alert">
            “From” must not be later than “To”.
          </p>
        )}
        {optionsError && (
          <p className="filter-panel__notice" role="status">
            Country and status filters are unavailable right now.
          </p>
        )}

        {statuses.length > 0 && (
          <FilterGroup title="Approval status" value={chosenStatuses.join(', ') || 'Any'}>
            <ul className="filter-panel__options">
              {statuses.map((status) => (
                <li key={status.value}>
                  <label className="filter-panel__check">
                    <input
                      type="checkbox"
                      checked={filters.statuses.includes(status.value)}
                      onChange={() => update({ statuses: toggle(filters.statuses, status.value) })}
                    />
                    <span
                      className="swatch"
                      style={{ backgroundColor: statusSwatch(status.value) }}
                      aria-hidden="true"
                    />
                    <span className="filter-panel__label">{status.label}</span>
                    <span className="filter-panel__count">
                      {status.count}
                      <span className="visually-hidden"> sites</span>
                    </span>
                  </label>
                </li>
              ))}
            </ul>
          </FilterGroup>
        )}

        {countries.length > 0 && (
          <FilterGroup
            title="Country"
            value={chosenCountries.join(', ') || `All ${countries.length}`}
          >
            <input
              type="search"
              aria-label="Find a country"
              placeholder="Find a country"
              value={countryText}
              onChange={(event) => setCountryText(event.target.value)}
            />
            {shownCountries.length > 0 ? (
              <ul className="filter-panel__options filter-panel__options--scroll" aria-label="Countries">
                {shownCountries.map((country) => (
                  <li key={country.code}>
                    <label className="filter-panel__check">
                      <input
                        type="checkbox"
                        checked={filters.countries.includes(country.code)}
                        onChange={() =>
                          update({ countries: toggle(filters.countries, country.code) })
                        }
                      />
                      <span className="filter-panel__label">{country.name}</span>
                      <span className="filter-panel__count">
                        {country.count}
                        <span className="visually-hidden"> sites</span>
                      </span>
                    </label>
                  </li>
                ))}
              </ul>
            ) : (
              <p className="filter-panel__notice" role="status">
                No country matches “{countryText.trim()}”.
              </p>
            )}
          </FilterGroup>
        )}
      </div>
    </form>
  )
}

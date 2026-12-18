import { useId, type ChangeEvent } from 'react'
import { STATUS_META } from '../api/status'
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

export function FilterPanel({ filters, onChange, options, optionsError = false }: FilterPanelProps) {
  const id = useId()
  const update = (patch: Partial<Filters>) => onChange({ ...filters, ...patch })

  const yearRange = options?.yearRange
  const yearsInverted = isYearRangeInverted(filters)
  const statuses = [...(options?.statuses ?? [])].sort(
    (a, b) => APPROVAL_STATUSES.indexOf(a.value) - APPROVAL_STATUSES.indexOf(b.value),
  )

  return (
    <form className="filter-panel" role="search" onSubmit={(event) => event.preventDefault()}>
      <div className="filter-panel__field">
        <label htmlFor={`${id}-q`}>Search</label>
        <input
          id={`${id}-q`}
          type="search"
          placeholder="Site, place or country"
          value={filters.q}
          onChange={(event) => update({ q: event.target.value })}
        />
      </div>

      <fieldset className="filter-panel__group">
        <legend>Years</legend>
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
        {yearsInverted && (
          <p id={`${id}-years-error`} className="filter-panel__error" role="alert">
            “From” must not be later than “To”.
          </p>
        )}
      </fieldset>

      {optionsError && (
        <p className="filter-panel__notice" role="status">
          Country and status filters are unavailable right now.
        </p>
      )}

      {statuses.length > 0 && (
        <fieldset className="filter-panel__group">
          <legend>Approval status</legend>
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
                    style={{ backgroundColor: STATUS_META[status.value]?.color }}
                    aria-hidden="true"
                  />
                  <span className="filter-panel__label">{status.label}</span>
                  <span className="filter-panel__count">{status.count}<span className="visually-hidden"> sites</span></span>
                </label>
              </li>
            ))}
          </ul>
        </fieldset>
      )}

      {options && options.countries.length > 0 && (
        <fieldset className="filter-panel__group">
          <legend>Country</legend>
          <ul className="filter-panel__options filter-panel__options--scroll">
            {options.countries.map((country) => (
              <li key={country.code}>
                <label className="filter-panel__check">
                  <input
                    type="checkbox"
                    checked={filters.countries.includes(country.code)}
                    onChange={() => update({ countries: toggle(filters.countries, country.code) })}
                  />
                  <span className="filter-panel__label">{country.name}</span>
                  <span className="filter-panel__count">{country.count}<span className="visually-hidden"> sites</span></span>
                </label>
              </li>
            ))}
          </ul>
        </fieldset>
      )}

      <button
        type="button"
        className="button button--secondary"
        disabled={!hasActiveFilters(filters)}
        onClick={() => onChange(EMPTY_FILTERS)}
      >
        Reset filters
      </button>
    </form>
  )
}

import type { MouseEvent } from 'react'
import { STATUS_META, statusSwatch } from '../api/status'
import type { FilterOptions } from '../api/types'
import { describeYears, toggle, type Filters } from '../filters/filters'
import './ActiveFilters.css'

interface ActiveFiltersProps {
  filters: Filters
  onChange: (filters: Filters) => void
  onReset: () => void
  countries: FilterOptions['countries']
}

interface Chip {
  key: string
  label: string
  color?: string
  without: Partial<Filters>
}

/**
 * What limits the results, each with a button to remove it. The search text
 * is left out: it is always in view, in its own box.
 */
export function ActiveFilters({ filters, onChange, onReset, countries }: ActiveFiltersProps) {
  const chips: Chip[] = [
    ...filters.statuses.map((status) => ({
      key: status,
      label: STATUS_META[status].label,
      color: statusSwatch(status),
      without: { statuses: toggle(filters.statuses, status) },
    })),
    ...filters.countries.map((code) => ({
      key: code,
      label: countries.find((country) => country.code === code)?.name ?? code,
      without: { countries: toggle(filters.countries, code) },
    })),
  ]
  if (filters.from !== null || filters.to !== null) {
    chips.unshift({
      key: 'years',
      label: describeYears(filters),
      without: { from: null, to: null },
    })
  }

  function remove(event: MouseEvent<HTMLButtonElement>, chip: Chip) {
    // Keyboard users stay in the list; the last item is always the reset button.
    const item = event.currentTarget.closest('li')
    item?.nextElementSibling?.querySelector('button')?.focus()
    onChange({ ...filters, ...chip.without })
  }

  return (
    <ul className="active-filters" aria-label="Active filters">
      {chips.map((chip) => (
        <li key={chip.key}>
          <button
            type="button"
            className="chip"
            aria-label={`Remove ${chip.label}`}
            onClick={(event) => remove(event, chip)}
          >
            {chip.color && (
              <span
                className="swatch"
                style={{ backgroundColor: chip.color }}
                aria-hidden="true"
              />
            )}
            <span className="chip__label">{chip.label}</span>
            <span className="chip__remove" aria-hidden="true">
              ×
            </span>
          </button>
        </li>
      ))}
      <li>
        <button type="button" className="link-button" onClick={onReset}>
          Reset filters
        </button>
      </li>
    </ul>
  )
}

import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { useState } from 'react'
import { describe, expect, it, vi } from 'vitest'
import type { FilterOptions } from '../api/types'
import { EMPTY_FILTERS, type Filters } from '../filters/filters'
import { FilterPanel } from './FilterPanel'

const options: FilterOptions = {
  countries: [
    { code: 'FR', name: 'France', count: 12 },
    { code: 'PT', name: 'Portugal', count: 3 },
  ],
  statuses: [
    { value: 'bishop', label: 'Approved by local bishop', count: 20 },
    { value: 'vatican', label: 'Vatican approved', count: 16 },
  ],
  yearRange: { min: 1531, max: 2024 },
}

/** Renders the panel with real state so edits accumulate like in the app. */
function renderPanel(initial: Filters = EMPTY_FILTERS) {
  const onChange = vi.fn()
  function Harness() {
    const [filters, setFilters] = useState(initial)
    return (
      <FilterPanel
        filters={filters}
        options={options}
        onChange={(next) => {
          onChange(next)
          setFilters(next)
        }}
      />
    )
  }
  render(<Harness />)
  return { onChange, user: userEvent.setup() }
}

const lastCall = (fn: ReturnType<typeof vi.fn>) => fn.mock.calls.at(-1)?.[0] as Filters

describe('FilterPanel', () => {
  it('renders statuses in contract order and countries with counts', () => {
    renderPanel()

    const statusBoxes = screen.getAllByRole('checkbox', { name: /approved/i })
    expect(statusBoxes.map((box) => box.closest('label')?.textContent)).toEqual([
      'Vatican approved16 sites',
      'Approved by local bishop20 sites',
    ])
    expect(screen.getByRole('checkbox', { name: /France/ })).toBeInTheDocument()
    expect(screen.getByRole('checkbox', { name: /Portugal/ })).toBeInTheDocument()
  })

  it('uses the year range from /api/filters as bounds and placeholders', () => {
    renderPanel()

    const from = screen.getByRole('spinbutton', { name: 'From' })
    const to = screen.getByRole('spinbutton', { name: 'To' })
    expect(from).toHaveAttribute('placeholder', '1531')
    expect(from).toHaveAttribute('min', '1531')
    expect(to).toHaveAttribute('placeholder', '2024')
    expect(to).toHaveAttribute('max', '2024')
  })

  it('reports search text, years, countries and statuses', async () => {
    const { onChange, user } = renderPanel()

    await user.type(screen.getByRole('searchbox', { name: 'Search' }), 'fatima')
    await user.type(screen.getByRole('spinbutton', { name: 'From' }), '1900')
    await user.type(screen.getByRole('spinbutton', { name: 'To' }), '1950')
    await user.click(screen.getByRole('checkbox', { name: /Portugal/ }))
    await user.click(screen.getByRole('checkbox', { name: /Vatican approved/ }))

    expect(lastCall(onChange)).toEqual({
      q: 'fatima',
      from: 1900,
      to: 1950,
      countries: ['PT'],
      statuses: ['vatican'],
    })
  })

  it('clears a year when its input is emptied', async () => {
    const { onChange, user } = renderPanel({ ...EMPTY_FILTERS, from: 1800 })

    await user.clear(screen.getByRole('spinbutton', { name: 'From' }))
    expect(lastCall(onChange).from).toBeNull()
  })

  it('unchecking a selected option removes it', async () => {
    const { onChange, user } = renderPanel({ ...EMPTY_FILTERS, countries: ['FR', 'PT'] })

    await user.click(screen.getByRole('checkbox', { name: /France/ }))
    expect(lastCall(onChange).countries).toEqual(['PT'])
  })

  it('narrows the country list by name, ignoring accents and case', async () => {
    const { user } = renderPanel()

    await user.click(screen.getByText('Country'))
    await user.type(screen.getByRole('searchbox', { name: 'Find a country' }), 'PÓRT')
    expect(screen.getByRole('checkbox', { name: /Portugal/ })).toBeInTheDocument()
    expect(screen.queryByRole('checkbox', { name: /France/ })).not.toBeInTheDocument()

    await user.type(screen.getByRole('searchbox', { name: 'Find a country' }), 'x')
    expect(screen.getByRole('status')).toHaveTextContent('No country matches')
  })

  it('says what is chosen while the filters are closed', () => {
    renderPanel({ ...EMPTY_FILTERS, from: 1900, countries: ['FR', 'PT'] })
    expect(screen.getAllByText('From 1900')[0]).toBeVisible()
    expect(screen.getByText('2 chosen')).toBeVisible()
    expect(screen.getByText('Any')).toBeVisible()
  })

  it('flags an inverted year range', () => {
    renderPanel({ ...EMPTY_FILTERS, from: 1950, to: 1900 })

    expect(screen.getByRole('alert')).toHaveTextContent('must not be later')
    expect(screen.getByRole('spinbutton', { name: 'From' })).toHaveAttribute('aria-invalid', 'true')
  })

  it('resets every filter', async () => {
    const { onChange, user } = renderPanel({ ...EMPTY_FILTERS, q: 'knock', statuses: ['bishop'] })

    await user.click(screen.getByRole('button', { name: 'Reset filters' }))
    expect(lastCall(onChange)).toEqual(EMPTY_FILTERS)
    expect(screen.queryByRole('button', { name: 'Reset filters' })).not.toBeInTheDocument()
    expect(screen.getByRole('search')).toHaveFocus()
  })

  it('removes one filter at a time, keeping the keyboard in the list', async () => {
    const { onChange, user } = renderPanel({
      ...EMPTY_FILTERS,
      from: 1900,
      to: 1950,
      countries: ['FR'],
      statuses: ['bishop'],
    })

    await user.click(screen.getByRole('button', { name: 'Remove 1900 to 1950' }))
    expect(lastCall(onChange)).toMatchObject({ from: null, to: null, countries: ['FR'] })
    expect(screen.getByRole('button', { name: 'Remove Approved by local bishop' })).toHaveFocus()

    await user.keyboard('{Enter}')
    expect(lastCall(onChange)).toEqual({ ...EMPTY_FILTERS, countries: ['FR'] })

    await user.keyboard('{Enter}')
    expect(lastCall(onChange)).toEqual(EMPTY_FILTERS)
    expect(screen.getByRole('search')).toHaveFocus()
  })

  it('explains when filter options failed to load', () => {
    render(
      <FilterPanel filters={EMPTY_FILTERS} onChange={() => {}} options={undefined} optionsError />,
    )
    expect(screen.getByRole('status')).toHaveTextContent('unavailable')
    expect(screen.getByRole('searchbox', { name: 'Search' })).toBeEnabled()
  })
})

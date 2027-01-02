import { render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, it, vi } from 'vitest'
import type { ApparitionFeature, ApparitionProperties } from '../../api/types'
import { EMPTY_FILTERS } from '../../filters/filters'
import { StatsView } from './StatsView'

function sites(count: number, rest: Partial<ApparitionProperties>): ApparitionFeature[] {
  return Array.from(
    { length: count },
    () =>
      ({
        properties: {
          endYear: null,
          approvalStatus: 'no_decision',
          startMonth: null,
          startDay: null,
          ...rest,
        },
      }) as ApparitionFeature,
  )
}

const ITALY = { country: 'Italy', countryCode: 'IT' }
const FRANCE = { country: 'France', countryCode: 'FR' }
const dataset = [
  ...sites(30, { ...ITALY, startYear: 1954, startMonth: 8, startDay: 15 }),
  ...sites(80, { ...ITALY, startYear: 1961, startMonth: 3, startDay: 4 }),
  ...sites(10, { country: 'United States', countryCode: 'US', startYear: 1954 }),
  ...sites(100, { ...FRANCE, startYear: 1873 }),
  ...sites(5, { ...FRANCE, startYear: 1858, approvalStatus: 'vatican' }),
]

function renderStats(features = dataset, everything = dataset, filters = EMPTY_FILTERS) {
  const onExplore = vi.fn()
  render(
    <StatsView
      features={features}
      everything={everything}
      filters={filters}
      onExplore={onExplore}
    />,
  )
  return onExplore
}

it('words the findings from the data', () => {
  renderStats()
  const finding = (name: RegExp) => screen.getByRole('article', { name })
  expect(finding(/feast days/)).toHaveTextContent(
    '30 of the 110 reports with an exact date began on one of 13 Marian feasts, 7.7 times',
  )
  expect(finding(/waves/)).toHaveTextContent('France had 100 of the 100 reports that began in 1873')
  expect(finding(/centre/)).toHaveTextContent(
    'France in the 1870s, the United States in the 1950s and Italy in the 1960s',
  )
  expect(finding(/Two decades hold 53%/)).toHaveTextContent('120 of 225 reports')
  expect(finding(/1 report in 45/)).toHaveTextContent('5 of 225 have approval')
})

it('opens a finding on the map with only its own filters', async () => {
  const onExplore = renderStats(dataset, dataset, { ...EMPTY_FILTERS, q: 'lourdes' })
  await userEvent.click(screen.getByRole('button', { name: 'France, 1873: see on the map' }))
  expect(onExplore).toHaveBeenLastCalledWith({
    ...EMPTY_FILTERS,
    countries: ['FR'],
    from: 1873,
    to: 1873,
  })
})

it('opens a cell on the map, keeping the other filters and staying within the years', async () => {
  const filters = { ...EMPTY_FILTERS, q: 'our lady', from: 1850, to: 1955 }
  const onExplore = renderStats(dataset, dataset, filters)
  await userEvent.click(screen.getByRole('button', { name: /^Italy, 1950s: 30/ }))
  expect(onExplore).toHaveBeenLastCalledWith({
    ...filters,
    countries: ['IT'],
    from: 1950,
    to: 1955,
  })
})

it('hides the findings when there is too little data, and copes with no matches', () => {
  renderStats([], dataset.slice(0, 9))
  expect(screen.queryByRole('article')).not.toBeInTheDocument()
  expect(screen.getByText(/No sites to count/)).toBeInTheDocument()
})

it('lets the explorer follow the filters while the findings do not', () => {
  renderStats(dataset.slice(0, 30))
  expect(screen.getByRole('region', { name: 'What the records show' })).toHaveTextContent(
    'all 225 reports',
  )
  const explorer = screen.getByRole('region', { name: 'Explore the numbers' })
  expect(within(explorer).getByRole('row', { name: /^Italy 30 100%/ })).toBeInTheDocument()
})

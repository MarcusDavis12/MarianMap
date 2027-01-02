import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import type { ApparitionFeature } from '../api/types'
import { ResultsList } from './ResultsList'

function sites(count: number): ApparitionFeature[] {
  return Array.from({ length: count }, (_, i) => ({
    type: 'Feature',
    id: `site-${i}`,
    geometry: { type: 'Point', coordinates: [0, 0] },
    properties: {
      slug: `site-${i}`,
      title: `Site ${i}`,
      startYear: 1000 + i,
      endYear: null,
      place: 'Lourdes',
      country: 'France',
      countryCode: 'FR',
      approvalStatus: 'vatican',
      approximate: false,
    },
  }))
}

// Plain DOM queries: role queries are slow over this many rows.
const rows = () => [...document.querySelectorAll<HTMLElement>('.site-list button')]

describe('ResultsList', () => {
  it('shows a page at a time and starts over when the results change', async () => {
    const user = userEvent.setup()
    const { rerender } = render(
      <ResultsList features={sites(150)} selectedSlug={null} onSelect={() => {}} shareSearch="" />,
    )
    expect(rows()).toHaveLength(100)

    await user.click(screen.getByText('Show 50 more'))
    expect(rows()).toHaveLength(150)
    expect(screen.queryByText(/^Show/)).not.toBeInTheDocument()

    rerender(<ResultsList features={sites(120)} selectedSlug={null} onSelect={() => {}} shareSearch="" />)
    expect(rows()).toHaveLength(100)
  })

  it('counts the sites and gives each one its status in words', () => {
    render(<ResultsList features={sites(1)} selectedSlug={null} onSelect={() => {}} shareSearch="" />)
    expect(screen.getByRole('heading', { name: '1 site' })).toBeInTheDocument()
    expect(rows()[0]).toHaveAccessibleName(/1000.*Site 0.*Lourdes, France.*Vatican approved/)
  })
})

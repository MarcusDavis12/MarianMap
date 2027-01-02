import { screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { ApiError, type ApiClient } from '../api/client'
import type { FixtureApparition } from '../api/mock/fixtures'
import { createMockClient } from '../api/mock/mockClient'
import { renderWithProviders } from '../test/render'
import { DetailPanel } from './DetailPanel'

const lourdes: FixtureApparition = {
  slug: 'lourdes-1858',
  title: 'Our Lady of Lourdes',
  startYear: 1858,
  endYear: null,
  dateText: 'February 11 - July 16, 1858',
  place: 'Lourdes',
  region: 'Hautes-Pyrénées',
  country: 'France',
  countryCode: 'FR',
  lat: 43.0947,
  lon: -0.0458,
  approximate: false,
  visionaries: ['Bernadette Soubirous'],
  approvalStatus: 'vatican',
  approvalStatusLabel: 'Vatican approved',
  approvalNote: 'Approved 1862',
  summary: null,
  sourceUrl: 'https://miraclehunter.com/marian_apparitions/approved_apparitions/lourdes/index.html',
}

function renderPanel(apparition: FixtureApparition = lourdes, onClose = vi.fn()) {
  renderWithProviders(
    <DetailPanel slug={apparition.slug} onClose={onClose} />,
    createMockClient([apparition]),
  )
  return { onClose }
}

describe('DetailPanel', () => {
  it('shows the apparition facts', async () => {
    renderPanel()

    expect(await screen.findByRole('heading', { name: 'Our Lady of Lourdes' })).toHaveFocus()
    expect(screen.getByText('February 11 - July 16, 1858')).toBeInTheDocument()
    expect(screen.getByText('Lourdes, Hautes-Pyrénées, France')).toBeInTheDocument()
    expect(screen.getByText('Visionary')).toBeInTheDocument()
    expect(screen.getByText('Bernadette Soubirous')).toBeInTheDocument()
    expect(screen.getByText('Vatican approved')).toBeInTheDocument()
    expect(screen.getByText('Approved 1862')).toBeInTheDocument()
  })

  it('labels an approximate location only when it is one', async () => {
    renderPanel({ ...lourdes, approximate: true })
    expect(await screen.findByText(/Approximate location/)).toBeInTheDocument()
  })

  it('does not label an exact location as approximate', async () => {
    renderPanel()
    await screen.findByRole('heading', { name: 'Our Lady of Lourdes' })
    expect(screen.queryByText(/Approximate location/)).not.toBeInTheDocument()
  })

  it('links to the source page in a new tab', async () => {
    renderPanel()

    const link = await screen.findByRole('link', { name: /Read more at The Miracle Hunter/ })
    expect(link).toHaveAttribute('href', lourdes.sourceUrl)
    expect(link).toHaveAttribute('target', '_blank')
    expect(link.getAttribute('rel')).toContain('noopener')
  })

  it('renders nothing for a null summary', async () => {
    renderPanel()

    const heading = await screen.findByRole('heading', { name: 'Our Lady of Lourdes' })
    const article = heading.closest('article')!
    expect(article.querySelector('.detail-panel__summary')).toBeNull()
    expect(article).not.toHaveTextContent('null')
  })

  it('renders the summary when there is one', async () => {
    renderPanel({ ...lourdes, summary: 'A written summary.' })
    expect(await screen.findByText('A written summary.')).toBeInTheDocument()
  })

  it('falls back to the year range when there is no date text', async () => {
    renderPanel({ ...lourdes, dateText: null, startYear: 1664, endYear: 1718 })
    expect(await screen.findByText('1664–1718')).toBeInTheDocument()
  })

  it('omits optional fields that are missing', async () => {
    renderPanel({ ...lourdes, region: null, visionaries: [], approvalNote: null })

    expect(await screen.findByText('Lourdes, France')).toBeInTheDocument()
    expect(screen.queryByText(/Visionar/)).not.toBeInTheDocument()
  })

  it('shows a not-found message for an unknown slug', async () => {
    renderWithProviders(<DetailPanel slug="nowhere" onClose={() => {}} />, createMockClient([]))
    expect(await screen.findByRole('alert')).toHaveTextContent('could not be found')
    expect(screen.queryByRole('button', { name: 'Retry' })).not.toBeInTheDocument()
  })

  it('offers a retry when the request fails', async () => {
    const client: ApiClient = {
      ...createMockClient(),
      getApparition: vi.fn().mockRejectedValue(new ApiError('down', 0)),
    }
    renderWithProviders(<DetailPanel slug="lourdes-1858" onClose={() => {}} />, client)

    expect(await screen.findByRole('alert')).toHaveTextContent('Could not load this site')
    expect(screen.getByRole('button', { name: 'Retry' })).toBeInTheDocument()
  })

  it('shows what the map knows of a site until the rest has loaded, or failed to', async () => {
    const { features } = await createMockClient([lourdes]).getApparitions({})
    let fail: (error: Error) => void = () => {}
    const client: ApiClient = {
      ...createMockClient(),
      getApparition: () => new Promise((_, reject) => (fail = reject)),
    }
    renderWithProviders(<DetailPanel slug="lourdes-1858" sites={features} onClose={() => {}} />, client)

    expect(screen.getByRole('heading', { name: 'Our Lady of Lourdes' })).toHaveFocus()
    expect(screen.getByText('Vatican approved')).toBeInTheDocument()
    expect(screen.getByRole('status')).toHaveTextContent('Loading site details')
    expect(screen.queryByRole('link')).not.toBeInTheDocument()

    fail(new ApiError('down', 0))
    expect(await screen.findByRole('alert')).toHaveTextContent('Could not load the rest of this site')
    expect(screen.getByRole('heading', { name: 'Our Lady of Lourdes' })).toBeInTheDocument()
  })

  it('closes with the close button and with Escape', async () => {
    const user = userEvent.setup()
    const { onClose } = renderPanel()
    await screen.findByRole('heading', { name: 'Our Lady of Lourdes' })

    await user.click(screen.getByRole('button', { name: 'Close details' }))
    await user.keyboard('{Escape}')
    expect(onClose).toHaveBeenCalledTimes(2)
  })
})

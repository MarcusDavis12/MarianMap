import { fireEvent, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import App from './App'
import { ApiError, type ApiClient } from './api/client'
import { createMockClient } from './api/mock/mockClient'
import type { ApparitionCollection } from './api/types'
import { renderWithProviders } from './test/render'

// MapLibre needs WebGL, which jsdom lacks. Stand in a component that renders
// each point as a button so map clicks can still be simulated.
vi.mock('./components/MapView', () => ({
  MapView: ({
    data,
    onSelect,
    onSelectGroup,
  }: {
    data?: ApparitionCollection
    onSelect: (slug: string) => void
    onSelectGroup: (slugs: string[]) => void
  }) => (
    <div data-testid="map">
      <button type="button" onClick={() => onSelectGroup(['lourdes-1858', 'laus-1664'])}>
        Map cluster
      </button>
      {data?.features.map((f) => (
        <button key={f.id} type="button" onClick={() => onSelect(f.properties.slug)}>
          Map point {f.properties.title}
        </button>
      ))}
    </div>
  ),
}))

function spyClient(): ApiClient & { getApparitions: ReturnType<typeof vi.fn> } {
  const mock = createMockClient()
  return { ...mock, getApparitions: vi.fn(mock.getApparitions) }
}

beforeEach(() => window.history.replaceState(null, '', '/'))

describe('App', () => {
  it('plots sites and opens details when a point is clicked', async () => {
    const user = userEvent.setup()
    renderWithProviders(<App />)

    await user.click(await screen.findByRole('button', { name: 'Map point Our Lady of Knock' }))

    expect(await screen.findByRole('heading', { name: 'Our Lady of Knock' })).toBeInTheDocument()
    expect(await screen.findByRole('link', { name: /Read more at The Miracle Hunter/ })).toBeVisible()

    await user.click(screen.getByRole('button', { name: 'Close details' }))
    expect(screen.queryByRole('heading', { name: 'Our Lady of Knock' })).not.toBeInTheDocument()
  })

  it('lists the sites of a shared spot and returns to the list after one is closed', async () => {
    const user = userEvent.setup()
    renderWithProviders(<App />)
    await screen.findByRole('button', { name: 'Map point Our Lady of Knock' })

    await user.click(screen.getByRole('button', { name: 'Map cluster' }))
    const heading = screen.getByRole('heading', { name: '2 sites at this spot' })
    expect(heading).toHaveFocus()
    const picker = heading.closest('aside')!
    await user.click(within(picker).getByRole('button', { name: /Our Lady of Laus/ }))
    expect(await screen.findByRole('heading', { name: 'Our Lady of Laus' })).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: 'Close details' }))
    expect(screen.getByRole('heading', { name: '2 sites at this spot' })).toBeInTheDocument()
    await user.keyboard('{Escape}')
    expect(screen.queryByRole('heading', { name: '2 sites at this spot' })).not.toBeInTheDocument()
  })

  it('steps out to the nearest sites and back, keeping the keyboard on the button', async () => {
    const user = userEvent.setup()
    window.history.replaceState(null, '', '/?site=lourdes-1858')
    renderWithProviders(<App />)

    const next = await screen.findByRole('button', { name: /^Next nearest: / })
    const title = next.getAttribute('aria-label')!.replace('Next nearest: ', '')
    await user.click(next)
    expect(await screen.findByRole('heading', { name: title })).toBeInTheDocument()
    expect(screen.getByRole('navigation', { name: 'Nearby sites' })).toHaveTextContent(
      /km from Lourdes/,
    )
    expect(screen.getByRole('button', { name: /^Next nearest/ })).toHaveFocus()

    await user.click(screen.getByRole('button', { name: 'Previous: Our Lady of Lourdes' }))
    expect(await screen.findByRole('heading', { name: 'Our Lady of Lourdes' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Previous' })).toHaveAttribute(
      'aria-disabled',
      'true',
    )
  })

  it('debounces search before querying the API', async () => {
    const user = userEvent.setup()
    const client = spyClient()
    renderWithProviders(<App />, client)
    await screen.findByRole('button', { name: 'Map point Our Lady of Knock' })

    await user.type(screen.getByRole('searchbox', { name: 'Search' }), 'knock')

    await waitFor(() =>
      expect(client.getApparitions).toHaveBeenLastCalledWith(
        expect.objectContaining({ q: 'knock' }),
        expect.anything(),
      ),
    )
    // One request on load and one once typing settles, not one per keystroke.
    expect(client.getApparitions).toHaveBeenCalledTimes(2)
    expect(
      screen.queryByRole('button', { name: 'Map point Our Lady of Lourdes' }),
    ).not.toBeInTheDocument()
  })

  it('filters by year in the browser, without another request', async () => {
    const client = spyClient()
    renderWithProviders(<App />, client)
    await screen.findByRole('region', { name: '9 sites' })

    // Kibeho began in 1981 but lasted until 1989, so it overlaps the range.
    fireEvent.change(screen.getByRole('spinbutton', { name: 'From' }), { target: { value: '1985' } })
    expect(await screen.findByRole('region', { name: '1 site' })).toHaveTextContent('Kibeho')
    expect(client.getApparitions).toHaveBeenCalledTimes(1)
  })

  it('shows statistics for the filtered sites, and returns to the map for a site', async () => {
    const user = userEvent.setup()
    renderWithProviders(<App />)
    const results = await screen.findByRole('region', { name: '9 sites' })

    await user.click(screen.getByRole('button', { name: 'Stats' }))
    const stats = screen.getByRole('region', { name: 'Statistics' })
    const row = () => within(stats).getByRole('row', { name: /^Approved by local bishop/ })
    expect(row()).toHaveTextContent('444%')

    fireEvent.change(screen.getByRole('spinbutton', { name: 'From' }), { target: { value: '1970' } })
    await waitFor(() => expect(row()).toHaveTextContent('267%'))

    await user.click(within(results).getByRole('button', { name: /Our Lady of Akita/ }))
    expect(screen.queryByRole('region', { name: 'Statistics' })).not.toBeInTheDocument()
    expect(await screen.findByRole('heading', { name: 'Our Lady of Akita' })).toBeInTheDocument()
  })

  it('restores filters, view and site from the address', async () => {
    window.history.replaceState(null, '', '/?country=FR&to=1700&site=laus-1664')
    const client = spyClient()
    renderWithProviders(<App />, client)

    expect(await screen.findByRole('heading', { name: 'Our Lady of Laus' })).toBeInTheDocument()
    expect(document.title).toBe('Our Lady of Laus (1664) – MarianMap')
    expect(screen.getByRole('region', { name: '1 site' })).toBeInTheDocument()
    expect(client.getApparitions).toHaveBeenCalledTimes(1)
  })

  it('puts what is on screen in the address, and Back undoes opening a site', async () => {
    const user = userEvent.setup()
    renderWithProviders(<App />)
    await screen.findByRole('region', { name: '9 sites' })

    await user.click(screen.getByRole('checkbox', { name: /Vatican approved/ }))
    await waitFor(() => expect(window.location.search).toBe('?status=vatican'))

    await user.click(await screen.findByRole('button', { name: 'Map point Our Lady of Knock' }))
    expect(window.location.search).toBe('?status=vatican&site=knock-1879')

    window.history.back()
    await waitFor(() =>
      expect(screen.queryByRole('button', { name: 'Close details' })).not.toBeInTheDocument(),
    )
    expect(window.location.search).toBe('?status=vatican')
    expect(screen.getByRole('checkbox', { name: /Vatican approved/ })).toBeChecked()
  })

  it('copies a link to one site without the current filters', async () => {
    const user = userEvent.setup()
    window.history.replaceState(null, '', '/?status=vatican&site=knock-1879')
    renderWithProviders(<App />)

    await user.click(await screen.findByRole('button', { name: 'Copy link to this site' }))
    expect(await screen.findByText('Link copied')).toBeInTheDocument()
    expect(await navigator.clipboard.readText()).toBe(`${window.location.origin}/?site=knock-1879`)
  })

  it('offers a way back when no site matches', async () => {
    const user = userEvent.setup()
    window.history.replaceState(null, '', '/?q=nowhere+at+all')
    renderWithProviders(<App />)
    expect(screen.getByRole('region', { name: 'Loading sites…' })).toBeInTheDocument()

    await user.click(await screen.findByRole('button', { name: 'Show all sites' }))
    expect(await screen.findByRole('region', { name: '9 sites' })).toBeInTheDocument()
    expect(window.location.search).toBe('')
  })

  it('opens a site from the results list', async () => {
    const user = userEvent.setup()
    renderWithProviders(<App />)

    const list = await screen.findByRole('region', { name: '9 sites' })
    await user.click(within(list).getByRole('button', { name: /Our Lady of Akita/ }))

    expect(await screen.findByRole('heading', { name: 'Our Lady of Akita' })).toHaveFocus()

    await user.keyboard('{Escape}')
    expect(within(list).getByRole('button', { name: /Our Lady of Akita/ })).toHaveFocus()
  })

  it('shows a friendly message when the API is unreachable', async () => {
    const user = userEvent.setup()
    const client = spyClient()
    client.getApparitions.mockRejectedValueOnce(new ApiError('down', 0))
    renderWithProviders(<App />, client)

    expect(await screen.findByRole('alert')).toHaveTextContent(
      /couldn’t reach the MarianMap server/,
    )

    await user.click(screen.getByRole('button', { name: 'Try again' }))
    expect(await screen.findByRole('button', { name: 'Map point Our Lady of Knock' })).toBeVisible()
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })
})

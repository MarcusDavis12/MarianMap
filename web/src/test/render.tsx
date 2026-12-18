import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { render } from '@testing-library/react'
import type { ReactElement } from 'react'
import { ApiProvider } from '../api/ApiProvider'
import type { ApiClient } from '../api/client'
import { createMockClient } from '../api/mock/mockClient'

/** Renders `ui` with a fresh QueryClient (no retries) and the given API client. */
export function renderWithProviders(ui: ReactElement, client: ApiClient = createMockClient()) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  return render(
    <QueryClientProvider client={queryClient}>
      <ApiProvider client={client}>{ui}</ApiProvider>
    </QueryClientProvider>,
  )
}

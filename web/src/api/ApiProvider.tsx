import type { ReactNode } from 'react'
import type { ApiClient } from './client'
import { ApiContext } from './ApiContext'

/** Makes an `ApiClient` available to the query hooks. Tests pass a fake one. */
export function ApiProvider({ client, children }: { client: ApiClient; children: ReactNode }) {
  return <ApiContext value={client}>{children}</ApiContext>
}

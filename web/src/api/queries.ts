import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { useApiClient } from './ApiContext'
import type { ApparitionQuery } from './types'

const queryKeys = {
  apparitions: (query: ApparitionQuery) => ['apparitions', query] as const,
  apparition: (slug: string) => ['apparition', slug] as const,
  filters: ['filters'] as const,
}

export function useApparitions(query: ApparitionQuery, { enabled = true } = {}) {
  const api = useApiClient()
  return useQuery({
    queryKey: queryKeys.apparitions(query),
    queryFn: ({ signal }) => api.getApparitions(query, signal),
    enabled,
    // Keep the current markers on screen while a new filter combination loads.
    placeholderData: keepPreviousData,
  })
}

export function useApparition(slug: string) {
  const api = useApiClient()
  return useQuery({
    queryKey: queryKeys.apparition(slug),
    queryFn: ({ signal }) => api.getApparition(slug, signal),
  })
}

export function useFilterOptions() {
  const api = useApiClient()
  return useQuery({
    queryKey: queryKeys.filters,
    queryFn: ({ signal }) => api.getFilters(signal),
    staleTime: Infinity,
  })
}

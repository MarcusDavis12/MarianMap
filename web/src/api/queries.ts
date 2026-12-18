import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { useApiClient } from './ApiContext'
import type { ApparitionQuery } from './types'

export const queryKeys = {
  apparitions: (query: ApparitionQuery) => ['apparitions', query] as const,
  apparition: (slug: string) => ['apparition', slug] as const,
  filters: ['filters'] as const,
}

export function useApparitions(query: ApparitionQuery) {
  const api = useApiClient()
  return useQuery({
    queryKey: queryKeys.apparitions(query),
    queryFn: ({ signal }) => api.getApparitions(query, signal),
    // Keep the current markers on screen while a new filter combination loads.
    placeholderData: keepPreviousData,
  })
}

export function useApparition(slug: string | null) {
  const api = useApiClient()
  return useQuery({
    queryKey: queryKeys.apparition(slug ?? ''),
    queryFn: ({ signal }) => api.getApparition(slug!, signal),
    enabled: slug !== null,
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

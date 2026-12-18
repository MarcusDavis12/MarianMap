import { createHttpClient, type ApiClient } from './client'
import { createMockClient } from './mock/mockClient'

export const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080'
export const USE_MOCKS = import.meta.env.VITE_USE_MOCKS === 'true'

/**
 * The client the app uses at runtime. Vite inlines `VITE_USE_MOCKS` at build
 * time, so the fixture data is tree-shaken out of normal builds.
 */
export const defaultClient: ApiClient = USE_MOCKS ? createMockClient() : createHttpClient(API_URL)

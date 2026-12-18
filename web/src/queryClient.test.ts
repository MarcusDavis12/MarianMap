import { describe, expect, it } from 'vitest'
import { ApiError } from './api/client'
import { shouldRetry } from './queryClient'

describe('shouldRetry', () => {
  it('never retries client errors', () => {
    expect(shouldRetry(0, new ApiError('not found', 404))).toBe(false)
  })

  it('retries network and server errors a limited number of times', () => {
    expect(shouldRetry(0, new ApiError('down', 0))).toBe(true)
    expect(shouldRetry(1, new ApiError('oops', 500))).toBe(true)
    expect(shouldRetry(2, new ApiError('oops', 500))).toBe(false)
  })
})

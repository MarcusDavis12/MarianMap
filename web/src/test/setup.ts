import '@testing-library/jest-dom/vitest'
import { cleanup, configure } from '@testing-library/react'
import { afterEach } from 'vitest'

// The default second is too short on a busy machine, where filters that settle
// and a page of statistics that redraws can take a little longer.
configure({ asyncUtilTimeout: 3000 })

afterEach(() => {
  cleanup()
})

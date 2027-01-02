import { render, screen } from '@testing-library/react'
import { expect, it } from 'vitest'
import { MapLegend } from './MapLegend'

it('explains only what the map shows', () => {
  const { rerender } = render(<MapLegend density />)
  expect(screen.getByText(/more reports/)).toBeInTheDocument()
  expect(screen.queryByText('Vatican approved')).not.toBeInTheDocument()

  rerender(<MapLegend density={false} />)
  expect(screen.getByText('Vatican approved')).toBeInTheDocument()
  expect(screen.queryByText(/more reports/)).not.toBeInTheDocument()
})

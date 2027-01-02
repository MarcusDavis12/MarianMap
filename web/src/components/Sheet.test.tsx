import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, it } from 'vitest'
import { Sheet } from './Sheet'
import { SHEET_HEIGHT } from './sheetHeights'

it('changes height by tap and by arrow keys', async () => {
  const user = userEvent.setup()
  render(
    <Sheet labelledBy="title" closeLabel="Close" onClose={() => {}}>
      <h2 id="title">Lourdes</h2>
    </Sheet>,
  )
  const height = () =>
    screen.getByRole('complementary', { name: 'Lourdes' }).style.getPropertyValue('--sheet-height')
  expect(height()).toBe(SHEET_HEIGHT.half)

  await user.click(screen.getByRole('button', { name: 'Make panel larger' }))
  expect(height()).toBe(SHEET_HEIGHT.full)
  await user.click(screen.getByRole('button', { name: 'Make panel smaller' }))
  expect(height()).toBe(SHEET_HEIGHT.half)

  await user.keyboard('{ArrowDown}{ArrowDown}')
  expect(height()).toBe(SHEET_HEIGHT.peek)
  await user.keyboard('{ArrowUp}')
  expect(height()).toBe(SHEET_HEIGHT.half)
})

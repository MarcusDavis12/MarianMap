import { expect, it } from 'vitest'
import { settle } from './sheetHeights'

it('rests at the nearest height', () => {
  expect(settle(160, 0, 600)).toBe('peek')
  expect(settle(300, 0, 600)).toBe('half')
  expect(settle(560, 0, 600)).toBe('full')
})

it('lets a flick carry it on', () => {
  expect(settle(340, 1.2, 600)).toBe('full')
  expect(settle(320, -1.2, 600)).toBe('peek')
})

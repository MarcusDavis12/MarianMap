import { expect, it } from 'vitest'
import { parseRing } from './rings'

it('reads the slices of a ring from its image id', () => {
  expect(parseRing('ring/18/1,0,0,0,0,1,2')).toEqual({
    radius: 18,
    slices: [
      { status: 'vatican', from: 0, to: Math.PI / 2 },
      { status: 'negative', from: Math.PI / 2, to: Math.PI },
      { status: 'no_decision', from: Math.PI, to: Math.PI * 2 },
    ],
  })
})

it('ignores other images and malformed ids', () => {
  for (const id of ['airport_11', 'ring/18', 'ring/18/0,0,0,0,0,0,0', 'ring/18/1,2', 'ring/x/1,0,0,0,0,0,0']) {
    expect(parseRing(id)).toBeNull()
  }
})

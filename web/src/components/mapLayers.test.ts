import { expect, it } from 'vitest'
import type { ApparitionFeature } from '../api/types'
import { densitySites } from './mapLayers'

const sites = (length: number, approximate: boolean) =>
  Array.from({ length }, () => ({ properties: { approximate } }) as ApparitionFeature)

it('draws a density only from enough exactly placed sites', () => {
  expect(densitySites([...sites(60, false), ...sites(30, true)])).toHaveLength(60)
  expect(densitySites([...sites(59, false), ...sites(30, true)])).toEqual([])
})

import { act, fireEvent, render, screen } from '@testing-library/react'
import { useState } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { ApparitionFeature } from '../api/types'
import type { YearRange } from '../timeline/usePlayback'
import { Timeline } from './Timeline'

const features = [1531, 1858, 1917].map(
  (startYear) => ({ properties: { startYear } }) as ApparitionFeature,
)

let range: YearRange
let setRange: (range: YearRange) => void

function renderTimeline(initial: YearRange = { from: null, to: null }) {
  function Harness() {
    const [value, setValue] = useState(initial)
    range = value
    setRange = setValue
    return <Timeline features={features} lastYear={2026} range={value} onChange={setValue} />
  }
  render(<Harness />)
}

const start = () => screen.getByRole('slider', { name: 'Start of timeline' })
const end = () => screen.getByRole('slider', { name: 'End of timeline' })
const step = (count = 1) => {
  for (let i = 0; i < count; i++) act(() => vi.advanceTimersByTime(450))
}

beforeEach(() => vi.useFakeTimers())
afterEach(() => vi.useRealTimers())

describe('Timeline', () => {
  it('moves each end by whole periods with the keyboard', () => {
    renderTimeline({ from: 1500, to: 1899 })
    fireEvent.keyDown(start(), { key: 'ArrowRight' })
    fireEvent.keyDown(end(), { key: 'ArrowLeft' })
    expect(range).toEqual({ from: 1525, to: 1874 })

    fireEvent.keyDown(start(), { key: 'Home' })
    fireEvent.keyDown(end(), { key: 'End' })
    expect(range).toEqual({ from: null, to: null })
    expect(screen.getByText('All years')).toBeInTheDocument()
  })

  it('snaps a drag to a period and never lets the ends cross', () => {
    renderTimeline({ from: 1500, to: 1549 })
    fireEvent.change(end(), { target: { value: '18.6' } })
    expect(range.to).toBe(1599)
    fireEvent.change(end(), { target: { value: '2' } })
    expect(range).toEqual({ from: 1500, to: 1524 })
  })

  it('plays from the first site to the end, then restores the range', () => {
    renderTimeline()
    fireEvent.click(screen.getByRole('button', { name: 'Play timeline' }))
    expect(range).toEqual({ from: null, to: 1549 })
    step()
    expect(range.to).toBe(1574)
    step(60)
    expect(range).toEqual({ from: null, to: null })
    expect(screen.getByRole('button', { name: 'Play timeline' })).toBeEnabled()
  })

  it('stays inside a chosen range, and resumes after a pause', () => {
    renderTimeline({ from: 1850, to: 1919 })
    fireEvent.click(screen.getByRole('button', { name: 'Play timeline' }))
    expect(range.to).toBe(1874)
    fireEvent.click(screen.getByRole('button', { name: 'Pause timeline' }))
    step(5)
    expect(range.to).toBe(1874)
    fireEvent.click(screen.getByRole('button', { name: 'Play timeline' }))
    step()
    expect(range.to).toBe(1899)
    step(5)
    expect(range).toEqual({ from: 1850, to: 1919 })
  })

  it('keeps its pace when something else re-renders it', () => {
    renderTimeline({ from: 1850, to: 1999 })
    fireEvent.click(screen.getByRole('button', { name: 'Play timeline' }))
    act(() => vi.advanceTimersByTime(300))
    act(() => setRange({ ...range }))
    act(() => vi.advanceTimersByTime(150))
    expect(range.to).toBe(1899)
  })

  it('stops when the range is changed elsewhere, such as by a reset', () => {
    renderTimeline({ from: 1500, to: 1919 })
    fireEvent.click(screen.getByRole('button', { name: 'Play timeline' }))
    act(() => setRange({ from: null, to: null }))
    step(5)
    expect(range).toEqual({ from: null, to: null })
    expect(screen.getByRole('button', { name: 'Play timeline' })).toBeInTheDocument()
  })
})

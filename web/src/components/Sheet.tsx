import { useState, type CSSProperties, type KeyboardEvent, type ReactNode } from 'react'
import { useEscapeKey } from '../hooks/useEscapeKey'
import { SHEET_HEIGHT, stepStop, type SheetStop } from './sheetHeights'
import './Sheet.css'

interface SheetProps {
  labelledBy: string
  closeLabel: string
  onClose: () => void
  children: ReactNode
}

/**
 * A card over the map's right side. On phones, a sheet from the bottom that
 * rests at one of three heights, whatever its content, so its buttons stay put.
 */
export function Sheet({ labelledBy, closeLabel, onClose, children }: SheetProps) {
  const [stop, setStop] = useState<SheetStop>('half')
  useEscapeKey(onClose)

  function handleKey(event: KeyboardEvent) {
    if (event.key !== 'ArrowUp' && event.key !== 'ArrowDown') return
    event.preventDefault()
    setStop(stepStop(stop, event.key === 'ArrowUp' ? 1 : -1))
  }

  return (
    <aside
      className="sheet"
      aria-labelledby={labelledBy}
      style={{ '--sheet-height': SHEET_HEIGHT[stop] } as CSSProperties}
    >
      <button
        type="button"
        className="sheet__handle"
        aria-label={stop === 'full' ? 'Make panel smaller' : 'Make panel larger'}
        onClick={() => setStop(stepStop(stop, stop === 'full' ? -1 : 1))}
        onKeyDown={handleKey}
      />
      <button type="button" className="sheet__close" onClick={onClose}>
        <span aria-hidden="true">×</span>
        <span className="visually-hidden">{closeLabel}</span>
      </button>
      <div className="sheet__content">{children}</div>
    </aside>
  )
}

import {
  useEffect,
  useRef,
  useState,
  type CSSProperties,
  type KeyboardEvent,
  type MouseEvent,
  type PointerEvent,
  type ReactNode,
} from 'react'
import { useEscapeKey } from '../hooks/useEscapeKey'
import { SHEET_HEIGHT, settle, stepStop, type SheetStop } from './sheetHeights'
import './Sheet.css'

/** Movement that tells a drag from a tap with an unsteady finger. */
const DRAG_START_PX = 5

interface Drag {
  startY: number
  startHeight: number
  moved: boolean
  /** The latest move, for the speed on letting go. */
  y: number
  time: number
  speed: number
}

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

  // Closing hands the focus back to what opened the sheet, or to the map if
  // that is gone. Read while rendering, before the content takes the focus.
  const [opener] = useState(() => document.activeElement)
  useEffect(
    () => () => {
      // Something else has it already, such as the sheet that follows.
      if (document.activeElement !== document.body) return
      const target =
        opener?.isConnected && opener !== document.body
          ? opener
          : document.querySelector('.maplibregl-canvas')
      if (target instanceof HTMLElement) target.focus({ preventScroll: true })
    },
    [opener],
  )

  const sheetRef = useRef<HTMLElement>(null)
  const contentRef = useRef<HTMLDivElement>(null)
  // At its lowest the sheet only has room for the title, so show that.
  useEffect(() => {
    if (stop === 'peek' && contentRef.current) contentRef.current.scrollTop = 0
  }, [stop])

  const drag = useRef<Drag | null>(null)
  const wasDragged = useRef(false)
  /** In pixels, while a finger holds the sheet between its stops. */
  const [heldHeight, setHeldHeight] = useState<number | null>(null)

  function startDrag(event: PointerEvent<HTMLElement>) {
    wasDragged.current = false
    if (!event.isPrimary || event.button !== 0 || !sheetRef.current) return
    event.currentTarget.setPointerCapture?.(event.pointerId)
    drag.current = {
      startY: event.clientY,
      startHeight: sheetRef.current.offsetHeight,
      moved: false,
      y: event.clientY,
      time: event.timeStamp,
      speed: 0,
    }
  }

  function moveDrag(event: PointerEvent) {
    const held = drag.current
    if (!held) return
    if (!held.moved && Math.abs(event.clientY - held.startY) < DRAG_START_PX) return
    held.moved = true
    const elapsed = event.timeStamp - held.time
    if (elapsed > 0) held.speed = (held.y - event.clientY) / elapsed
    held.y = event.clientY
    held.time = event.timeStamp
    setHeldHeight(held.startHeight + held.startY - event.clientY)
  }

  function endDrag(event: PointerEvent) {
    const held = drag.current
    drag.current = null
    setHeldHeight(null)
    const mapHeight = sheetRef.current?.parentElement?.clientHeight
    if (!held?.moved || !mapHeight) return
    wasDragged.current = true
    // Held still before letting go: no flick.
    const speed = event.timeStamp - held.time > 100 ? 0 : held.speed
    setStop(settle(held.startHeight + held.startY - held.y, speed, mapHeight))
  }

  function handleClick(event: MouseEvent) {
    // A mouse drag ends in a click too; one from the keyboard has no detail.
    if (wasDragged.current && event.detail > 0) return
    setStop(stepStop(stop, stop === 'full' ? -1 : 1))
  }

  function handleKey(event: KeyboardEvent) {
    if (event.key !== 'ArrowUp' && event.key !== 'ArrowDown') return
    event.preventDefault()
    setStop(stepStop(stop, event.key === 'ArrowUp' ? 1 : -1))
  }

  return (
    <aside
      ref={sheetRef}
      className="sheet"
      aria-labelledby={labelledBy}
      data-held={heldHeight !== null}
      style={
        {
          '--sheet-height': heldHeight === null ? SHEET_HEIGHT[stop] : `${heldHeight}px`,
        } as CSSProperties
      }
    >
      <button
        type="button"
        className="sheet__handle"
        aria-label={stop === 'full' ? 'Make panel smaller' : 'Make panel larger'}
        onClick={handleClick}
        onPointerDown={startDrag}
        onPointerMove={moveDrag}
        onPointerUp={endDrag}
        onPointerCancel={endDrag}
        onKeyDown={handleKey}
      />
      <button type="button" className="sheet__close" onClick={onClose}>
        <span aria-hidden="true">×</span>
        <span className="visually-hidden">{closeLabel}</span>
      </button>
      <div ref={contentRef} className="sheet__content">{children}</div>
    </aside>
  )
}

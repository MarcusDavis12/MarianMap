import { useEffect } from 'react'

/** Calls `onEscape` when Escape is pressed anywhere; it should be stable. */
export function useEscapeKey(onEscape: () => void) {
  useEffect(() => {
    function onKeyDown(event: KeyboardEvent) {
      if (event.key === 'Escape') onEscape()
    }
    document.addEventListener('keydown', onKeyDown)
    return () => document.removeEventListener('keydown', onKeyDown)
  }, [onEscape])
}

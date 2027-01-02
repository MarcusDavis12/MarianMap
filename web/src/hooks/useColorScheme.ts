import { useSyncExternalStore } from 'react'

export type ColorScheme = 'light' | 'dark'

/** Missing in jsdom. */
const darkQuery = window.matchMedia?.('(prefers-color-scheme: dark)')

function subscribe(onChange: () => void) {
  darkQuery?.addEventListener('change', onChange)
  return () => darkQuery?.removeEventListener('change', onChange)
}

/** The colours in use. CSS follows by itself; this is for the map's canvas. */
export function useColorScheme(): ColorScheme {
  return useSyncExternalStore(subscribe, () => (darkQuery?.matches ? 'dark' : 'light'))
}

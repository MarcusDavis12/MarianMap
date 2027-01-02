import { useSyncExternalStore } from 'react'

export type ColorScheme = 'light' | 'dark'

export const THEME_CHOICES = ['system', 'light', 'dark'] as const
export type ThemeChoice = (typeof THEME_CHOICES)[number]

/** index.html reads the same key, to set the theme before the first paint. */
export const THEME_KEY = 'marianmap-theme'

/** Missing in jsdom. */
const darkQuery = window.matchMedia?.('(prefers-color-scheme: dark)')

const listeners = new Set<() => void>()
let choice = readChoice()

function readChoice(): ThemeChoice {
  try {
    const stored = localStorage.getItem(THEME_KEY)
    return THEME_CHOICES.find((known) => known === stored) ?? 'system'
  } catch {
    // Storage can be blocked; the system's theme still works.
    return 'system'
  }
}

function currentScheme(): ColorScheme {
  if (choice !== 'system') return choice
  return darkQuery?.matches ? 'dark' : 'light'
}

/** The page's styles follow this attribute. */
function update() {
  document.documentElement.dataset.theme = currentScheme()
  for (const listener of listeners) listener()
}

update()
darkQuery?.addEventListener('change', update)
// Another tab changed it.
window.addEventListener('storage', (event) => {
  if (event.key !== THEME_KEY && event.key !== null) return
  choice = readChoice()
  update()
})

export function setThemeChoice(next: ThemeChoice) {
  choice = next
  try {
    if (next === 'system') localStorage.removeItem(THEME_KEY)
    else localStorage.setItem(THEME_KEY, next)
  } catch {
    // It still applies until the page is closed.
  }
  update()
}

function subscribe(listener: () => void) {
  listeners.add(listener)
  return () => listeners.delete(listener)
}

/** The colours in use. CSS follows by itself; this is for the map's canvas. */
export const useColorScheme = () => useSyncExternalStore(subscribe, currentScheme)

export const useThemeChoice = () => useSyncExternalStore(subscribe, () => choice)

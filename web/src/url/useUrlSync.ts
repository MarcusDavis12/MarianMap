import { useEffect } from 'react'
import { buildSearch, parseSearch, type UrlState } from './urlState'

/** Filter edits settle for this long; browsers limit rapid history changes. */
const SETTLE_MS = 300

/**
 * Keeps the address in step with `state`. Opening a site or switching view
 * adds a history entry; filter changes replace the current one, so typing and
 * timeline playback do not bury the previous page. Back and Forward call
 * `restore` with the state of the entry reached; it must be stable.
 */
export function useUrlSync(state: UrlState, restore: (state: UrlState) => void) {
  const search = buildSearch(state)

  useEffect(() => {
    const current = parseSearch(window.location.search)
    // Compared in normal form, so an equivalent link is left as it was typed.
    if (buildSearch(current) === search) return

    const { pathname, hash } = window.location
    const url = `${pathname}${search}${hash}`
    const next = parseSearch(search)
    if (next.site !== current.site || next.view !== current.view) {
      window.history.pushState(null, '', url)
      return
    }
    const timer = setTimeout(() => window.history.replaceState(null, '', url), SETTLE_MS)
    return () => clearTimeout(timer)
  }, [search])

  useEffect(() => {
    const onPopState = () => restore(parseSearch(window.location.search))
    window.addEventListener('popstate', onPopState)
    return () => window.removeEventListener('popstate', onPopState)
  }, [restore])
}

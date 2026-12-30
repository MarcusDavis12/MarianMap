import { useEffect, useState, type ReactNode } from 'react'

/** How long the outcome replaces the button's label. */
const FEEDBACK_MS = 2500

interface CopyLinkButtonProps {
  /** Query string of the page to link to, from `buildSearch`. */
  search: string
  className?: string
  children: ReactNode
}

/** Copies a link to this app and says whether it worked. */
export function CopyLinkButton({ search, className = '', children }: CopyLinkButtonProps) {
  const [outcome, setOutcome] = useState<string | null>(null)

  useEffect(() => {
    if (outcome === null) return
    const timer = setTimeout(() => setOutcome(null), FEEDBACK_MS)
    return () => clearTimeout(timer)
  }, [outcome])

  async function copy() {
    const { origin, pathname } = window.location
    try {
      await navigator.clipboard.writeText(`${origin}${pathname}${search}`)
      setOutcome('Link copied')
    } catch {
      // Blocked, or not available outside HTTPS.
      setOutcome('Couldn’t copy. Use the address bar instead.')
    }
  }

  return (
    <button type="button" className={`link-button ${className}`} onClick={() => void copy()}>
      <span aria-live="polite">{outcome ?? children}</span>
    </button>
  )
}

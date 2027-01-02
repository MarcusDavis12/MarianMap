import { ApiError } from '../api/client'
import './MapStatus.css'

interface MapStatusProps {
  isPending: boolean
  isFetching: boolean
  error: Error | null
  resultCount: number | undefined
  apiUrl: string
  onRetry: () => void
  /** Clears the filters; undefined when there are none to clear. */
  onReset?: () => void
}

function describeError(error: Error, apiUrl: string): string {
  if (error instanceof ApiError && error.isNetworkError) {
    return `We couldn’t reach the MarianMap server at ${apiUrl}. Check that the API is running, then try again.`
  }
  return `Something went wrong while loading apparition sites (${error.message}).`
}

/** Overlay on the map reporting loading, error and empty states. */
export function MapStatus({
  isPending,
  isFetching,
  error,
  resultCount,
  apiUrl,
  onRetry,
  onReset,
}: MapStatusProps) {
  if (error) {
    return (
      <div className="map-status map-status--error" role="alert">
        <p>{describeError(error, apiUrl)}</p>
        <button type="button" className="button" onClick={onRetry}>
          Try again
        </button>
      </div>
    )
  }

  if (isPending || isFetching) {
    return (
      <div className="map-status" role="status">
        {isPending ? 'Loading apparition sites…' : 'Updating…'}
      </div>
    )
  }

  if (resultCount === 0) {
    return (
      <div className="map-status map-status--empty" role="status">
        <p>{onReset ? 'No sites match these filters.' : 'There are no sites to show.'}</p>
        {onReset && (
          <button type="button" className="link-button" onClick={onReset}>
            Show all sites
          </button>
        )}
      </div>
    )
  }

  return null
}

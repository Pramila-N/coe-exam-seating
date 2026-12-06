import { useCallback, useEffect, useRef, useState } from 'react'
import { ApiError } from '../api/client'

export function errorMessage(err: unknown, fallback = 'Something went wrong.'): string {
  if (err instanceof ApiError) return err.message
  if (err instanceof Error && err.message) return err.message
  return fallback
}

/**
 * Turns the structured `details` payload returned by the API into readable
 * lines. Used for clash reports and publication failures.
 */
export function errorDetails(err: unknown): string[] {
  if (!(err instanceof ApiError) || err.details == null) return []
  const details = err.details

  if (Array.isArray(details)) {
    return details.map((item) => {
      if (typeof item === 'string') return item
      if (item && typeof item === 'object') {
        const record = item as Record<string, unknown>
        const parts = [
          record.student_name,
          record.register_no,
          record.course_code,
          record.start_time && record.end_time
            ? `${record.start_time}-${record.end_time}`
            : undefined,
        ].filter(Boolean)
        return parts.length ? parts.join(' · ') : JSON.stringify(item)
      }
      return String(item)
    })
  }

  if (typeof details === 'object') {
    const failures = (details as Record<string, unknown>).failures
    if (Array.isArray(failures)) return failures.map((item) => String(item))
    return Object.entries(details as Record<string, unknown>).map(
      ([key, value]) => `${key}: ${Array.isArray(value) ? value.join(', ') : String(value)}`,
    )
  }

  return [String(details)]
}

export function useApiData<T>(loader: () => Promise<T>, deps: unknown[] = []) {
  const [data, setData] = useState<T | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<unknown>(null)
  const [nonce, setNonce] = useState(0)

  const loaderRef = useRef(loader)
  loaderRef.current = loader

  useEffect(() => {
    let cancelled = false
    setLoading(true)
    setError(null)
    loaderRef
      .current()
      .then((result) => {
        if (!cancelled) setData(result)
      })
      .catch((err) => {
        if (!cancelled) setError(err)
      })
      .finally(() => {
        if (!cancelled) setLoading(false)
      })
    return () => {
      cancelled = true
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [...deps, nonce])

  const reload = useCallback(() => setNonce((value) => value + 1), [])

  return { data, loading, error, reload, setData }
}

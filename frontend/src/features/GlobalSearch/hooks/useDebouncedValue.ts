import { useEffect, useState } from 'react'

export function useDebouncedValue<T>(
  value: T,
  delay: number,
  reset = false,
): T {
  const [debounced, setDebounced] = useState(value)

  useEffect(() => {
    if (reset) return
    const timer = setTimeout(() => setDebounced(value), delay)
    return () => clearTimeout(timer)
  }, [delay, reset, value])

  useEffect(() => {
    if (!reset || Object.is(debounced, value)) return
    let cancelled = false
    queueMicrotask(() => {
      if (!cancelled) setDebounced(value)
    })
    return () => {
      cancelled = true
    }
  }, [debounced, reset, value])

  return reset ? value : debounced
}

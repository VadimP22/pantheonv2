import { useCallback, useLayoutEffect, useRef, useState } from 'react'

export function useOverflowFade<T extends HTMLElement>(dependency: unknown) {
  const ref = useRef<T>(null)
  const [overflowing, setOverflowing] = useState(false)

  const check = useCallback(() => {
    const el = ref.current
    if (!el) return
    const next = el.scrollWidth > el.clientWidth
    setOverflowing((prev) => (prev === next ? prev : next))
  }, [])

  useLayoutEffect(() => {
    check()
  }, [check, dependency])

  useLayoutEffect(() => {
    const el = ref.current
    if (!el) return
    const observer = new ResizeObserver(check)
    observer.observe(el)
    return () => observer.disconnect()
  }, [check])

  return { ref, overflowing }
}

import { useLayoutEffect, useRef, useState } from 'react'

export function useOverflowFade<T extends HTMLElement>(dependency: unknown) {
  const ref = useRef<T>(null)
  const [overflowing, setOverflowing] = useState(false)

  useLayoutEffect(() => {
    const el = ref.current
    if (!el) return
    const check = () => setOverflowing(el.scrollWidth > el.clientWidth)
    check()
    const observer = new ResizeObserver(check)
    observer.observe(el)
    return () => observer.disconnect()
  }, [dependency])

  return { ref, overflowing }
}

import { useLayoutEffect, useRef, useState } from 'react'

/**
 * Отслеживает реальное горизонтальное переполнение элемента.
 * Возвращает ref для измеряемого элемента и признак переполнения.
 * `dependency` пере-запускает проверку (например, при смене текста),
 * ResizeObserver ловит изменение ширины контейнера.
 */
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

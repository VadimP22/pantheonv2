import { useEffect, useRef, useState } from 'react';

/**
 * Возвращает value, отложенное на delayMs миллисекунд.
 * Используется для debounce поискового запроса.
 * Не вызывает setState после размонтирования (очистка таймера).
 */
export function useDebounce<T>(value: T, delayMs: number): T {
  const [debounced, setDebounced] = useState<T>(value);
  const timerRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  useEffect(() => {
    timerRef.current = setTimeout(() => {
      setDebounced(value);
    }, delayMs);

    return () => {
      if (timerRef.current !== null) {
        clearTimeout(timerRef.current);
        timerRef.current = null;
      }
    };
  }, [value, delayMs]);

  return debounced;
}

import { useEffect } from 'react'
import type { RefObject } from 'react'
import styles from './HeaderSearchBar.module.css'

export interface HeaderSearchBarProps {
  onClick?: () => void
  buttonRef?: RefObject<HTMLButtonElement | null>
}

export function HeaderSearchBar({ onClick, buttonRef }: HeaderSearchBarProps) {
  useEffect(() => {
    if (onClick == null) return

    const onKeyDown = (event: KeyboardEvent) => {
      if (
        (event.ctrlKey || event.metaKey) &&
        !event.altKey &&
        !event.shiftKey &&
        event.code === 'KeyK' &&
        !event.repeat
      ) {
        event.preventDefault()
        onClick()
      }
    }

    window.addEventListener('keydown', onKeyDown)
    return () => window.removeEventListener('keydown', onKeyDown)
  }, [onClick])

  return (
    <button
      ref={buttonRef}
      type="button"
      className={styles.root}
      aria-label="Поиск по штабу..., Ctrl K"
      onClick={onClick}
    >
      <span className={styles.glyph} aria-hidden="true">⌕</span>
      <span className={styles.label}>Поиск по штабу...</span>
      <span className={styles.hint} aria-hidden="true">Ctrl K</span>
    </button>
  )
}

export default HeaderSearchBar

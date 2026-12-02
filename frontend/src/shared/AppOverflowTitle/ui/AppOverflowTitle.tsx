import type { ReactNode } from 'react'
import AppTitle from '../../AppTitle/ui/AppTitle.tsx'
import { useOverflowFade } from '../../lib/useOverflowFade.ts'
import styles from './AppOverflowTitle.module.css'

export interface AppOverflowTitleProps {
  /** Уровень заголовка h1–h6 (по умолчанию h1). */
  level?: 1 | 2 | 3 | 4 | 5 | 6
  /** Внешние классы — применяются к внутреннему AppTitle. */
  className?: string
  /** Текст заголовка. */
  children: ReactNode
}

/**
 * Заголовок в одну строку: при реальном переполнении правый край
 * обрезается и затухает (~40px). Иначе — обычный AppTitle.
 */
export function AppOverflowTitle({ level, className, children }: AppOverflowTitleProps) {
  const { ref, overflowing } = useOverflowFade<HTMLDivElement>(children)
  const wrapperClassName = overflowing ? `${styles.root} ${styles.fade}` : styles.root
  const titleClassName = className ? `${styles.text} ${className}` : styles.text

  return (
    <div ref={ref} className={wrapperClassName}>
      <AppTitle level={level} className={titleClassName}>
        {children}
      </AppTitle>
    </div>
  )
}

export default AppOverflowTitle

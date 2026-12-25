import type { ReactNode } from 'react'
import AppTitle from '../../AppTitle/ui/AppTitle.tsx'
import { useOverflowFade } from '../../lib/useOverflowFade.ts'
import styles from './AppOverflowTitle.module.css'

export interface AppOverflowTitleProps {
  level?: 1 | 2 | 3 | 4 | 5 | 6
  className?: string
  children: ReactNode
}

export function AppOverflowTitle({ level, className, children }: AppOverflowTitleProps) {
  const { ref, overflowing } = useOverflowFade<HTMLDivElement>(children)
  const wrapperClassName = overflowing ? `${styles.root} ${styles.fade}` : styles.root
  const titleClassName = className ? `${styles.text} ${className}` : styles.text
  const label =
    typeof children === 'string' || typeof children === 'number'
      ? String(children)
      : undefined

  return (
    <div
      ref={ref}
      className={wrapperClassName}
      title={overflowing && label != null && label.trim() !== '' ? label : undefined}
    >
      <AppTitle level={level} className={titleClassName}>
        {children}
      </AppTitle>
    </div>
  )
}

export default AppOverflowTitle

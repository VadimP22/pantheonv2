import { memo } from 'react'
import { Link } from 'react-router-dom'
import type { ReactNode } from 'react'
import styles from './sidebarButton.module.css'

export interface SidebarButtonProps {
  to: string
  label: string
  icon?: ReactNode
  selected?: boolean
  className?: string
}

export const SidebarButton = memo(function SidebarButton({
  to,
  label,
  icon,
  selected = false,
  className,
}: SidebarButtonProps) {
  let rootClassName = styles.root
  if (selected) rootClassName += ` ${styles.selected}`
  if (className) rootClassName += ` ${className}`

  return (
    <Link
      to={to}
      className={rootClassName}
      aria-current={selected ? 'page' : undefined}
    >
      {(icon != null || label != null) && (
        <span className={styles.content}>
          {icon != null && <span className={styles.icon}>{icon}</span>}
          {label}
        </span>
      )}
    </Link>
  )
})

export default SidebarButton

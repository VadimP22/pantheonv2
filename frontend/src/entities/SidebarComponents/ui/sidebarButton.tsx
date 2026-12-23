import { memo } from 'react'
import type { ButtonHTMLAttributes, ReactNode } from 'react'
import styles from './sidebarButton.module.css'

export interface SidebarButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  label: string
  icon?: ReactNode
  selected?: boolean
  className?: string
}

export const SidebarButton = memo(function SidebarButton({
  label,
  icon,
  selected = false,
  className,
  ...rest
}: SidebarButtonProps) {
  let rootClassName = styles.root
  if (selected) rootClassName += ` ${styles.selected}`
  if (className) rootClassName += ` ${className}`

  return (
    <button
      type="button"
      className={rootClassName}
      aria-pressed={selected}
      {...rest}
    >
      {(icon != null || label != null) && (
        <span className={styles.content}>
          {icon != null && <span className={styles.icon}>{icon}</span>}
          {label}
        </span>
      )}
    </button>
  )
})

export default SidebarButton